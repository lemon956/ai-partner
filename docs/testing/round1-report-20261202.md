# 第一轮系统测试报告

执行窗口：2026-12-02～2026-12-03，Asia/Shanghai。结果登记日期：2026-12-03。范围依据：[192 条测试用例](test-cases.json)，未修改原有测试数据、步骤和预期来提高通过数量。

**本轮没有完成所有测试点的完整验收。** 已逐项登记 192 条用例：50 条通过、8 条失败、103 条部分完成、31 条受阻。部分完成与受阻均不计通过，也不把后端模拟测试替代两端网页操作、容器运行或真机测试。当前证据不足以签署全平台发布验收。

## 结果入口

- [交互测试导图](test-cases-interactive.html)：搜索编号，点用例查看实际结果、未完成部分和证据。
- [FreeMind 导图](test-cases.mm)：含全部用例步骤、预期和本轮结果，可导入支持该格式的工具。
- [192 条逐项结果表](round1-case-results-20261202.md)：按模块列出状态、实际与剩余检查。
- [CSV 结果](evidence/round1-20261202/case-results.csv)及 [JSON 结果](evidence/round1-20261202/case-results.json)：用于筛选、后续回归和导入。
- [完整详细用例](test-cases-detailed.md)：保留验收标准，追加本轮执行记录。

| 状态 | 数量 | 判定规则 |
| --- | ---: | --- |
| 通过 | 50 | 本例要求的步骤和参数有完整证据 |
| 失败 | 8 | 已执行部分出现与原预期不符；其他未测参数仍列出 |
| 部分完成 | 103 | 部分检查有效，尚缺其他步骤、参数或平台 |
| 受阻 | 31 | 关键环境或浏览器测试连接不可用，不能完成整例 |
| 待执行 | 0 | 无整例遗漏登记；不表示所有子步骤都已执行 |

这些是用例处置数量，不是功能通过率。特别是多数 Web 用例要求 PC 和移动 Web 分别操作：后端测试通过、只做 PC 页面，仍记部分完成。8 条失败用例也没有宣称其他所有参数已经执行。

## 模块结果

| 模块 | 通过 | 失败 | 部分完成 | 受阻 |
| --- | ---: | ---: | ---: | ---: |
| 访问认证与设备凭据 | 4 | 0 | 6 | 0 |
| 文字聊天与流式消息 | 1 | 1 | 9 | 1 |
| 管理后台与配置文件 | 0 | 0 | 10 | 0 |
| 模型目录、能力绑定与服务测试 | 0 | 6 | 10 | 0 |
| 短期上下文与摘要 | 4 | 0 | 4 | 0 |
| 长期记忆构建、更新与遗忘 | 10 | 0 | 12 | 0 |
| RAG、匹配度与时间衰减 | 6 | 0 | 4 | 0 |
| 图片双向收发与消息语音 | 0 | 0 | 9 | 3 |
| 实时通话 ASR → 聊天 → TTS | 6 | 0 | 8 | 6 |
| 外部搜索、时钟与 MCP | 3 | 0 | 6 | 0 |
| 提醒调度、事件与通知 | 4 | 0 | 8 | 0 |
| 本地日历、连接器与同步 | 2 | 0 | 5 | 5 |
| Web 策略、安全入口与网关 | 0 | 0 | 6 | 3 |
| 隐私、隔离与攻击输入 | 2 | 1 | 5 | 0 |
| 部署、升级、备份与稳定性 | 0 | 0 | 1 | 9 |
| scratch 最小运行层专项 | 8 | 0 | 0 | 4 |

同一用例有多个平台或参数时，仅完成部分不会记作通过。逐项证据与剩余步骤见结果表。

## 环境、隔离和真实性

宿主为 Fedora 44 Workstation，Go 1.26 环境。使用独立 PostgreSQL 17.12 与 pgvector 0.8.7，在普通用户下运行。数据库来自本地已缓存的官方镜像中可读的运行文件，没有使用容器权限绕过。测试数据库为 `partner_round1`、`partner_round1_cli` 和临时恢复库；数据库只监听回环地址的专用端口。测试 schema 由夹具创建、结束时清理。

PC React 与移动 uni-app x Web 均做了生产构建。网页实际使用应用内 Chromium，测试过 390×844、768×1024、1440×900 的部分页面；没有把窗口尺寸调整称作 Android/iOS 真机兼容测试。浏览器精确版本本轮未采集。

模型使用本机可控 HTTP/WS 上游，覆盖协议、路由、持久化、状态和错误处理。记忆意图和提取结果由合成模型决定，因此只证明业务链按模型结果正确执行，**不证明生产模型的语义准确率、摘要保真、视觉理解、语音音质或真实延迟**。本轮没有调用正式模型密钥、公网搜索、真实用户日历或外部通知接收者；没有改动正式 `.env`、业务配置、信任库或宿主系统时间。

