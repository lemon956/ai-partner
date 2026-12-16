# Android 原生 UI 重设计测试报告 · 2026-12-11

本轮对 Kotlin 原生 Android 的聊天、通话、记忆和日程实施 UI 重设计，同时退役 uni-app x 代码与构建入口。测试在 Fedora 开发机、JDK 17、SDK 35、Robolectric 4.18 / Android API 34 原生图形环境执行；页面使用合成测试数据，不调用真实模型，不读取个人聊天和日历。

## 结果

| 检查 | 实际结果 | 范围 |
| --- | --- | --- |
| Android 原生测试 | **37 通过，0 失败/跳过** | UI 23、录音交互 10、协议 4 |
| Release 构建与签名 | 通过 | 0.4.0 / code 400，min SDK 34，target SDK 35；apksigner 验证 |
| Android Release lint | 0 error、13 warning | 工具更新、现有明文连接策略、自定义 View 工具构造、抽屉点击辅助语义及本地化字符串；没有把 warning 计为已消除 |
| Go 全量隔离数据库回归 | **252 顶层通过、0 失败、3 跳过** | 旧路由退役、配置兼容及其余业务回归 |
| Go race | **252 顶层通过、0 失败、3 跳过** | 与普通测试分开记录，不相加 |
| Go 静态构建 / vet / 自检 | 通过 | 本机静态二进制；CA 118、时区和临时目录正常；UID 1000，非容器验证 |
| 独立后台 | 39 测试通过、生产构建通过 | 移除移动静态目录配置后的契约检查 |
| PC Web | 生产构建通过 | 更新后的独立网页产物 |
| Python 脚本 | 13 通过 | 现有部署/测试辅助脚本回归 |
| Compose | 两份配置校验通过 | 主配置及隔离测试配置；未重新构建镜像或重启现有服务 |

三个 Go 跳过项为 `TestArkBiographyBrowserFixture`、`TestPurposeBrowserFixture`（浏览器专用 fixture 需显式启用）与 `TestGatewayCaddyAcceptsAllGeneratedModes`（可选 Caddy 验证）。本轮没有重新执行浏览器交互验收或网关容器验收，不把跳过项算作通过。

完整原始结果：[结果清单](evidence/android-redesign-20261211/results.json)、[Android 构建日志](evidence/android-redesign-20261211/android-redesign-release-20261211.log)、[Go 普通](evidence/android-redesign-20261211/android-redesign-go-all-20261211.jsonl)、[Go race](evidence/android-redesign-20261211/android-redesign-go-race-20261211.jsonl)、[lint](evidence/android-redesign-20261211/lint-results-release.txt)。

## 本轮新增验收点

下表每条都通过，但范围限于原生 View 和模拟依赖；不是实机音频/日历验收。完整步骤同时加入[测试用例导图](test-cases-interactive.html)，编号 ANDUI-01～11 和 RETIRE-01。

