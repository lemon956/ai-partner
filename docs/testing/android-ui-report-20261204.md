# Android 原生 UI 改版验证（0.2.1）

日期：2026-12-04。Kotlin / Android SDK 原生 View。设计来源见 [agy 设计说明](../design/android-ui-agy-20261204.md)。

## 底部导航图文对齐

修正文字默认左对齐的问题，四个导航项的文字改为与图标居中。对实际 TextView 排版的文字中心与 ImageView 中心进行检查：390dp、320dp 两种宽度下，所有项目误差均不超过0.5dp。窄屏同时使用24sp聊天字号。

证据：[390dp排版坐标](evidence/android-ui-20261204/chat-empty-navigation.json)、[320dp排版坐标](evidence/android-ui-20261204/chat-narrow-navigation.json)。

## 改版范围

- 首屏进入对话场景；左上历史抽屉，右上电话、新建会话；输入区固定、键盘展开隐藏底栏；切换页面保留草稿，新建后不会自动选回历史。
- 历史搜索、选中态与长按确认删除；附件、图片生成、音频上传移入操作面板；消息录音与朗读保留。
- 记忆无框列表及详情操作；日程时间线、生活事件、通知、设备授权；分组“我的”、连接二级页、只读费用。
- 全屏电话式通话界面，保留静音、设备选择、打断和挂断，以及实际流式和分段兼容服务。

## 发布检查

| 检查 | 结果 |
| --- | --- |
| 一键构建 | assembleRelease / testDebugUnitTest / lintRelease 通过 |
| 测试 | 10项通过：4项协议测试、6项原生界面测试，0失败／0跳过 |
| Android Lint | 0错误、8警告（AGP版本提示、主动支持HTTP、既有硬编码文字类别） |
| 应用标识 | io.partner.companion，0.2.1／201，minSdk34、targetSdk35 |
| 发布签名 | APK v2验证通过，沿用原RSA3072签名 |
| ZIP对齐 | zipalign -c -P 16 4 通过 |
| 发布依赖 | APK无Robolectric测试类、DCloud运行时或WebView类引用 |
| 颜色检查 | 正文及主要文字组合≥4.5:1，挂断图标组合3.43:1；见contrast.json |

APK SHA256：`5828746c95e0c8d3414e9f0b7e7c2ab25ad96883f8a4116b7bf869a09114b4db`。签名证书SHA256：`97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce`。覆盖安装0.2.0时不需要更换签名或主动清理本机登录。

UI测试覆盖聊天入口结构、输入区与滚动区分离、键盘导航显隐、草稿保留、新建清理、历史抽屉搜索、记忆／日程／费用／偏好／连接呈现、通话控件回调和字幕关闭行为。通过原生图形引擎渲染后逐页检查，并修正导航文字及费用摘要对齐。Dialog关闭回调通过主线程消息队列执行，测试等待回调后再断言清理。

首次测试依赖下载遇到仓库限流／超时，补齐依赖并校验后，通过可选的Google Maven Central镜像完成验证。发布应用没有新增运行时依赖；测试镜像参数见[构建文档](../android-client.md)。完整统计见[build-summary.json](evidence/android-ui-20261204/build-summary.json)。

## 原生渲染预览

以下均为Robolectric Native Graphics离屏渲染，数据为合成样例；没有读取正式聊天、记忆或费用数据。画面不含真实设备状态栏。

![对话、历史、通话](evidence/android-ui-20261204/overview.png)

[空白对话](evidence/android-ui-20261204/chat-empty.png) · [记忆](evidence/android-ui-20261204/memory.png) · [日程](evidence/android-ui-20261204/agenda.png) · [我的](evidence/android-ui-20261204/my.png) · [连接](evidence/android-ui-20261204/connection.png) · [HTTPS连接](evidence/android-ui-20261204/connection-https.png) · [费用](evidence/android-ui-20261204/usage.png) · [窄屏大字号](evidence/android-ui-20261204/chat-narrow.png)

## 验证边界

本轮没有连接真机重测收音、蓝牙与外放回声、系统日历写入和通知送达。通话控件的离屏测试不会开启麦克风或请求模型。Go服务、数据库、PC Web与独立后台没有因本次原生UI改版进行部署或数据写入。