Docker socket 权限被操作系统拒绝，Podman 用户命名空间也不可用。因此镜像构建、scratch 镜像内自检及 Compose 升级/数据卷测试没有完成。三种移动端只完成源码导出，没有签名、编译安装包或安装真机。

环境及范围见 [环境记录](evidence/round1-20261202/environment.json)，文件指纹见 [源文件清单](evidence/round1-20261202/source-manifest.json)。目录不是 Git checkout，因此没有虚构 commit 标识。

## 已执行的验证

| 检查 | 本轮实际结果 | 证据 |
| --- | --- | --- |
| 既有 Go 全套 | 103 个顶层测试通过，0 失败、0 跳过；真实隔离数据库，启用 race | [汇总](evidence/round1-20261202/go-summary.json)、[原始日志](evidence/round1-20261202/go-tests.jsonl) |
| 代码覆盖 | companion 包语句覆盖率 71.5%；不等于导图覆盖率 | [coverage](evidence/round1-20261202/go-coverage.out) |
| Go vet | 退出 0 | [日志](evidence/round1-20261202/go-vet.log) |
| 客户端自动化 | 43 通过、0 失败、0 跳过；含媒体、传输及客户端状态模拟 | [TAP](evidence/round1-20261202/client-tests.tap) |
| 新增边界/验收集 | 41 个叶子断言：33 通过、8 失败、0 跳过；失败为2个向量边界及6种能力诊断输出；父节点不重复计数 | [汇总](evidence/round1-20261202/acceptance-summary.json)、[原始日志](evidence/round1-20261202/acceptance-tests.jsonl) |
| HTTP 管理/业务补测 | 12 个检查组：11 通过、1 不符，后者是 Content-Type 契约 | [原始结果](evidence/round1-20261202/api-checks.json) |
| 并发/超时/消息语音 | 4 个检查组通过；8 并发共 32 个独立聊天，0 失败；同会话并发 409；响应头超时 45.009 秒 | [原始结果](evidence/round1-20261202/supplemental-api.json) |
| 重启/故障/恢复 | 5 个原生检查组通过；范围限定为临时二进制与专用库 | [结果](evidence/round1-20261202/lifecycle-checks.json) |
| 工具边界 | 超调用数拒绝、阻塞搜索约 1 秒失败、不存在事件源拒绝且无订阅落库 | [日志](evidence/round1-20261202/tool-boundaries.jsonl) |
| GNOME 系统日历 | 专用 D-Bus 与临时 EDS 日历真实创建、去重、读取、修改、删除通过 | [日志](evidence/round1-20261202/gnome-calendar.log) |
| Web 及原生准备 | PC、移动 Web 构建成功；Android/iOS/Harmony 源码导出成功 | [PC](evidence/round1-20261202/frontend-build.log)、[移动 Web](evidence/round1-20261202/mobile-build.log)、[Android](evidence/round1-20261202/prepare-android.log)、[iOS](evidence/round1-20261202/prepare-ios.log)、[Harmony](evidence/round1-20261202/prepare-harmony.log) |
| 原生运行层 | RT-01～08 本轮重跑通过；非容器 UID 1000 | [JSON](evidence/round1-20261202/runtime-check.json)、[日志](evidence/round1-20261202/runtime-check.log) |

RT-08 自带的无数据库执行分支是 47 通过、56 跳过；本轮另外接入专用数据库的完整 Go 测试是 103 通过、0 跳过。这是两次不同范围的执行，不能混算或把跳过项当作集成通过。

### 网页与媒体

实际做了 PC 登录、匿名隔离、模型能力下拉、配置保存/刷新/撤销、中文及 emoji 聊天、停止/恢复、401、429、异常 EOF、响应头超时、助手图片显示/刷新、单条 TTS 和测试对话删除。移动 Web 实际验证同源登录复用、聊天、独立设置/撤销、记忆写入/遗忘、设备页说明和 HTTP 实时入口关闭。

PC/移动均用无固定“请记住”关键词的偏好表达触发了即时记忆，记忆页可见用户来源、置信度和稳定周期。PC 用“关于温水的习惯不用再留着了”触发真实遗忘。用户本次确认后，只删除了隔离测试数据；没有沿用上一轮对正式数据以外范围的删除授权。