| 编号 | 输入与操作 | 预期与实际 | 证据 / 自动化方法 |
| --- | --- | --- | --- |
| ANDUI-01 | 空会话点“我想让你记住一个偏好” | 只填入草稿；没有消息、网络生成或记忆写入 | `welcomeSuggestionsOnlyFillTheDraftAndNeverSend` |
| ANDUI-02 | 助手纯音频回复；展开转写；再显示流式纯图片回复 | 转写默认折叠、点击展开；语音有时长；图片不显示等待占位 | `assistantAudioOnlyRepliesFoldTranscriptAndImageOnlyRepliesHaveNoWaitingLabel`；[多模态](evidence/android-redesign-20261211/chat-multimodal.png) |
| ANDUI-03 | 粗体、行内/围栏代码、HTTPS 链接与 javascript 字样 | 代码正文保留，安全链接有 URLSpan，脚本文字不生成可执行链接，未结束标记保持原文 | `replyFormattingKeepsCodeContentAndOnlyCreatesHttpLinks` |
| ANDUI-04 | 加载 40 条合成消息，向上滚动，再更新助手回复 | 保持 scrollY=200；显示“回到最新回复”；点击后跟随最新内容 | `newRepliesDoNotPullTheReaderAwayFromHistory`；[历史阅读](evidence/android-redesign-20261211/chat-reading-history.png) |
| ANDUI-05 | 播放超过旧 60 秒录音大小的助手合成音频；声明/未知长度超限 | 2MiB 回复可读取；声明及实际超过 20MiB 都拒绝，避免无界读入；用户录音限制不变 | `assistantAudioAcceptsLongerRepliesButRejectsUnboundedBodies` |
| ANDUI-06 | 输入普通与核心记忆；搜索无结果；切到待确认空列表 | 核心优先分组；三种空态不混用；搜索有清空操作 | `memoryGroupsCoreItemsAndDistinguishesSearchFromPendingEmptiness`；[记忆](evidence/android-redesign-20261211/memory.png) |
| ANDUI-07 | 日程更多菜单；显示日历同步失败 | 生活事件/通知/设备/说明都可达；同步失败有文字；顶部两个操作各 48dp 且无重叠 | `agendaKeepsSecondaryDestinationsAndUsesCalendarSyncState`、支持页截图测试；[日程](evidence/android-redesign-20261211/agenda.png)、[按钮几何](evidence/android-redesign-20261211/agenda-actions.json) |
| ANDUI-08 | 夜间模式显示聊天并计算语义色对比度 | 正文/画布、次要文字/表面、主按钮文字/填充均 >=4.5:1 | `nightThemeUsesReadableNativeSurfaces`；[深色](evidence/android-redesign-20261211/chat-night.png) |
| ANDUI-09 | 800×1100dp 平板，显示合成位图和输入框 | 88dp 导航栏；图片宽高有效且不超出主内容；输入区可用 | `tabletUsesARailAndKeepsImagesAndInputWithinTheMainPane`；[平板](evidence/android-redesign-20261211/chat-tablet.png) |
| ANDUI-10 | 320×640dp、1.5 倍系统字号，通话报错并展开原因 | 挂断仍 >=48dp 且在视口内；不可用操作禁用；原因可查看；聊天输入/发送可用 | `largeSystemFontKeepsCallActionsVisibleAndErrorsInspectable`；[通话错误](evidence/android-redesign-20261211/call-large-font.png)、[大字号聊天](evidence/android-redesign-20261211/chat-large-font.png) |
| ANDUI-11 | 窗口从手机改到平板再回手机 | 导航形式切换；草稿、附件、当前消息保留 | `resizingTheWindowPreservesDraftAttachmentsAndCurrentMessages` |
| RETIRE-01 | 扫描删除路径，校验 Compose、静态路由及旧 YAML 加载/导出 | 无维护中的 uni-app x 源码/构建入口；`/client/` 和旧资源返回 410；旧字段可读且不再导出；桌面 Swift 文件保留 | Go `TestDesktopAdminAndRetiredMobileRoutes`、`TestLegacyMobileConfigurationLoadsAndIsRemovedFromExport`；[删除清单](evidence/android-redesign-20261211/uniapp-removal-20261211.json) |

原有回归同时覆盖：聊天输入区独立于消息滚动、键盘隐藏导航、草稿切页、新会话、历史搜索、回复与语音转写、通话回调/连接计时/关闭、关闭字幕、录音松开发送/上滑取消/超时/短按/系统取消/异常、协议与登录转发限制等。测试源为 `android/app/src/test/java/io/partner/companion/`，XML 结果归档在同一证据目录。

## 截图与修正

- [聊天空态](evidence/android-redesign-20261211/chat-empty.png)、[聊天内容](evidence/android-redesign-20261211/chat-conversation.png)、[通话](evidence/android-redesign-20261211/voice-call.png)、[记忆](evidence/android-redesign-20261211/memory.png)、[日程](evidence/android-redesign-20261211/agenda.png)均为原生 View 离屏渲染，已逐一查看。
- `before/` 保留修改前已有 0.3.0 原生预览；它是历史合成样例截图，不是本轮实机重新采集的基线。
- 补测修正了：平板图片按内容区限宽、输入区/导航重建保留状态、搜索重复图标、通话顶部重复状态，以及助手音频被用户录音大小误拦截。
- 修改中曾出现测试代码括号和夜间 qualifier 顺序错误，修正后最终完整构建和 37 项测试通过；早期失败日志不用于最终通过判断。

## 未验证范围

没有连接真机、自动安装 APK 或调用真实语音模型。麦克风权限弹窗、蓝牙/回声/扬声器、真实插话延迟、系统日历读写与通知、TalkBack 顺序、真实键盘/系统栏、实际旋转/折叠设备仍需设备验收。Robolectric 的按钮回调和 View 几何不能替代这些检查。iOS/鸿蒙旧工程已删除，当前不提供对应安装包。

## 安装与复现

签名包：[partner-0.4.0-release.apk](../../.build/android-native/partner-0.4.0-release.apk)。SHA256：`fa3cef4d5c6cc00ab11f8593bd5cf34b50f21cb88a628a053864506c4bf75673`。签名未更换，[验证记录](evidence/android-redesign-20261211/android-redesign-apk-signature-20261211.txt)只包含公开证书信息。源码和配置不含发布私钥。

**Bash / Zsh · Fish**

```sh
bash scripts/build-native-android.sh
adb install -r .build/android-native/partner-release.apk
npm --prefix admin test
npm --prefix admin run build
npm --prefix frontend run build
python3 scripts/build_test_mindmap.py --check
```

应用通过现有 Go 后端地址连接；本轮不重启现有服务。服务更新仍需按[部署文档](../deployment.md)重新构建。技能来源、实际安装位置及摘要见[技能记录](evidence/android-redesign-20261211/skills.json)，设计取舍见[设计说明](../design/android-native-ui-20261211.md)。
