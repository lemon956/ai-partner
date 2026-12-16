# 隐私授权、多机器人与语音状态验证（0.6.0）

日期：2026-12-12。确认范围：每个机器人独立人设、生平、聊天和电话记录，共享个人长期记忆；移动权限统一由“我的 → 隐私设置”管理，AI 可在聊天提出授权按钮；语音消息隐藏转写过程，顶部显示对方输入状态。

## 结果

| 检查 | 结果与范围 |
| --- | --- |
| 后端全量 | 462 个测试事件通过（含子用例）、0 失败、3 个显式环境/浏览器专项跳过；真实隔离 PostgreSQL、合成模型 |
| 角色/权限专项 | 验证角色提示词与消息分离、共享来源记忆、角色归档、默认角色不被“审核并添加”改变、全局交流风格可更新、权限状态有界及无授权前写入 |
| Android | 63 项 JVM/UI 测试通过；Release 构建成功；Lint 0 errors、13 warnings |
| 后台 | 42 项测试通过；生产构建通过 |
| PC Web | TypeScript/生产构建通过，真实 Go/PG 浏览器流程通过 |
| 浏览器后台操作 | 实际点击“审核并添加”，验证默认角色保留且新角色进入客户端列表；未调用真实模型 |
| APK | 0.6.0 / versionCode 600；v2 签名验证通过，与 0.5.0 使用同一发布证书 |

[机器可读汇总](evidence/companion-privacy-20261212/verification.json)、[浏览器逐项检查](evidence/companion-privacy-20261212/browser-checks.json)、[审核添加检查](evidence/companion-privacy-20261212/admin-checks.json)、[公开签名验证](evidence/companion-privacy-20261212/apk-signature.txt)。完整本机日志在 `.build/companion-privacy-*`，原生 XML 报告在 `android/app/build/test-results/testDebugUnitTest`。

全量跳过的两个浏览器 fixture 及 Caddy 网关专项不计作通过。本轮单独启用了最终 `TestPurposeBrowserFixture` 并完成网页与后台业务操作，主动停止后测试 PASS、清理隔离 schema。前一轮超时留下的本轮合成 schema 按专有测试设备标记识别并清理，排除了当前 fixture，未访问正式数据库。

## 关键行为验收

| 编号 | 已覆盖 |
| --- | --- |
| PRIV-01 | “我的”具有隐私入口，七项开关对应真实运行时或单次选择范围；不申请整库存储、联系人或定位 |
| PRIV-02 | 非授权按钮行为不弹系统权限框；聊天先展示按钮，点击后只请求该项必要权限 |
| PRIV-03 | 授权拒绝不执行后续动作，草稿保留；系统撤销与本机关闭分别反映在新状态中 |
| PRIV-04 | 别的设备或未知能力不能生成授权控件；服务器拒绝未知权限字段与缺少原生上下文的请求 |
| PRIV-05 | 普通工具关闭时只开放权限按钮请求；混合规划的额外日历写入不执行 |
| PRIV-06 | 请求绑定设备、会话与用户消息；继续时重新发送权限状态，输入框里另存的文字与附件不被清空或带入续办消息 |
| BOT-01 | 仅已审核人物进入机器人列表，未审核创建请求被拒绝；原有记录保留在原助手下 |
| BOT-02 | 各机器人原始消息/短期上下文分开，后台上下文不串入另一份角色生平；同一用户长期事实可被两方召回 |
| BOT-03 | 机器人切换恢复各自草稿；开启新分段记录不增加机器人条目；旧记录在二级入口保留 |
| BOT-04 | 电话记录带机器人身份；移除配置后旧角色及快照保留，原始消息不被猜测重分配 |
| BOT-05 | 审核添加不切换默认角色；已有角色快照不冻结全局交流方式 |
| VOICE-01 | 本地语音条即时呈现，可播放；发送中不显示转写文字或技术进度，顶部呈现输入提示 |
| VOICE-02 | 完成/停止后移除输入提示；失败保留重试/丢弃；原有 PCM/WAV、长按、上滑取消和超时发送回归通过 |
| UI-01 | 原生侧栏保持左侧滑动与遮罩；隐私页面和授权卡复用既有色彩、间距及触控规范；深色和大字号截图检查 |
| UI-02 | PC/412px 窄屏无整页横向溢出，机器人与通话不再以分段会话作为侧栏主列表 |

## 可查看的界面

- [隐私设置](evidence/companion-privacy-20261212/android-privacy-settings.png)、[深色大字号](evidence/companion-privacy-20261212/android-privacy-night-large.png)。
- [聊天授权按钮](evidence/companion-privacy-20261212/android-chat-permission-request.png)、[语音条与顶部输入状态](evidence/companion-privacy-20261212/android-voice-message-typing.png)。
- [原生机器人侧栏](evidence/companion-privacy-20261212/android-history-drawer.png)、[电话记录](evidence/companion-privacy-20261212/android-history-calls.png)。
- [PC 机器人页面](evidence/companion-privacy-20261212/web-companions.png)、[窄屏侧栏](evidence/companion-privacy-20261212/web-companions-narrow.png)、[后台审核列表](evidence/companion-privacy-20261212/admin-companions.png)。

原生截图来自合成数据和 Robolectric 渲染；浏览器使用真实本机 Chrome 与隔离服务。它们不是用户手机或正式配置的截图。

## 安装与现场边界

安装包：`.build/android-native/partner-0.6.0-release.apk`。SHA256：`86a1c7b9dbc1bafb5daeb6076d96f3a4189dd2f0ef1074e3199fef9ab93617fa`。

当前会话没有正式 Docker socket 权限，未重新部署正式服务。需正常执行 `sudo docker compose up -d --build`，运行数据库迁移 18，再覆盖安装 APK；原签名与数据可以沿用。

仍需真实设备验证 Android 系统弹窗、永久拒绝/设置返回、麦克风与蓝牙硬件、后台权限撤销，以及鸿蒙 7 + 卓易通宿主权限的映射。界面关闭的是应用内访问许可；真实系统撤权须从隐私模块进入系统设置，本地开关不会伪称已撤销内核授权。AI 的实际语义选择依赖所配模型，本轮验证的是合成规划、真实 API、权限控件及状态约束，没有用真实付费供应商替代专项语义验收。

实现及使用规则见[隐私与机器人](../privacy-and-companions.md)。所有既有日程继续由目标系统日历提醒，没有恢复独立应用闹钟。
