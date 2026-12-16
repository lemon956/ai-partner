# 陪伴、通话、语音消息与能力自检验收

本轮跨2026-12-04至2026-12-05，交付Android 0.3.0（300）与Go后端0.4.0源代码。完整保留用户原来的七项改动，随后追加按钮间距、微信式语音消息和能力自检，没有用新增要求替换原任务。继续采用Kotlin原生View和已有清新淡雅设计体系；[原agy设计来源](../design/android-ui-agy-20261204.md)保留。

## 功能结果

| 要求 | 实现与边界 |
| --- | --- |
| 通话独立记录 | 新会话区分chat/call；电话使用独立ID、连接状态、起止时间和时长，实录不进入文字历史，不清空文字草稿。兼容旧客户端申请电话时自动分配新ID。历史混合记录不猜测拆分。 |
| 左侧历史抽屉 | 左边缘弹出，260ms进入、200ms退出，遮罩、返回、左滑收起；可切换文字/通话、搜索与按日期分组。通话实录只读查看并可重拨。 |
| 提醒与类别 | 原有持久化调度继续使用；发现正式环境自动工具关闭，已开启该开关。提醒是调度任务，日历是起止安排，生活事件是长期跟进资料；新增类别说明与生活事件转提醒入口。没有真正执行时不能宣称创建成功。 |
| 用量统计 | 日期/币种/维度/指标筛选，每日柱形图、分类条形图、可排序横向统计表、分页调用明细。未知输入/输出/缓存Token与费用分别保留，不当0，不合并币种。 |
| 功能分区与间距 | 加号分为表达与创作、日程提醒、会话工具；保留独立录音转文字与音频导入。触点约48dp，芯片与按钮保留间隔，底部导航图文中心一致；转写展开不裁切。 |
| 电话接通过程与5秒开场 | 本地呼叫/接通音、连接动画、实际接通后计时、静音/设备/打断/挂断。5秒初次静默后仅开场一次，PCM语音活动与ASR均可取消。优先近期安排、适合的记忆与允许跟进的未解决事件；其次按公开兴趣搜索有可验证日期的近7天新闻；无可靠结果自然闲聊。开场不伪造用户发言或记忆证据。 |
| 外部工具 | 内置时间、提醒、日历、设备，以及兼容搜索/SearxNG/Tavily/MCP适配器可配置。正式搜索仍未开启且缺少地址；没有伪称已连通外部搜索。 |
| 微信式语音消息 | 按住约200ms开始、松开发送、上滑72dp取消、移回恢复、60秒自动发送；取消区超时丢弃，短按和系统取消不发送。保存可播放WAV和可展开转写，失败保留待发录音，客户端编号核对重试；不清空键盘草稿。 |
| 能力自检 | 模型按语义给出受限信号，程序重读最新配置并提供补充说明；遗漏信号的常见受限表达经过有界语义复核。区分已实现未开启、模型/密钥/端点缺失、测试失败与尚未内置。提供字段和后台步骤，不输出密钥、不自动试连付费服务、不修改配置。Android还显示实际本机权限和系统设置入口。 |

## 验证结果

- Go全量：141项顶层测试通过，0失败；使用隔离PostgreSQL/pgvector的独立测试schema。[测试摘要](evidence/companion-features-20261205/go-summary.json)。
- Go竞态检测：16项通话、音频、自检和用量专项通过，无数据竞态。[摘要](evidence/companion-features-20261205/race-summary.json)。
- Android：26项通过，0失败、0跳过，其中录音10项、原生UI布局12项、协议4项。覆盖真正WAV的模拟HTTP上传、保留音频/草稿、取消/超时、气泡转写、通话状态、独立记录、抽屉和统计图。[构建摘要](evidence/companion-features-20261205/build-summary.json)。
- Android Lint：0错误、13警告，含工具链版本、程序创建的自定义View、文本国际化及按需求允许HTTP的网络配置；不是零警告。[完整输出](evidence/companion-features-20261205/android-lint.txt)。
- PC Web、移动Web、独立管理后台构建通过；移动客户端通用逻辑59项测试通过。移动Web使用既有HBuilderX Web编译器，原生Android不依赖它。
- Go静态二进制构建与`--check-runtime`通过（临时目录、时区与公开CA）；没有代替正式Docker容器验收。
- APK包名io.partner.companion、versionCode300、Android14/API34及以后，target35。APK v2签名和16KB ZIP对齐通过，沿用旧签名，可覆盖安装。[签名](evidence/companion-features-20261205/companion-signature.txt)、[包信息](evidence/companion-features-20261205/companion-package.txt)。

APK SHA-256：`1562f7808d82eb256f4b8902651fd021c7eecbf6fdb06937853cc8f1df4c0f0d`。公开签名证书SHA-256：`97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce`。

## 原生截图

截图为Robolectric API34的Native Graphics渲染和合成数据，不是真机截图。动画测试检查位移变化与边缘位置，不能代表真机的实际帧率或精确耗时。

[按住说话](evidence/companion-features-20261205/chat-hold-voice.png) · [录音中](evidence/companion-features-20261205/chat-recording-hud.png) · [上滑取消](evidence/companion-features-20261205/chat-recording-cancel.png) · [语音气泡](evidence/companion-features-20261205/chat-voice-bubble.png) · [展开转写](evidence/companion-features-20261205/chat-voice-transcript.png)

[历史抽屉](evidence/companion-features-20261205/history-drawer.png) · [通话记录](evidence/companion-features-20261205/history-calls.png) · [正在接通](evidence/companion-features-20261205/call-connecting.png) · [通话中](evidence/companion-features-20261205/call-connected.png) · [功能分区](evidence/companion-features-20261205/chat-features.png) · [用量图表](evidence/companion-features-20261205/usage-dashboard.png) · [完整统计表](evidence/companion-features-20261205/usage-dashboard-full.png)

## 部署与未验证范围

正式服务只读核对仍为0.3.0，健康正常；自动工具开关已启用，搜索未启用且服务地址缺失，MCP未配置。本轮未改模型或密钥，也未读取私人聊天验证。新接口和数据库第10、11版迁移还需部署；构建APK不会升级后端。当前进程不能操作正式Docker守护进程，sudo受系统no-new-privileges限制，并非自动审批拒绝。

在项目根目录执行：

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build partner
```

随后安装`.build/android-native/partner-0.3.0-release.apk`；继续使用原签名及已有数据库/配置卷。后端升级后`/api/health`应显示0.4.0；已登录的`/api/capabilities`应包含`voice.audio_messages=true`与`conversations.independent_calls=true`。

真机麦克风、扬声器/蓝牙路由、回声、系统日历与后台通知送达未在本轮重测；供应商实时模型和外部搜索没有发起实际付费测试。自动语义信号依赖模型遵守协议，复核失败不会伪造检查结论，仍有手动自检入口。应用后台被强停后的通知即时性受系统限制。配置与用法见[Android说明](../android-client.md)、[能力自检](../capability-diagnosis.md)、[实时通话](../realtime-voice.md)。