网页图片文件选择器和网络故障注入期间，测试连接分别中断。前者无法确认文件完成选择，后者恢复后流已完整结束，**没有证据证明断网注入生效**。这些属于测试执行障碍，不记作产品上传/断网功能失败。对应界面步骤仍需重新执行。没有在报告中引用不存在的截图文件，网页证据是本轮 AX/DOM 观察的文字记录：[首组](evidence/round1-20261202/browser-initial-observations.json)、[补测](evidence/round1-20261202/browser-followup-observations.json)。

### 记忆、时间和恢复

新增检查覆盖 3/4/5 轮阈值、失败/中断不计完成轮、0.74/0.75/0.76 置信度、伪造来源与 NaN 拒绝、最近 6 条上下文、4 图窗口、图片大小/像素边界、不完整日历快照、到期前不触发、遗忘不取消提醒，以及免打扰边界。

衰减以注入时间计算 t=0/90/365 天；召回优先级降低而事实正文、置信度及 active 状态保持。重复 10 次召回不更新用户确认时间。已有集成测试还检查旧批次防覆盖、遗忘防复活、向量版本隔离和摘要失败事务回滚。

真实停止再启动临时 Go 二进制后，`streaming` 消息成为 `interrupted` 且保留部分文本，`running` 任务回到 `pending`，后续聊天可用，配置和模型目录相同。真实停止专用 PostgreSQL 时，既有设备会话返回 503 且未清除凭据；恢复后原凭据和会话数据可读。

备份演练是 `pg_dump` → 同机新数据库 `pg_restore` → 新配置启动第二个临时进程，业务导出一致、称呼配置恢复，实测约 0.291 秒。该测量仅来自微型合成数据集，不是生产恢复时间，也没有完成异机、Compose 卷或系统信任恢复。

### TLS 和证书

使用缓存官方 Caddy 2.11.9 的原生程序、独立持久目录和 `skip_install_trust`。OpenSSL 对 IP 无 SNI、IP 有 SNI、localhost 域名三种入口均完成标准校验；HTTPS 健康检查使用显式提供的测试 CA，没有 `-k`。经过网关登录的 Cookie 含 Secure、HttpOnly、SameSite=Strict。

公开 CA 与 iOS 描述文件内 DER 相同、不含私钥；私钥路径 404。原生 Caddy 同目录重启后根证书文件摘要不变。**未安装 CA 到浏览器/手机，也未绕过浏览器证书警告**；因此不能把这些结果当作可信浏览器麦克风、容器重建或自有域名 ACME 验收。见 [TLS 结果](evidence/round1-20261202/tls-and-certificates.json)。

## 问题与复现

未修改产品实现来修复这些问题。用例优先级与问题严重度分别记录；没有因某例标 P0 就自动把其全部观察定为 P0 故障。

| 编号 | 级别/性质 | 影响用例 | 实际问题 |
| --- | --- | --- | --- |
| F-01 | P1，校验缺口 | MODEL-12 | 通用 embedding 适配器接受请求 3 维却返回 2 维，也接受零范数向量 |
| F-02 | P1，诊断功能与验收标准不一致 | MODEL-08～13 | 模型测试只返回成功和耗时，缺少看图正文、生图、转写、音频、向量、排名的可核对结果 |
| F-03 | P2，错误提示 | CHAT-09 | 429 使用通用“检查连接、模型标识和密钥”，没有明确限流 |
| F-04 | P2，API 契约差异 | SEC-06 | `text/plain` 携带合法 JSON 仍可创建数据，未拒绝不支持的 Content-Type |
| OBS-01 | P2，帮助文案 | 不单独增加失败用例数 | 移动连接页仍写“HTTPS 或 localhost”可录音，并泛称连续实时通话，与现行策略矛盾 |

**F-01 复现**：配置通用 embedding，`embedding_dimensions=3`，模拟上游返回 `[{index:0,embedding:[1,0]}]`，调用 `CompatibleProvider.Embed`；实际无错误。返回 `[0,0,0]` 同样无错误。期望拒绝维度违约/不可用向量。下游 `vectorJSON` 另有零向量检查，本轮没有观察到其绕过后落库，所以不推断为记忆库已损坏。源码：[multimodal.go](../../backend/internal/companion/multimodal.go)；可重跑复现：[验收测试](../../backend/internal/companion/round1_acceptance_test.go)。

**F-02 复现**：在隔离后台依次选择已配置能力，点击模型测试。模拟上游返回合法能力输出，但测试响应只有 `{"ok":true,"latency_ms":...}`，PC 模型面板没有输出预览/播放。现有界面本来就把这些操作定位为连通性探测，因此这里记录的是**导图要求的能力诊断尚未实现**，不是宣称所有模型协议或业务能力均不能工作。聊天生图、消息 TTS 和其他适配器另有成功证据。源码：[admin.go](../../backend/internal/companion/admin.go)。

MODEL-07 原预期写的是“文本/状态”，成功状态本身满足其中的状态分支。本轮初版断言误强制要求文字正文，已纠正并保留 [纠正前汇总](evidence/round1-20261202/acceptance-before-contract-review-acceptance-summary.json)；**不把该项算入 F-02 或失败数**，其移动端/鉴权失败组合仍记部分完成。新增工具夹具曾把 `search.web` 写反，初次失败属于测试夹具错误；修正工具名后重跑通过，保留 [夹具错误日志](evidence/round1-20261202/tool-boundaries-fixture-error.jsonl)，没有计为产品缺陷。

**F-03 复现**：模拟聊天上游返回 429，在 PC 发送消息；页面正确结束失败状态，下一次能成功，但原因提示没有指出限流。应明确“请求过多/额度或限流”，同时保持失败状态与锁释放。源码：[provider.go](../../backend/internal/companion/provider.go)。

**F-04 复现**：带有效测试认证，向 `/api/memories` 发送 `Content-Type: text/plain`，正文为合法记忆 JSON，实际 201，测试创建的数据随后删除。按导图“不支持类型拒绝”的标准应返回明确 4xx。已观察路径仍要求认证/Origin，**没有发现鉴权或 CSRF 绕过**。需在修复时明确采用严格 MIME 契约还是调整公开接口文档，不能把这项放大为安全漏洞。源码：[server.go](../../backend/internal/companion/server.go)。

另有契约待澄清：不存在记忆的 `/recalls` 集合查询返回 `[]` 与 200；导图 SEC-05 泛称错误 ID 均为 4xx。集合返回空并不自动意味着缺陷，故本轮不单独新增产品问题；该例其他恶意正文/显示步骤仍未完整执行。

## 未完成范围和下一轮入口

31 条受阻、103 条部分完成的具体缺项逐条写在结果表和导图，不用“环境问题”笼统覆盖所有缺口。主要分为：

1. **网页补测**：PC/移动后台各字段和异常参数、附件选择/移除/转写编辑、双标签冲突、真实断网、完整响应/数据库核对。浏览器工具中断只是其中部分项目的障碍；其余未做步骤如实记部分完成。
2. **受信任 HTTPS 与音频**：已信任的浏览器/手机环境，权限拒绝/迟到、麦克风轨道释放、AudioWorklet、真实播放和 Web Push。CLI TLS 通过不能代替这些项目。
3. **原生/桌面平台**：Android 14 起、iOS 15/16 与 17+、HarmonyOS 5.0.2/API 14 起，签名安装/升级/日历权限/蓝牙与系统中断；Ubuntu GNOME、macOS、Windows Outlook 实际连接器。
4. **容器/部署**：有权限的独立 Compose 项目、旧发布镜像和新数据卷，scratch 内 DNS/TLS/UID 65532、重建 CA、升级与异机恢复、自有域名 ACME。
5. **专用组合与长期观测**：结果表中的未补齐业务组合；受控长时间负载、资源趋势、真实供应商准确率和音质。测试进程跨日空闲存活不是 24 小时压力或泄漏测试。

建议先修复 F-01 和澄清/实现 F-02，再按 CSV 的失败项回归；同时补齐部分完成的业务组合。真机、容器、HTTPS 和长时间项目作为独立验收批次，不从本轮自动继承通过。

## 重跑与清理

新增 Go 测试使用 `acceptance` build tag，浏览器夹具使用 `browserfixture` tag。普通构建/既有测试不自动启动夹具或执行故意保留的失败断言。复现需要专用 PostgreSQL 测试 DSN，命令不包含正式密钥：

**Bash / Zsh · Fish**

```sh
cd ai-partner/backend
env PARTNER_TEST_DATABASE_URL='postgresql://测试用户@测试主机:端口/独立测试库?sslmode=disable' go test -race -count=1 ./...
env PARTNER_TEST_DATABASE_URL='postgresql://测试用户@测试主机:端口/独立测试库?sslmode=disable' go test -race -tags acceptance -count=1 -run '^TestRound1' ./internal/companion
```

第二条当前预期失败，原因是保留 F-01/F-02 复现，不应删除断言使其变绿。Python 补测脚本只允许本轮 `/tmp/partner-round1-20261202` 的隔离清单；不是正式环境通用巡检脚本。`record_round1_results.py` 只整理已审核结果，不执行测试。

测试结束关闭自建网页标签、恢复浏览器尺寸，保留用户原有导图标签。临时服务、数据库和 schema 清理的最终状态见 [清理记录](evidence/round1-20261202/cleanup.json)。保留了仅含合成资料的测试证据；没有执行正式数据删除、系统 CA 安装或主机配置修改。
