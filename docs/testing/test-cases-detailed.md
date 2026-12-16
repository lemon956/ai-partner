# 个人陪伴助手 · 详细测试用例

更新日期：2026-12-11T20:07:24.941919+08:00。共 17 个模块、312 个用例。

执行状态：通过 197，失败 0，部分完成 90，受阻 5，按用户要求延期 9，待执行 3，不适用 0，用户豁免（验收接受） 8。部分完成不计通过；时间、范围及剩余步骤见各条记录。最新结论见[测试报告](admin-drawers-20261211.md)。

思维导图：[FreeMind 格式](test-cases.mm)；数据来源：[结构化用例](test-cases.json)。

## 执行规则

- 每条参数化用例全部列出参数、平台和步骤都有证据才判通过；部分完成不计通过，保留未测步骤。
- 记录构建标识/环境/时间/输入/实际输出/证据，区分模拟上游、本机、容器与实机。
- 历史P0结果仅作参考；细化用例含额外条件时不继承整项通过。
- 破坏性、故障注入、时间推进和并发场景使用隔离环境；此文件没有授权改动正式数据。
- 真实性能/语义/音质用固定样本报告原始测量；没有测量的数据不填虚构阈值。
- partial表示已有部分有效执行证据但尚未完成整例；blocked表示关键环境或测试连接不可用；not_run表示本轮专用场景没有执行。
- waived表示用户明确豁免且验收接受；单独统计，不等于执行后实测通过。仅限记录的用例和范围，不扩展到其他未测点。
- deferred表示用户明确要求后续单独验收；与缺少外部条件的blocked分开统计，不等于通过或用户豁免。
- 2026-12-11 起旧 uni-app x 及移动 Web 工程已退役；带该环境的既有用例保留当时执行事实，不代表当前 Android 原生 UI 通过。新增 ANDUI 专项只覆盖明确记录的离屏原生环境。

P0/P1 表示在该功能属于发布范围时的验收优先级；不代表所有平台已验证或所有用例已经自动化。

## 访问认证与设备凭据

设计依据：`backend/internal/companion/auth.go`、`docs/client.md`

### 登录、共享会话和退出

#### AUTH-01 · 匿名页面与接口隔离 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。

**测试数据**：聊天、记忆、日程、后台及对应 API

**操作步骤**：

1. 匿名依次打开四类页面
2. 直接请求对应受保护 API

**预期结果**：

1. 要求身份验证且无私有内容
2. 受保护接口返回 401，错误体不带历史消息或密钥

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC匿名记忆/日程/后台显示登录；五类私有API均401，无业务数据；未完成：尚缺移动Web匿名四类页面逐项观察

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-A01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### AUTH-02 · 错误令牌后可正常登录 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。

**测试数据**：错误值 wrong-test-token 与正确测试令牌

**操作步骤**：

1. 先提交错误令牌
2. 再提交正确令牌并检查输入框与地址栏

**预期结果**：

1. 错误令牌被拒绝
2. 正确令牌可登录，输入值清空且不进入 URL

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC错误令牌被拒、正确合成令牌可登录；接口错误令牌401；未完成：移动端错误→正确登录及两端输入框清空/URL逐项检查未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-A02，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### AUTH-03 · 同源 PC 与移动 Web 复用会话 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。

**测试数据**：同源 /、/admin、/client/

**操作步骤**：

1. PC 登录后刷新并新开标签
2. 进入移动 Web 和后台再回聊天

**预期结果**：

1. 有效期内保持登录
2. 不重复要求原始访问令牌，私有数据可正常加载

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC刷新后保持登录；同源移动聊天、连接和移动设置直接复用HttpOnly会话，无需再次填写个人令牌

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-A03，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### AUTH-04 · 退出撤销当前会话 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。

**测试数据**：两个标签共享同一登录 Cookie

**操作步骤**：

1. 标签 A 退出
2. 标签 B 刷新并再次请求私有 API

**预期结果**：

1. 该会话后端失效且接口 401
2. 客户端私有状态清空并要求重新验证

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：PC退出后另一PC/移动标签刷新清空私有内容并要求登录；重新登录后移动退出、PC刷新同样失效。匿名私有API401。共享会话撤销后端验证承接历史测试。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-A04，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### AUTH-05 · 数据库故障不伪装成令牌失效 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。

**测试数据**：已登录 Cookie、可停止的独立数据库

**操作步骤**：

1. 停止隔离数据库并刷新
2. 恢复数据库后刷新和发送消息

**预期结果**：

1. 故障呈现服务暂不可用/503而不是凭据错误
2. 不清除有效 Cookie，恢复后能继续访问原数据

**执行状态**：部分完成

**结果范围**：用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。

**实际结果**：承接先前专用PG故障验证；本批用户在实际Compose测试数据库停止期间，以原设备会话请求私有API得到503而非401，恢复后原凭据读取原记忆成功。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/web-test-ops/results.json](../../docs/testing/evidence/web-test-ops/results.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/execution-audit.json](../../docs/testing/evidence/web-test-ops-20261204/execution-audit.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/post-run-verification.json](../../docs/testing/evidence/web-test-ops-20261204/post-run-verification.json)

**执行时间**：2026-12-04T01:35:35.193407+08:00

**历史参考**：P0-D04，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

### 设备凭据生命周期

#### AUTH-06 · 凭据过期与撤销 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。

**测试数据**：有效、过期、已撤销设备会话各一份

**操作步骤**：

1. 分别请求私有 API
2. 用被撤销凭据申请语音票据

**预期结果**：

1. 仅有效凭据成功
2. 过期/撤销请求失败，不能继续新建通话

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：有效/过期/撤销设备凭据验证通过；撤销会话不能使用语音票据；API补测撤销后401

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### AUTH-07 · 切换后端不串用凭据 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。

**测试数据**：服务 A、B 使用不同令牌

**操作步骤**：

1. 在 A 登录后切换到 B
2. 查看请求目标与凭据并切回 A

**预期结果**：

1. A 的凭据不发送给 B
2. 两个服务的登录和数据状态按地址隔离

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：A设备凭据访问B被拒401；客户端凭据按后端地址隔离的自动化通过；未完成：尚未在移动连接页实际切换A→B→A并记录发出的凭据

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)

**执行时间**：2026-12-03T14:12:41+08:00

#### AUTH-08 · 原始令牌不持久保存 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。

**测试数据**：同源浏览器登录及原生设备注册

**操作步骤**：

1. 完成登录并查看站点存储与 Cookie 属性
2. 检查后端会话记录

**预期结果**：

1. 浏览器不把原始令牌写入 localStorage/URL
2. Cookie 为 HttpOnly/SameSite，可信 HTTPS 下为 Secure，服务端仅保存会话摘要

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：服务端保存会话摘要；HTTPOnly/SameSite和真实Caddy HTTPS下Secure均核对通过；未完成：未完整检查两端站点存储中的原始令牌清理

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### AUTH-09 · 一次性设备桥接令牌 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。

**测试数据**：一份有效桥接凭据

**操作步骤**：

1. 成功兑换一次设备会话
2. 重放同一桥接请求

**预期结果**：

1. 首次取得绑定设备的会话
2. 重复兑换被拒绝，不签发第二份有效会话

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：桥接票据不能直接读业务；首次兑换成功，再次兑换401；未产生第二份有效会话

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### AUTH-10 · 认证信息不随跨站重定向泄露 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。

**测试数据**：模拟服务返回到另一测试源的 302

**操作步骤**：

1. 使用带测试密钥的服务请求触发重定向
2. 核对第二源收到的请求

**预期结果**：

1. 请求按策略拒绝跳转或不携带凭据
2. 第二源未收到访问令牌或模型 Key

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：TestServiceCredentialsNeverFollowRedirects：带合成Key请求被重定向策略拦截，第二源未收到凭据

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

## 文字聊天与流式消息

设计依据：`backend/internal/companion/server.go`、`android/app/src/main/java/io/partner/companion/ApiClient.kt`

### 消息生命周期

#### CHAT-01 · 正常 SSE 全链路 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。

**测试数据**：唯一标识 TEST-MAP-CHAT-A，固定回复 你好甲

**操作步骤**：

1. 新建会话并发送标识
2. 等待完成后核对历史和数据库

**预期结果**：

1. 一条用户消息对应一条助手消息
2. 状态 completed，页面可继续发送，无重复消息

**执行状态**：通过

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：实际测试容器上的PC/移动Web均收到中文emoji的一对消息，SSE delta/completed与持久化回归通过；PC刷新历史保持。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/browser-observations.json](../../docs/testing/evidence/web-continuation-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json](../../docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json)

**执行时间**：2026-12-03T20:13:50+08:00

**历史参考**：P0-C01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-02 · Unicode 跨分片解码 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。

**测试数据**：中文、emoji、换行按 UTF-8 字节拆片

**操作步骤**：

1. 发送请求并逐字节返回 SSE
2. 刷新重新打开该会话

**预期结果**：

1. 中文与 emoji 无乱码或丢字
2. 历史正文与流式完成正文完全相同

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：两端SSE以1字节HTTP块传输中文/emoji，流式与刷新历史正文完全相同，无重复或乱码；字节级边界/换行解析测试承接历史证据。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-C02，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-03 · 会话隔离 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。

**测试数据**：A/B 会话分别输入唯一暗号

**操作步骤**：

1. 交替发送和切换 A/B
2. 核对两份原始历史

**预期结果**：

1. 消息只出现在对应会话
2. 长期记忆共享不被误判为原始消息串会话

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：隔离会话分别保存PC与移动标识；32份并行独立会话各两条消息且未串正文；未完成：两端各自交替切换A/B的完整界面步骤未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-C03，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-04 · 停止长回复并再次发送 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。

**测试数据**：持续 60 秒的慢流

**操作步骤**：

1. 收到部分文本时点击停止
2. 重开会话后发送正常短消息

**预期结果**：

1. 部分文本保留并标记 interrupted
2. 上游取消、发送锁释放，下一轮能完成

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：两端60秒慢流收到部分正文后点击停止，重开/刷新保留片段并显示已停止，下一轮成功；上游取消/锁释放承接历史Go验证。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-C04、P0-C05，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-05 · 同会话并发提交 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。

**测试数据**：两个标签同时向一个会话发送

**操作步骤**：

1. 阻塞第一个流
2. 第二个标签提交后释放第一个流

**预期结果**：

1. 后端返回冲突 409 而不是并发生成
2. 不会多写一份重复用户轮次或永久占锁

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：PC双标签和PC占用+移动提交均拒绝并发，原文保留，取消首流后手动重试成功。持久化仅各1条用户消息，无重复或永久锁；F-06界面误标停止已修复并复测。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

#### CHAT-06 · 空内容校验 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。

**测试数据**：空串、纯空白、无图片

**操作步骤**：

1. 分别点击发送或直接调用消息 API
2. 再提交正常文字

**预期结果**：

1. 空输入被明确拒绝
2. 不产生空消息或模型调用，之后正常发送可用

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：空串和空白API422、数据库未存空消息；PC空输入发送按钮禁用；未完成：移动空白输入及异常后正常消息的对应完整步骤未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 异常、恢复与状态真实性

#### CHAT-07 · 真实断网后恢复 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。

**测试数据**：慢流已输出部分内容

**操作步骤**：

1. 只断开被测页面的网络
2. 恢复网络并重新打开历史

**预期结果**：

1. 显示中断/失败而非假成功
2. 已保存内容可恢复，没有自动重复发送用户消息

**执行状态**：部分完成

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：本轮对活动SSE在首个delta后物理切断TCP；F-05修复后两端同步已受理消息/部分正文和中断状态，草稿为空，不自动重发；续聊和刷新成功。尚未执行页面全部API长期离线/恢复。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/proxy-events.jsonl](../../docs/testing/evidence/web-exceptions-20261203/proxy-events.jsonl)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-before-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-before-fix.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-C06，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-08 · 上游 401 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。

**测试数据**：模拟模型拒绝测试 Key

**操作步骤**：

1. 发送消息并观察错误
2. 修复隔离 Key 后再次发送

**预期结果**：

1. 错误可识别且消息非 completed
2. 发送锁释放，新请求成功

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：PC/移动上游401提示配置问题、助手失败，同会话恢复输入完成。API逐对核对状态。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-F01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-09 · 上游 429 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。

**测试数据**：模拟限流响应

**操作步骤**：

1. 发送请求并核对调用计数
2. 恢复上游后再次提交

**预期结果**：

1. 明确显示限流失败
2. 无无限自动重试或重复回复，下一轮可用

**执行状态**：通过

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：PC与移动Web主动触发429均显示明确错误和未完成，下一轮恢复；合成上游聊天/看图总23次严格等于7次诊断+16次业务请求，没有额外请求。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/browser-observations.json](../../docs/testing/evidence/web-continuation-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json](../../docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json)
- 执行证据：[docs/testing/evidence/web-continuation-20261203/provider-call-summary.json](../../docs/testing/evidence/web-continuation-20261203/provider-call-summary.json)

**执行时间**：2026-12-03T20:13:50+08:00

**历史参考**：P0-F02，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-10 · 响应头超时 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。

**测试数据**：上游超过配置的连接/响应头等待时间不响应

**操作步骤**：

1. 提交请求并记录单调时钟
2. 超时后恢复模型再发送

**预期结果**：

1. 在配置上限和合理调度误差内结束
2. 提示超时，消息失败且锁释放

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：两端响应头超时提示明确，消息失败，下一轮成功。实际容器API单调时钟45.042秒，在45秒配置及44～49秒验收窗口内。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/timeout-timing.json](../../docs/testing/evidence/web-exceptions-20261203/timeout-timing.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-F03，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-11 · 部分文本后异常 EOF [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。

**测试数据**：上游输出 ABC 后不发终止标记而断开

**操作步骤**：

1. 观察页面直至请求结束
2. 检查持久化助手消息

**预期结果**：

1. 保留 ABC 并显示不完整
2. 不标 completed，不触发完成轮数统计

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：两端异常EOF保留ABC、显示回复未完成；持久化failed，数据库确认失败/中断未计入完成用户轮数。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

**历史参考**：P0-F04，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CHAT-12 · 服务重启时的生成恢复 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。

**测试数据**：一条 streaming 消息

**操作步骤**：

1. 在隔离环境停止并启动 Go
2. 重新打开会话后发消息

**预期结果**：

1. 旧 streaming 被恢复为 interrupted
2. 内容保留，旧锁不妨碍新一轮

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：真实重启专用二进制后旧streaming变interrupted、部分文本保留、下一轮发送可用；未完成：两端浏览器重启后恢复观察尚未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

## 管理后台与配置文件

设计依据：`backend/internal/companion/config_file.go`、`admin/src/AdminPanel.tsx`、`admin/src/CatalogDialog.tsx`、`admin/tests/drawers/README.md`

### 文件与管理页一致性

#### CFG-01 · 后台保存后重启持久化 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 配置使用独立可写目录；环境变量与模型库版本可控制。

**测试数据**：测试人格称呼 TEST-MAP-NAME

**操作步骤**：

1. 后台修改并保存称呼
2. 检查文件后重启隔离后端并重新打开

**预期结果**：

1. 原子保存的 YAML 和页面值一致
2. 重启后仍保留，其他分组值不丢失

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC后台保存并刷新持久化；真实二进制重启保留称呼及完整模型目录，配置0600；未完成：移动后台保存→实际重启→打开页面未完整执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-D01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### CFG-02 · 直接编辑配置并重载 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 配置使用独立可写目录；环境变量与模型库版本可控制。

**测试数据**：合法人格字段和记忆周期值

**操作步骤**：

1. 手改隔离 YAML
2. 后台校验重载后刷新

**预期结果**：

1. 新值通过校验才生效
2. 页面显示生效值和新版本，模型库不被隐式覆盖

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：真实编辑专用YAML并重载，生效称呼改变、数据库模型目录不变；未完成：两端重载按钮与版本号的界面核对未全部执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-03 · 非法配置保留上一份快照 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 配置使用独立可写目录；环境变量与模型库版本可控制。

**测试数据**：YAML 缩进错误、范围外周期值

**操作步骤**：

1. 分别写入错误文件并请求重载
2. 发送一条正常聊天

**预期结果**：

1. 返回明确校验原因
2. 旧有效配置继续工作，不部分应用错误内容

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：非法YAML重载422，旧有效称呼仍生效；Go非法配置/安全快照测试通过；未完成：两端逐参数错误配置提示及失败后正常聊天未完整操作

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-04 · 两端并发编辑冲突 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 配置使用独立可写目录；环境变量与模型库版本可控制。

**测试数据**：A/B 同时打开相同配置版本

**操作步骤**：

1. A 保存新称呼
2. B 使用旧版本保存另一项

**预期结果**：

1. B 收到版本冲突而非静默覆盖
2. A 的修改仍在，B 可刷新后重试

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：两个版本保存测试返回409，首个保存结果仍在；并发读者只见已校验快照；未完成：PC/移动旧草稿冲突提示与刷新重试界面未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-05 · 文件写入失败回滚 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 配置使用独立可写目录；环境变量与模型库版本可控制。

**测试数据**：配置目录临时只读/模拟写入失败

**操作步骤**：

1. 后台提交更改
2. 恢复可写后读取当前值

**预期结果**：

1. 清楚显示保存失败
2. 内存与磁盘仍为上一有效值，不显示虚假成功

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：专用配置目录改只读导致保存失败，恢复权限后内存/磁盘保持旧值；未完成：两端界面写失败的错误提示未实际操作

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-06 · 环境变量优先级及重启边界 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 配置使用独立可写目录；环境变量与模型库版本可控制。

**测试数据**：文件值 A、环境变量值 B

**操作步骤**：

1. 启动并查看对应字段
2. 尝试修改环境覆盖项和监听地址

**预期结果**：

1. 生效值为 B且页面说明覆盖来源
2. 覆盖项不被后台假改成功，需重启的项明确标识

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：环境变量优先、覆盖来源、锁定字段拒绝写、需重启字段隔离均通过Go测试；未完成：PC/移动逐字段尝试覆盖与重启提示的页面流程未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 密钥、导出和页面组织

#### CFG-07 · 密钥只写与空值保留 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。

**测试数据**：测试 Key test-secret-map，随后空白输入

**操作步骤**：

1. 保存测试 Key 后刷新
2. 不填新值再次保存并触发模拟调用

**预期结果**：

1. 响应和页面不回显明文
2. 空白保存保留旧 Key，模拟上游仍能鉴权

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：只写密钥、环境覆盖优先、空值保留及真实本地HTTP鉴权的Go测试通过；未完成：两端保存空Key再触发能力测试的界面流程未完整执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-08 · 脱敏导出与敏感权限 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。

**测试数据**：后台导出 YAML 和业务快照

**操作步骤**：

1. 下载两个导出并搜索测试密钥
2. 检查配置文件模式

**预期结果**：

1. 导出无原始密钥、访问令牌或 Cookie
2. 配置文件为 0600，导出包含生效模型绑定

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：YAML/业务导出均无合成原始Key/个人令牌，含模型绑定；文件0600；未完成：移动端导出按钮及落地内容未实际验证

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-09 · PC 和移动端分组操作 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。

**测试数据**：人格、模型、记忆、语音、工具、安全访问

**操作步骤**：

1. 两端逐组打开并取消一次编辑
2. 保存一组后查看其他分组

**预期结果**：

1. 按钮作用范围明确且取消不保存
2. PC 为独立桌面布局，移动端不嵌 PC 后台

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC角色组保存/撤销正常；390px移动角色组撤销并确认后恢复旧值，移动独立设置布局；未完成：未逐个分组分别取消/保存并核对其他分组

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CFG-10 · 导入模型库需显式操作 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。

**测试数据**：YAML 中模型 A，数据库模型 B

**操作步骤**：

1. 重载 YAML 并查看模型库
2. 显式导入后再查看

**预期结果**：

1. 仅重载不把 B 覆盖成 A
2. 导入经整批校验和版本检查后才变更数据库模型

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：仅重载文件不覆盖数据库模型；显式导入的版本与事务校验Go测试通过；未完成：两端显式导入模型库按钮流程未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 抽屉关闭、未保存保护与新增保存

#### DRAWER-01 · 无修改点击遮罩关闭 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 打开已保存服务，不修改任何字段。
2. 点击抽屉外部，检查关闭、焦点和写入记录。

**预期结果**：

1. 直接关闭并返回编辑入口。
2. 没有弹出未保存确认，也没有保存请求。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：已保存服务未修改时点击外部直接关闭，焦点回到编辑连接；无接口写入。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-01](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-02 · 三种关闭入口统一保护 [P0]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 在新增服务或其他编辑区产生未保存内容。
2. 分别通过遮罩、关闭按钮和Esc尝试关闭。

**预期结果**：

1. 三种入口均提示有未保存的修改。
2. 确认前输入保留，抽屉没有直接丢弃内容。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：遮罩、新增模型关闭按钮、服务Esc及批量模型关闭均出现相同确认框。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-02](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-03 · 继续编辑与确认框焦点 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 填写名称、假密钥或勾选模型后触发关闭确认。
2. 选择继续编辑，核对原输入；重新打开确认并检查最终布局及焦点。

**预期结果**：

1. 继续编辑保留名称、输入和选择。
2. 确认框尺寸正常且默认聚焦继续编辑。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：继续编辑后名称、假密钥与批量勾选仍在；最终确认框居中紧凑，焦点为继续编辑。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-03](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-04 · 新服务与假密钥放弃 [P0]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 新建服务，填写合成名称与TEST-MAP假密钥。
2. 触发关闭，确认放弃，再核对服务数量、待保存密钥及接口记录。

**预期结果**：

1. 未保存的新服务不进入列表。
2. 当前假密钥输入一并撤回，不产生密钥提交或保存。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：放弃后服务数不变，待保存密钥归零，没有相应保存请求。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-04](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-05 · 新服务显式保存 [P0]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 添加服务，填写合成名称和有效示例地址。
2. 点击保存，核对抽屉关闭、服务列表及成功请求。

**预期结果**：

1. 添加按钮只开启编辑，不直接加入列表。
2. 保存成功后新增卡片，且只发生一次目录保存。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：TEST-已保存服务在显式保存后出现，计数由1个服务变为2个，抽屉关闭。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-05](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-06 · 预设及其关联模型放弃 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 从合成预设打开服务编辑。
2. Esc关闭后确认放弃，再查看服务及模型列表。

**预期结果**：

1. 预设及其模型均仅暂存于编辑区。
2. 放弃后两类列表均不增加，正式配置不变。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：预设放弃后服务仍为2个，模型仍为原有一条，无新增预设模型。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-06](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-07 · 新建条目、撤销与手动模型保存 [P0]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 新建模型后关闭并放弃，核对表格无残留。
2. 重新新建，填写协议及模型ID后保存。
3. 新建服务输入名称后撤销，再关闭并放弃。

**预期结果**：

1. 模型只在保存后进入列表。
2. 撤销返回当前新表单初始值，不切换到其他已有条目。
3. 仍未保存的新增表单关闭时继续提示。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：新增模型放弃无残留，手动模型保存后出现；新服务撤销恢复默认名称且仍在当前编辑区，Esc仍提示。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-07](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-08 · 保存失败、关闭保护及修正重试 [P0]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 把已有模型名称改为TEST-保存失败，点击保存模拟422。
2. 关闭时检查提示，继续编辑并改为有效名称，再保存。

**预期结果**：

1. 失败后抽屉、名称及错误消息保留。
2. 关闭仍检查未保存内容；修正后成功更新列表。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：422后名称与错误保留，继续编辑可修正为TEST-模型已修改并成功保存。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-08](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-09 · 协议新增保存与无效JSON关闭 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 新增协议并修改名称，保存后检查列表。
2. 编辑原协议，输入无效JSON后关闭并放弃。

**预期结果**：

1. 只有保存后才新增协议列表条目。
2. 无法解析的原始输入也触发关闭保护，放弃后原协议保持。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：新协议保存后显示；原协议输入{invalid后关闭出现确认，放弃后原协议未改。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-09](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-10 · 人物生平新增放弃与保存 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 手动新建生平后关闭并放弃。
2. 再次新建，填写角色姓名并保存草稿，核对列表和启用状态。

**预期结果**：

1. 放弃不留下新卡片。
2. 保存后新增一份，原生平保留且不自动启用。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：放弃后仍为1份；保存草稿后为2份，原合成人物保留，active_id为空。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-10](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-11 · 连接参数的未提交原始输入 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 打开已有服务的自定义Header编辑。
2. 只填写参数名称，不点添加参数，关闭并确认放弃。

**预期结果**：

1. 未形成结构化参数的输入也需提示。
2. 放弃后原连接与Headers保持不变。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：填写X-Test-Header后关闭出现确认；放弃后原服务未改。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-11](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

#### DRAWER-12 · 批量模型勾选与显式保存 [P1]

**环境**：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库

**前置条件**：

1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。
2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。

**测试数据**：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。

**操作步骤**：

1. 探测合成模型并勾选，尝试关闭。
2. 选择继续编辑，核对勾选后点击保存选中模型。

**预期结果**：

1. 探测和勾选不直接写入模型列表。
2. 关闭有提示且继续编辑保留选择；只有保存调用导入。

**执行状态**：通过

**结果范围**：本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。

**实际结果**：勾选关闭有提示，继续编辑保留1项选择；保存后一次导入并出现TEST-探测模型。

**清理**：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。

**证据要求**：

- 记录页面名称、输入、提示、关闭或保存后的列表状态。
- 核对合成接口写入记录，区分UI合成验证与真实后端验收。
- 执行证据：[docs/testing/evidence/admin-drawers-20261211.json#DRAWER-12](../../docs/testing/evidence/admin-drawers-20261211.json)
- 执行证据：[docs/testing/admin-drawers-20261211.md](../../docs/testing/admin-drawers-20261211.md)

**执行时间**：2026-12-11T18:15:06+08:00

## 模型目录、能力绑定与服务测试

设计依据：`backend/internal/companion/catalog.go`、`docs/services.md`、`docs/model-evaluation.md`、`backend/internal/companion/model_operations_test.go`、`backend/internal/companion/model_tasks_test.go`、`admin/tests/model-operations.test.ts`、`shared/model-tasks.ts`、`docs/testing/protocol-adapters-20261205.md`、`backend/internal/companion/protocol_compatibility.go`、`backend/internal/companion/protocol_compatibility_test.go`、`admin/src/ProtocolCompatibilityPanel.tsx`、`admin/tests/protocol-compatibilities.test.ts`、`config/protocol-compatibilities.example.yaml`、`backend/internal/companion/model_invocations.go`、`backend/internal/companion/model_invocations_test.go`、`shared/model-invocations.ts`、`admin/src/PurposeBindings.tsx`、`admin/src/InvocationSelect.tsx`

### 模型目录与绑定

#### MODEL-01 · 一套 API 复用多个模型 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。

**测试数据**：API-A 下配置 chat-a、memory-a 两模型

**操作步骤**：

1. 保存并刷新模型目录
2. 分别发送聊天与记忆提取请求

**预期结果**：

1. 模型关联相同 API 但远端 model 分别正确
2. 后台可单独编辑模型参数而不复制密钥

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：同API挂两模型及独立用途绑定保存成功；Go验证共享API迁移及不同远端模型；未完成：两端模型目录编辑后实际聊天/记忆出站逐项核对未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-02 · 下拉列表按能力筛选 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。

**测试数据**：chat-only、vision-only、stt-only、tts-only

**操作步骤**：

1. 逐个打开用途绑定下拉
2. 直接提交能力不匹配绑定

**预期结果**：

1. 列表只包含兼容模型
2. 后端也拒绝不兼容绑定，不能只靠 UI 限制

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC下拉按能力筛选，后端不兼容绑定422；各单用途模型选项正确；未完成：移动后台全部用途下拉未逐一检查

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-D01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### MODEL-03 · 各用途独立路由 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。

**测试数据**：chat/memory/summary/vision/image/stt/tts/embedding/rerank/tools/realtime 各设置不同测试标识

**操作步骤**：

1. 逐类触发一个操作
2. 检查模拟服务的实际目标模型

**预期结果**：

1. 各请求使用对应用途模型
2. 修改一个用途不静默修改其他绑定

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：适配器测试覆盖各类独立路由；合成请求日志含chat/memory/vision/image/stt/tts/embedding等模型；未完成：未在两端逐个触发全部用途并核对realtime、tools、summary独立切换

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-04 · 被引用模型停用或删除 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。

**测试数据**：已绑定的 chat-a

**操作步骤**：

1. 尝试停用/删除
2. 换绑 chat-b 后再删除

**预期结果**：

1. 存在引用时拒绝并说明原因
2. 显式换绑后可删除，不自动挑选未知模型

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：停用/删除被绑定模型均422，拒绝原因可定位；无效批次不改变目录；未完成：两端显式换绑后再删除的界面步骤未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-05 · 目录并发与事务性 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。

**测试数据**：两个编辑器和一项无效绑定

**操作步骤**：

1. 同时保存不同版本
2. 整批提交含无效引用的数据

**预期结果**：

1. 旧版本产生冲突
2. 无效整批不部分写入 API/模型/绑定

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：旧revision保存409，无效引用422且目录revision/整批内容未部分提交；未完成：移动与PC同时保存的界面冲突流程未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-06 · 预设可选且不覆盖自选 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。

**测试数据**：已有手动绑定，未应用的服务预设

**操作步骤**：

1. 添加预设草稿后查看绑定
2. 首次应用方案并再次启动

**预期结果**：

1. 添加草稿不自动绑定或联网
2. 方案备份/应用只执行一次，重启保留手动修改

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：可选预设、一次性备份/应用、保留手动配置及流式目录兼容Go测试通过；未完成：两端添加草稿不联网/不自动绑定和重启后的界面检查未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 每种模型能力的测试入口

#### MODEL-07 · 文字模型测试 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：已保存 chat 模型，返回固定文本

**操作步骤**：

1. 点击该模型测试
2. 让模拟服务改为鉴权失败再测试

**预期结果**：

1. 成功结果含可核对文本/状态
2. 失败有原因，不因 HTTP 外壳 200 判为成功

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：文字连接测试返回可核对ok/latency_ms并显示通过，符合原用例“文本/状态”中的状态分支；无正文预览不单独判失败；未完成：两端鉴权失败参数和移动测试尚未完整执行；初版过严断言已更正并保留记录

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-08 · 看图能力测试 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：合成红蓝色块 PNG，vision 模型

**操作步骤**：

1. 提交测试图片并点击能力测试
2. 检查出站多模态消息

**预期结果**：

1. 实际包含可解码图片与指定模型
2. 结果显示看图响应，失败不伪装成文字能力通过

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MODEL-09 · 生图能力测试 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：固定提示词和返回 PNG 的 image 模型

**操作步骤**：

1. 执行生图测试
2. 验证返回图片字节与显示

**预期结果**：

1. 实际使用 image 绑定和协议
2. 图片可解码且显示，不能仅用文本成功替代

**执行状态**：通过

**结果范围**：2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。

**实际结果**：F-02已修复：PC和移动Web分别点击生图诊断，使用image-r1/Images协议；真实PNG字节返回并显示，浏览器两端naturalWidth/height=1且complete=true。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/fixes-20261203/go-summary.json](../../docs/testing/evidence/fixes-20261203/go-summary.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/browser-observations.json](../../docs/testing/evidence/fixes-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/api-checks.json](../../docs/testing/evidence/fixes-20261203/api-checks.json)

**执行时间**：2026-12-03T17:42:06+08:00

#### MODEL-10 · STT 能力测试 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：合成 2 秒 WAV、预期转写 测试录音甲

**操作步骤**：

1. 上传并执行 STT 测试
2. 改为坏音频后再测

**预期结果**：

1. 转写正文可核对且未自动发送聊天
2. 坏音频有明确错误，不遗留临时文件

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MODEL-11 · TTS 能力测试 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：测试句 你好甲、返回 WAV/MP3

**操作步骤**：

1. 执行 TTS 测试并点击播放
2. 检查音频格式和播放结束

**预期结果**：

1. 返回音频可解码播放
2. 响应不是 JSON 错误被误存成音频

**执行状态**：部分完成

**结果范围**：2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。

**实际结果**：F-02已修复：两套Web可播放返回WAV；PC readyState4/duration1/paused=false/error=null，移动Web显示停止按钮后自然结束；JSON错误音频拒绝测试通过。 未完成：MP3在两套Web的播放/结束矩阵尚未完整执行；音质未评估。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/fixes-20261203/go-summary.json](../../docs/testing/evidence/fixes-20261203/go-summary.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/browser-observations.json](../../docs/testing/evidence/fixes-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/api-checks.json](../../docs/testing/evidence/fixes-20261203/api-checks.json)

**执行时间**：2026-12-03T17:42:06+08:00

#### MODEL-12 · 向量能力测试 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：两段相似短句、一段无关文本

**操作步骤**：

1. 调用 embedding 测试
2. 核对维度、数量与有限数值

**预期结果**：

1. 每条输入都有向量且维度一致
2. 空向量、NaN 或维度错误不能判成功

**执行状态**：部分完成

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：F-01/F-02已修复：请求3维返回2维、全零向量拒绝；两套Web显示3条3维及完整向量，通用和方舟边界回归通过。 未完成：所有空向量/非有限数值/坏维度在两端界面的组合未逐个操作。；实际方舟2048维模型3输入返回维度正确，相关性排序合理；界面空/非法向量矩阵仍未补齐。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/fixes-20261203/go-summary.json](../../docs/testing/evidence/fixes-20261203/go-summary.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/browser-observations.json](../../docs/testing/evidence/fixes-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/api-checks.json](../../docs/testing/evidence/fixes-20261203/api-checks.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/live-model-samples.json](../../docs/testing/evidence/web-exceptions-20261203/live-model-samples.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/live-model-tests.log](../../docs/testing/evidence/web-exceptions-20261203/live-model-tests.log)

**执行时间**：2026-12-03T22:47:19.943741+08:00

#### MODEL-13 · 重排能力测试 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：查询及三个已知候选，模拟固定排名

**操作步骤**：

1. 执行 rerank 测试
2. 注入重复 index/越界/非有限分值

**预期结果**：

1. 合法排名结果可核对
2. 非法结果被拒绝或降级，不能破坏普通聊天

**执行状态**：部分完成

**结果范围**：2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。

**实际结果**：F-02已修复：两套Web显示候选文本和0.9/0.1实际排名分值；非法排名适配器测试通过。 未完成：固定3候选及重复/越界/非有限值在两套界面的全部错误组合尚未逐项操作。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/fixes-20261203/go-summary.json](../../docs/testing/evidence/fixes-20261203/go-summary.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/browser-observations.json](../../docs/testing/evidence/fixes-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/api-checks.json](../../docs/testing/evidence/fixes-20261203/api-checks.json)

**执行时间**：2026-12-03T17:42:06+08:00

#### MODEL-14 · 流式 ASR/TTS 测试 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：模拟 WebSocket 上游分别发识别帧与 PCM

**操作步骤**：

1. 分别测试 realtime_stt 和 realtime_tts
2. 注入握手失败和中途断流

**预期结果**：

1. 两种用途分别检查且报实际阶段
2. 只连通 URL 不算识别或播放能力通过

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：流式ASR/TTS供应商线协议、done与final语义及PCM播放缓冲的自动化通过；未完成：两端后台分别诊断、握手失败和断流阶段提示未完整执行；真实收放音未测

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-15 · 自定义兼容路径 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：每种能力的 paths 配置为 /test/custom/...

**操作步骤**：

1. 逐类触发测试并记录 URL
2. 恢复默认路径再测

**预期结果**：

1. 使用已保存的自定义路径和正确鉴权
2. 错误路径显示服务错误，不回退到其他供应商

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：自定义HTTP能力路径/鉴权Go测试通过，包含语音、图片、向量、重排；未完成：两端后台保存路径后逐类测试及WS自定义路径/错误路径恢复未完整执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MODEL-16 · 记忆和摘要使用强模型独立配置 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。

**测试数据**：chat-a、memory-strong、summary-b 三个不同标识

**操作步骤**：

1. 触发一次即时记忆和一次周期摘要
2. 清空独立 summary 后再次整理

**预期结果**：

1. 提取走 memory-strong，摘要走 summary-b
2. 未独立绑定摘要时按约定跟随 memory，而非误用 chat-a

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：memory/summary分别存在独立绑定；摘要失败回滚与记忆/摘要分离的集成测试通过；未完成：清空独立summary后跟随memory的完整周期及两端配置流程未补测

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 协议重构：配置与迁移

#### PROTO-01 · 已保存适配器迁移、重复迁移 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 将旧版服务、模型与绑定转换为操作配置
2. 重复迁移，并放入不对应的域名/模型名检查是否发生猜测

**预期结果**：

1. 原协议显式映射；再次迁移不改变配置，不根据域名或模型名猜协议
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：原协议显式映射；再次迁移不改变配置，不根据域名或模型名猜协议

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-02 · 六种类型与参数隔离 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 导入六种类型的示例并在隔离数据库往返保存
2. 构造类型、能力与专用参数的交叉错配

**预期结果**：

1. 不兼容的模型类型、能力与参数被拒绝；七个示例模型可以导入并往返保存
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：不兼容的模型类型、能力与参数被拒绝；七个示例模型可以导入并往返保存

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-03 · 未知协议、版本、调用方式 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 分别修改协议 ID、版本及调用方式
2. 执行目录和操作校验并检查拒绝结果

**预期结果**：

1. 保存校验拒绝不存在或不支持的组合
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：保存校验拒绝不存在或不支持的组合

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-04 · 连接选择、鉴权、Header/Query [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 给两个连接设置不同地址、Header、Query 与鉴权引用
2. 选择第二连接调用模拟接口，再提交换行 Header 和凭据查询参数

**预期结果**：

1. 操作使用所选连接；凭据 Header 与普通参数到达对应模拟接口；注入字段被拒绝
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：操作使用所选连接；凭据 Header 与普通参数到达对应模拟接口；注入字段被拒绝

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-05 · 多个同能力操作与用途跟随 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 配置两个不同 ID 的同能力操作，先不指定绑定
2. 显式选择后再验证工具与摘要的跟随行为

**预期结果**：

1. 未明确选择时拒绝歧义；工具跟随聊天操作、摘要跟随记忆操作
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：未明确选择时拒绝歧义；工具跟随聊天操作、摘要跟随记忆操作

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-06 · PostgreSQL / YAML 往返兼容 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 保存自定义路径、预设模型和明确操作绑定
2. 导出脱敏 YAML 并重新导入，比较保存前后的配置

**预期结果**：

1. 自定义路径、密钥引用、操作与绑定保留；导出不包含密钥值
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：自定义路径、密钥引用、操作与绑定保留；导出不包含密钥值

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-07 · 向量协议与索引隔离 [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 为相同模型配置两个 embedding 协议
2. 比较索引命名空间，并运行原有向量回归

**预期结果**：

1. 改变 embedding 协议会产生独立命名空间，避免复用旧向量
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：改变 embedding 协议会产生独立命名空间，避免复用旧向量

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

### 协议重构：生成协议

#### PROTO-08 · Chat Completions [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 向 JSON 同步接口发送文字和图片
2. 运行已有 Chat Completions SSE 与异常回归

**预期结果**：

1. JSON 完整响应通过；原有 SSE、图文与错误处理回归通过
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：JSON 完整响应通过；原有 SSE、图文与错误处理回归通过

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-09 · Responses [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 分别选择 Responses 完整响应和输出流
2. 比较 input_image、输出文本与归一化用量

**预期结果**：

1. JSON / 类型化 SSE、图文输入、文本与用量归一化通过
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：JSON / 类型化 SSE、图文输入、文本与用量归一化通过

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-10 · Claude Messages [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 分别选择 Claude JSON 和 content-block SSE
2. 核对 system、base64 图片、版本 Header 与用量

**预期结果**：

1. system/图片块、版本 Header、JSON / content-block SSE 与用量通过
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：system/图片块、版本 Header、JSON / content-block SSE 与用量通过

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-11 · Gemini generateContent [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 分别调用 generateContent 与 streamGenerateContent
2. 核对 action 路径、inlineData、文本和用量

**预期结果**：

1. 模型 action 路径、inlineData、JSON / SSE 与用量通过
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：模型 action 路径、inlineData、JSON / SSE 与用量通过

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-12 · Ollama [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 分别读取 Ollama JSON 与 NDJSON
2. 核对图片数组、done 标记和用量

**预期结果**：

1. 图片数组、JSON / NDJSON、结束标识与用量通过
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：图片数组、JSON / NDJSON、结束标识与用量通过

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-13 · 错误事件、中断、取消 [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 返回非法 JSON、失败事件和没有终止的事件流
2. 取消正在等待的请求并检查调用结果

**预期结果**：

1. 非法 JSON、缺少结束事件与失败事件不被报为成功；调用取消生效
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：非法 JSON、缺少结束事件与失败事件不被报为成功；调用取消生效

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

### 协议重构：异步任务

#### PROTO-14 · 录音转文字：异步任务提交格式 [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 分别提交 WAV、MP3、OGG 格式与指定语言
2. 捕获模拟请求并核对 audio.format、资源、UUID 和查询 Header

**预期结果**：

1. WAV / MP3 / OGG 格式、语言、资源、UUID 与提交/查询 Header 通过
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：WAV / MP3 / OGG 格式、语言、资源、UUID 与提交/查询 Header 通过

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-15 · 任务去重 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 连续提交同配置与同一段合成录音
2. 比较任务 ID 并统计上游提交次数

**预期结果**：

1. 同配置和同录音复用任务，提交仅一次
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：同配置和同录音复用任务，提交仅一次

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-16 · 任务恢复和排队状态 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 提交后重新创建不含内存状态的 Provider
2. 由保存的快照先查询排队，再读取完成结果

**预期结果**：

1. 新 Provider 实例只凭数据库快照恢复；先排队后完成，远端 ID 不变
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：新 Provider 实例只凭数据库快照恢复；先排队后完成，远端 ID 不变

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-17 · 取消与延迟结果竞态 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 停止已提交任务，再尝试推进
2. 在另一任务查询返回前取消，随后放行晚到的成功响应

**预期结果**：

1. 已取消任务不再推进；查询中的晚到成功结果也不能覆盖取消状态
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：已取消任务不再推进；查询中的晚到成功结果也不能覆盖取消状态

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-18 · 失败/取消后的新尝试 [P1]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 提交任务并停止它
2. 重新提交相同输入，检查新尝试及旧状态

**预期结果**：

1. 取消后重新提交生成新本地任务，不被旧缓存永久阻断
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：取消后重新提交生成新本地任务，不被旧缓存永久阻断

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-19 · 临时故障与重复提交风险 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 让提交接口返回 503，让第一次查询返回 429
2. 恢复查询成功并统计总提交次数

**预期结果**：

1. 提交 503 后先核对原 ID；查询 429 保留任务，恢复后完成，未重新提交
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：提交 503 后先核对原 ID；查询 429 保留任务，恢复后完成，未重新提交

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-20 · 过期及暂存音频 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 推进任务到过期时间并查看终态
2. 使暂存媒体到期，再访问随机 URL 并运行清理 worker

**预期结果**：

1. 超时任务结束；公开音频到期后 404；worker 删除过期媒体记录
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：超时任务结束；公开音频到期后 404；worker 删除过期媒体记录

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-21 · URL、上传参数与访问边界（按部署兼容） [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 提交可由服务方访问的公网或内网 HTTP(S) URL
2. 尝试 file/ftp/带用户凭据 URL，以及 URL 和文件混用；检查状态接口登录要求

**预期结果**：

1. 允许可配置内网 HTTP(S)，拒绝非 HTTP(S)、嵌入凭据 URL 与 URL+文件混用
2. 任务状态仍需登录；云端媒体可达性不由本机 URL 通过校验代表

**执行状态**：通过

**结果范围**：原用例的 URL 合同已按框架需求更新；Go 隔离集成测试与既有登录回归。

**实际结果**：支持内网 HTTP(S) 的任务链路已验证；非法 URL、混用输入与状态鉴权回归通过。

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/go-results.json](../../docs/testing/evidence/protocol-framework-20261206/go-results.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### PROTO-22 · 用量、密钥与诊断结果 [P0]

**环境**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 检查持久快照与提交/查询后的计量记录
2. 完成异步诊断并检查能力检查表

**预期结果**：

1. 快照不含密钥值；提交/查询不重复计量；异步诊断完成后保存能力检查结果
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。

**实际结果**：快照不含密钥值；提交/查询不重复计量；异步诊断完成后保存能力检查结果

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

### 协议重构：Web 管理

#### PROTO-23 · 后台协议/参数动态表单 [P1]

**环境**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；启动仅含合成数据的后台夹具。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 在模型抽屉切换到 Responses 完整响应并设温度 0.4
2. 保存，观察已保存状态及协议相关字段

**预期结果**：

1. 切到 Responses 后展示正确字段，完整响应和温度 0.4 保存成功
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**实际结果**：切到 Responses 后展示正确字段，完整响应和温度 0.4 保存成功

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-24 · 后台同能力操作与用途绑定 [P1]

**环境**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；启动仅含合成数据的后台夹具。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 添加第二个文字操作并填写独立模型 ID
2. 在功能分配中选择该操作并保存，核对显示的模型和协议

**预期结果**：

1. 新建 chat-2，绑定后详情显示其 fixture-second-model 及对应协议，保存成功
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**实际结果**：新建 chat-2，绑定后详情显示其 fixture-second-model 及对应协议，保存成功

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-25 · 服务连接普通 Header [P1]

**环境**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；启动仅含合成数据的后台夹具。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 在服务抽屉新增普通 Header X-Region=test-region
2. 保存后核对参数仍在且未改动鉴权方式

**预期结果**：

1. 添加 X-Region=test-region，保存成功，鉴权配置保持清晰独立
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**实际结果**：添加 X-Region=test-region，保存成功，鉴权配置保持清晰独立

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-26 · 后台异步任务界面 [P1]

**环境**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；启动仅含合成数据的后台夹具。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 在合成界面提交 URL 任务并查看排队/完成状态
2. 关闭并重新打开抽屉，按会话保存的任务 ID 查询

**预期结果**：

1. 提交后显示等待，再显示完成；关闭抽屉后可用保存的任务 ID 查询结果
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**实际结果**：提交后显示等待，再显示完成；关闭抽屉后可用保存的任务 ID 查询结果

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

#### PROTO-27 · URL 格式选择与页面异常 [P1]

**环境**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**前置条件**：

1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。
2. 已构建本轮代码；启动仅含合成数据的后台夹具。

**测试数据**：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。

**操作步骤**：

1. 选择 MP3 作为 URL 音频格式并提交合成任务
2. 核对格式、完成结果和 Chrome error 日志

**预期结果**：

1. MP3 选择明确显示，任务完成可见，Chrome 控制台无 error
2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。

**执行状态**：通过

**结果范围**：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。

**实际结果**：MP3 选择明确显示，任务完成可见，Chrome 控制台无 error

**清理**：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。

**证据要求**：

- 保存本例输入、输出/状态或界面观察。
- 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。
- 执行证据：[docs/testing/protocol-adapters-20261205.md](../../docs/testing/protocol-adapters-20261205.md)
- 执行证据：[docs/testing/evidence/protocol-adapters-20261205/case-evidence.json](../../docs/testing/evidence/protocol-adapters-20261205/case-evidence.json)

**执行时间**：2026-12-05T15:48:05.537773263+08:00

### 可配置协议框架与运营商兼容

#### FRAME-01 · 兼容声明与模板结构边界 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 创建自定义 ID，引用已安装驱动；再尝试未安装驱动和未实现的双向流程
2. 执行包含模板字面量、URL 特殊字符、移动交换与重叠 set 的映射

**预期结果**：

1. 有效兼容声明可解析；未知驱动与未实现流程明确拒绝
2. 模板值不递归执行，路径值编码，字段结果稳定

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：有效兼容声明可解析；未知驱动与未实现流程明确拒绝；模板值不递归执行，路径值编码，字段结果稳定

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-02 · 提供商字段限制由声明控制 [P0]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 声明 extra.retries 的必填与最大值，分别传入 4 和 2
2. 将 fields 改为 []，使用其他资源 ID、温度 7.5、输出 50000

**预期结果**：

1. 自定义范围按声明校验；清空字段可移除该提供商限制
2. 用户资源和参数不会被代码替换成内置运营商取值

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：自定义范围按声明校验；清空字段可移除该提供商限制；用户资源和参数不会被代码替换成内置运营商取值

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-03 · HTTP 请求与响应的运营商映射 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 选择自定义 Chat 兼容 ID，配置路径、Header、Query、extra 模板
2. 移动 max_tokens、删除 temperature/stream_options，将私有结果字段映射回标准响应

**预期结果**：

1. 模拟服务实际收到自定义路径及映射后的字段
2. 回复正常归一化；内置驱动声明未被修改

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：模拟服务实际收到自定义路径及映射后的字段；回复正常归一化；内置驱动声明未被修改

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-04 · 通用 JSON 多模态与鉴权 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 为不需要模型 ID 的内网 ASR 声明空 model_field；使用 Query 密钥引用
2. 为图片、TTS、embedding、rerank 使用正文密钥引用并映射规范响应
3. 对无模型 ID 的自托管服务执行真实聊天 API、向量回填和语义召回。

**预期结果**：

1. 不按运营商域名或模型名称拒绝调用
2. 五种能力的合成结果正确解析；密钥仅在出站请求注入
3. 不因业务入口的全局模型 ID 校验而阻断已声明不需要模型标识的服务。

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：不按运营商域名或模型名称拒绝调用；五种能力的合成结果正确解析；密钥仅在出站请求注入；无模型 ID 的聊天、向量回填与语义召回通过。

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-05 · SSE 映射与结束校验 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 将自定义流式字段映射为 text/done，消费 SSE 合成事件
2. 执行现有生成协议错误事件、缺少结束事件与取消回归

**预期结果**：

1. 增量文本正确输出；结束状态按驱动和兼容声明解释
2. 流中断或无终止标识不会当作完整成功

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：增量文本正确输出；结束状态按驱动和兼容声明解释；流中断或无终止标识不会当作完整成功

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-06 · multipart 字段兼容 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 将上传 file 改名 sample，将 model 改名 selected_model
2. 提交 sample.m4a 合成内容至本机 multipart 模拟接口

**预期结果**：

1. 文件名和字节保留，普通字段使用配置名称
2. 识别响应正确解析，不依靠文件扩展名产品白名单阻断

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：文件名和字节保留，普通字段使用配置名称；识别响应正确解析，不依靠文件扩展名产品白名单阻断

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-07 · WebSocket 事件与音频参数 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 配置握手路径、Query 鉴权、事件改名与完成事件映射，声明 48kHz
2. 将相同 PCM 整块和 37 字节分块输入 16kHz→44.1kHz/双声道转换
3. 配置无需模型 ID、无需音色路径、无需鉴权的 TTS 兼容方案，实际建立会话并播报合成 PCM。

**预期结果**：

1. 握手和字幕事件按配置适配，服务实际收到声明采样率
2. 分块与整块结果逐字节一致；无效 PCM 参数明确拒绝
3. 实时通话入口使用处理器能力与鉴权声明；自托管无鉴权 TTS 可以完成会话。

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：握手和字幕事件按配置适配，服务实际收到声明采样率；分块与整块结果逐字节一致；无效 PCM 参数明确拒绝；自托管无鉴权、无模型 ID 与音色路径的实际 TTS 通过。

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-08 · 服务端任务 ID 与兼容快照恢复 [P0]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 用 generic.http_task 提交任务，将远端 job ID 映射为 task_id
2. 用新 Provider 仅凭数据库快照查询；配置私有状态值映射与内网 HTTP 媒体 URL

**预期结果**：

1. 保存并使用服务端返回 ID；不假定必须由调用者生成 UUID
2. 快照恢复完成任务，未依赖重新注册实时配置或重提任务

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：保存并使用服务端返回 ID；不假定必须由调用者生成 UUID；快照恢复完成任务，未依赖重新注册实时配置或重提任务

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-09 · PostgreSQL 与 YAML 往返 [P0]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 保存兼容声明和引用它的模型，重新从 PostgreSQL 读取
2. 导出并重新加载 YAML；尝试删除仍被模型引用的兼容配置

**预期结果**：

1. 字段、路径、引用、版本可以往返保存
2. 引用未替换前拒绝删除兼容声明；不保存真实密钥值

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：字段、路径、引用、版本可以往返保存；引用未替换前拒绝删除兼容声明；不保存真实密钥值

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-10 · 能力缓存与记忆向量隔离 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 改变兼容请求映射，比较同一模型的能力指纹
2. 执行旧版模型与数据库恢复后的向量命名空间、变更版本重建回归

**预期结果**：

1. 兼容声明变化不会复用过期能力测试状态
2. 相同有效配置指纹一致，模型或协议变化隔离向量，记忆原文保留

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：兼容声明变化不会复用过期能力测试状态；相同有效配置指纹一致，模型或协议变化隔离向量，记忆原文保留

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-11 · 真实管理 API 与示例配置 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 读取并保存隔离后端 /admin/catalog，新增自定义兼容声明
2. 读取 /admin/protocols 与 /admin/service-presets；解析新的框架 YAML 示例

**预期结果**：

1. 管理 API 返回 24 个安装驱动和新增的有效兼容声明
2. 新配置示例通过真实后端校验，自定义 STT 使用 generic.http_json

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：管理 API 返回 24 个安装驱动和新增的有效兼容声明；新配置示例通过真实后端校验，自定义 STT 使用 generic.http_json

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)

**执行时间**：2026-12-06T03:30:01+08:00

#### FRAME-12 · 后台创建、选择、保存与 JSON 同步 [P1]

**环境**：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。

**前置条件**：

1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。
2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。

**测试数据**：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。

**操作步骤**：

1. 在合成页面新建并保存兼容方案，配置字段、路径、defaults、wire；测试无效 JSON
2. 模型选择新方案，填写资源与温度；切换协议检查保留，修正高级 JSON 后保存

**预期结果**：

1. 无效 JSON 禁用保存；已保存兼容方案出现在协议下拉菜单
2. 字段由声明生成，表单与高级 JSON 同步；参数及路径保存成功，控制台无 error

**执行状态**：通过

**结果范围**：本轮可配置协议框架专项；不等同于全部业务用例重新执行。

**实际结果**：无效 JSON 禁用保存；已保存兼容方案出现在协议下拉菜单；字段由声明生成，表单与高级 JSON 同步；参数及路径保存成功，控制台无 error

**清理**：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。

**证据要求**：

- 记录实际调用参数、状态或页面结果，并注明模拟边界。
- 保存本例对应测试名称或截图，不包含真实密钥。
- 执行证据：[docs/testing/protocol-framework-20261206.md](../../docs/testing/protocol-framework-20261206.md)
- 执行证据：[docs/testing/evidence/protocol-framework-20261206/case-evidence.json](../../docs/testing/evidence/protocol-framework-20261206/case-evidence.json)
- 执行证据：[docs/testing/protocol-framework-model-20261206.jpg](../../docs/testing/protocol-framework-model-20261206.jpg)

**执行时间**：2026-12-06T03:30:01+08:00

### 录音识别资源授权与部署入口

#### ASR-01 · 同一凭据核对资源授权并修复实际录音配置 [P0]

**环境**：实际 http://localhost:8000 服务和 Chrome 管理后台

**前置条件**：

1. 当前录音用途绑定 volc-asr/stt，语音密钥已保存。
2. 仅使用公开测试音频；修复前备份目录，不更改云端权限。

**测试数据**：Microsoft whatstheweatherlike.wav；volc.bigasr.auc_turbo 与 volc.seedasr.auc 对照

**操作步骤**：

1. 复现同步接口 403，新增未绑定测试模型核对异步协议及配套资源。
2. 保存已验证配置，复测实际模型，再由网页查询结果并比较其他目录内容。

**预期结果**：

1. 明确区分资源授权与未选音频，不自动重试或切换。
2. 实际异步任务完成并返回正文；密钥、其他模型及用途绑定保留。

**执行状态**：通过

**结果范围**：实际云端调用及网页观察；不包含本地录音上传或麦克风验收。

**实际结果**：同步接口 403；同一密钥的 2.0 异步接口两次返回正文，网页复核已完成。目录 revision 18，其他配置比较相等。

**清理**：移除本轮未绑定测试模型，保留诊断任务证据；不写聊天或记忆。

**证据要求**：

- 保存所选协议、资源和脱敏响应，不记录密钥值。
- 分别记录真实服务、模拟上游与缺少环境的验证范围。
- 执行证据：[docs/testing/asr-resource-repair-20261207.md](../../docs/testing/asr-resource-repair-20261207.md)
- 执行证据：[docs/testing/evidence/asr-resource-repair-20261207.json](../../docs/testing/evidence/asr-resource-repair-20261207.json)

**执行时间**：2026-12-07T12:59:24+08:00

#### ASR-02 · 可选预设使用配套协议并保留旧接口选择 [P1]

**环境**：隔离 Go 模拟上游、隔离 PG、后台构建

**前置条件**：

1. 后端已有独立操作与任务驱动，已有自定义资源/路径兼容测试。
2. 不使用真实模型密钥，不访问正式业务表。

**测试数据**：fixture-key、https://audio.example/fixture.wav、测试识别

**操作步骤**：

1. 生成新部署火山方案，检查录音用途采用显式异步操作、配套资源和 URL 输入。
2. 通过模拟上游验证鉴权、提交与查询路径及正文解析；运行既有配置兼容测试和后台构建。

**预期结果**：

1. 异步预设不会误发到同步路径，不使用内联音频冒充 URL。
2. 旧驱动仍可显式选择，已有自定义资源路径不受供应商白名单约束。

**执行状态**：通过

**结果范围**：自动化源码验证；1 个依赖 Caddy 的测试跳过，不算通过；新代码未进入运行镜像。

**实际结果**：新增预设回归及完整后端 254 项（含子项）通过，后台 26 通过，构建与 vet 通过。

**清理**：关闭模拟上游，测试自动回收隔离数据库 schema。

**证据要求**：

- 保存所选协议、资源和脱敏响应，不记录密钥值。
- 分别记录真实服务、模拟上游与缺少环境的验证范围。
- 执行证据：[docs/testing/asr-resource-repair-20261207.md](../../docs/testing/asr-resource-repair-20261207.md)
- 执行证据：[docs/testing/evidence/asr-resource-repair-20261207.json](../../docs/testing/evidence/asr-resource-repair-20261207.json)

**执行时间**：2026-12-07T12:59:24+08:00

#### ASR-03 · 局域网上传到云端异步识别的可访问性闭环 [P1]

**环境**：当前局域网服务及未来可被火山访问的媒体入口

**前置条件**：

1. 使用合成 WAV，后台已选文件识别 2.0。
2. 需配置真实可访问的 media.public_base_url；当前未提供。

**测试数据**：本地合成 WAV；后续语音样本仅用测试内容

**操作步骤**：

1. 不配置媒体入口时提交 WAV，检查是否明确提示缺少 URL 暂存配置。
2. 配置真实入口后提交 WAV，确认云端读取临时媒体、返回正文并在客户端呈现。

**预期结果**：

1. 缺少入口时不得声称识别成功或回退旧同步资源。
2. 入口配置正确后上传、云端读取和结果呈现完整闭环。

**执行状态**：受阻

**结果范围**：已检查真实预检；公网媒体入口和实际上传转写步骤受阻，不计通过。

**实际结果**：缺少暂存根地址的真实预检返回明确 422；尚无云端可达媒体入口，不能执行上传识别完整闭环。

**清理**：目前预检未创建媒体；后续清理本例媒体及任务，不改其他配置。

**证据要求**：

- 保存所选协议、资源和脱敏响应，不记录密钥值。
- 分别记录真实服务、模拟上游与缺少环境的验证范围。
- 执行证据：[docs/testing/asr-resource-repair-20261207.md](../../docs/testing/asr-resource-repair-20261207.md)
- 执行证据：[docs/testing/evidence/asr-resource-repair-20261207.json](../../docs/testing/evidence/asr-resource-repair-20261207.json)

**执行时间**：2026-12-07T12:59:24+08:00

#### ASR-04 · 本地录音二进制分片直传及异常闭环 [P0]

**环境**：隔离 PG + 合成 WebSocket 上游

**前置条件**：

1. 已安装新驱动源码，使用独立测试 schema。
2. 只使用测试音频和测试凭据，不调用正式云端。

**测试数据**：合成 WAV、可控二进制 WebSocket 上游；真实云端阶段使用公开语音样本。

**操作步骤**：

1. 通过聊天 multipart 与后台样本测试入口上传 WAV，核对初始化不包含 URL、分片序号和重组字节。
2. 覆盖最终正文、临时文本后断流、无效结果、403、压缩边界、取消；执行并发竞态检查。

**预期结果**：

1. 无媒体暂存地址也能经直传驱动返回完整文字。
2. 只收到临时文本不能判成功，错误脱敏、不自动切换协议，取消后不遗留连接。

**执行状态**：通过

**结果范围**：隔离 PG + 合成 WebSocket 上游

**实际结果**：模拟上游与真实隔离 PG 的两个入口均返回正文；完整回归和针对性竞态检查通过。

**清理**：关闭测试上游及请求，隔离 PG 自动清理各测试 schema；正式服务仅保留经明确保存的模型配置，不写聊天或记忆。

**证据要求**：

- 保留输入来源、协议、资源和实际响应范围，去掉凭据值。
- 分别记录模拟上游、隔离数据库与真实云端状态，不继承其他调用方式的成功。
- 执行证据：[docs/testing/asr-upload-20261209.md](../../docs/testing/asr-upload-20261209.md)
- 执行证据：[docs/testing/evidence/asr-upload-20261209.json](../../docs/testing/evidence/asr-upload-20261209.json)

**执行时间**：2026-12-09T17:22:10+08:00

#### ASR-05 · URL 测试成功不等于录音用途就绪 [P0]

**环境**：隔离 PG + Go/客户端自动化

**前置条件**：

1. 操作媒体输入与角色需求独立声明。
2. 使用合成成功记录，不伪造正式模型检查历史。

**测试数据**：合成 WAV、可控二进制 WebSocket 上游；真实云端阶段使用公开语音样本。

**操作步骤**：

1. 创建 URL-only 操作，未配置暂存地址，但写入该指纹的 URL 样本成功记录。
2. 检查录音用途仍未就绪；补齐暂存地址再检查，并验证预设、媒体容器和既有绑定保留。

**预期结果**：

1. 能力状态明确说明输入不匹配，不能把 URL 样本成功当成可上传。
2. 容器声明优先于旧适配器录音默认值；新预设使用直传，升级保留已有手动选择。

**执行状态**：通过

**结果范围**：隔离 PG + Go/客户端自动化

**实际结果**：隔离状态接口测试通过；客户端容器协商测试通过，原协议和既有绑定保留。

**清理**：关闭测试上游及请求，隔离 PG 自动清理各测试 schema；正式服务仅保留经明确保存的模型配置，不写聊天或记忆。

**证据要求**：

- 保留输入来源、协议、资源和实际响应范围，去掉凭据值。
- 分别记录模拟上游、隔离数据库与真实云端状态，不继承其他调用方式的成功。
- 执行证据：[docs/testing/asr-upload-20261209.md](../../docs/testing/asr-upload-20261209.md)
- 执行证据：[docs/testing/evidence/asr-upload-20261209.json](../../docs/testing/evidence/asr-upload-20261209.json)

**执行时间**：2026-12-09T17:22:10+08:00

#### ASR-06 · 真实容器部署后音频直传验收 [P0]

**环境**：真实 Docker 服务 + 当前语音 Key + 公开语音样本

**前置条件**：

1. 用户终端可执行 Docker 更新，新驱动进入运行镜像。
2. 当前语音 Key 对所选流式识别资源有访问权限，需通过实际请求确认。

**测试数据**：合成 WAV、可控二进制 WebSocket 上游；真实云端阶段使用公开语音样本。

**操作步骤**：

1. 更新应用容器，检查协议目录包含 volc.asr.upload，再为实际录音用途保存配套资源和当前密钥引用。
2. 分别从后台音频测试和聊天上传接口提交公开录音，检查最终正文并复核其他模型配置未变。

**预期结果**：

1. 两个真实入口均无需音频 URL、无需公网媒体暂存而返回正确文字。
2. 测试失败则保留真实状态，不拿模拟上游或原 URL 接口成功代替；不输出密钥。

**执行状态**：通过

**结果范围**：实际 localhost:8000 已更新容器；通过管理音频测试与聊天 multipart HTTP 接口调用真实火山 ASR，不包含浏览器选择器、麦克风或原生设备验收。

**实际结果**：目录已包含 25 驱动，保存音频直传操作为 revision 19；现有密钥在后台上传和聊天 multipart 上传均返回 HTTP 200 与 What's the weather like?。没有音频 URL 或媒体暂存，其他配置比较相等。

**清理**：关闭测试上游及请求，隔离 PG 自动清理各测试 schema；正式服务仅保留经明确保存的模型配置，不写聊天或记忆。

**证据要求**：

- 保留输入来源、协议、资源和实际响应范围，去掉凭据值。
- 分别记录模拟上游、隔离数据库与真实云端状态，不继承其他调用方式的成功。
- 执行证据：[docs/testing/asr-upload-20261209.md](../../docs/testing/asr-upload-20261209.md)
- 执行证据：[docs/testing/evidence/asr-upload-20261209.json](../../docs/testing/evidence/asr-upload-20261209.json)

**执行时间**：2026-12-09T20:22:48+08:00

### 原生协议与动态鉴权扩展（模拟与数据库）

#### NATIVE-01 · OAuth 客户端凭据、续期及并发缓存 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：Basic/body、16并发、过期、轮换、令牌重定向

**操作步骤**：

1. 并发发起16次请求，检查 grant、scope、客户端凭据位置和令牌获取次数
2. 使缓存过期并轮换 Client ID，检查重新获取和身份变化
3. 令牌端返回307，检查未转发、未继续模型调用及错误脱敏

**预期结果**：

1. 相同凭据只取一次有效令牌；过期和轮换重新获取
2. 两种客户端鉴权均可用；令牌失败不继续模型请求、不泄露凭据

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestOAuthClientCredentialsCacheRotationAndRefresh / TestOAuthFailureDoesNotLeakRedirectOrCallModel / TestOAuthTokenCacheIsSharedWithConcurrentImageRequests

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-02 · 映射完成后的 AWS SigV4 请求鉴权 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：模拟 Access/Secret/Session、us-east-1/bedrock、映射后正文

**操作步骤**：

1. 配置 SigV4 的主、副凭据引用并将请求正文和路径映射为自定义格式
2. 捕获上游收到的 Authorization、Session Token 和实际正文，检查签名范围
3. 另以 HMAC 对 WebSocket 握手签名，模拟服务使用实际 GET 和自定义路径独立校验

**预期结果**：

1. 请求使用配置区域和服务的 AWS4-HMAC-SHA256 鉴权，包含临时凭据
2. 实际正文为映射后内容，Authorization 不包含明文 Secret；算法执行使用官方 SDK
3. WebSocket 签名方法/路径与实际握手一致；没有用空方法或其他方法签名

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestDynamicSignaturesUseMappedBodyAndKeepCredentialsReferenced / TestDynamicSignatureForWebSocketHandshake

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-03 · HMAC 固定向量、日期与输出模板 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：RFC4231第一例、Query输出、Base64封装、非文本模板

**操作步骤**：

1. 按 RFC4231 已知密钥和正文计算 HMAC-SHA256 Hex，与固定摘要比较
2. 配置 Query、日期及输出模板/整体 Base64，解码后核对字段
3. 让待签名模板返回非文本类型

**预期结果**：

1. 固定向量匹配，待签名请求正文保持不变
2. 输出位置、日期和封装符合配置；非文本模板明确失败

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestDynamicSignaturesUseMappedBodyAndKeepCredentialsReferenced

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-04 · Bedrock 原生消息及二进制事件流 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：文字/图片/system、完整响应/流式、CRC损坏、超大包、缺失结束

**操作步骤**：

1. 分别执行原生完整和流式请求，捕获消息/图片/system字段并检查输出及用量
2. 构造缺少结束事件、CRC错误、超大长度与截断帧

**预期结果**：

1. 两种调用得到一致文字；输入7/输出3/总计10 Token 保留
2. 无效帧或未完整结束不会报告成功

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestBedrockConverseUsesNativeMessagesAndEventStream / TestBedrockRejectsIncompleteCorruptAndOversizedEvents

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-05 · DashScope ASR 录音上传及实时任务 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：WAV上传/PCM实时、临时/最终分句、错误与其他任务ID

**操作步骤**：

1. 捕获 run-task，确认 task-started 后重组二进制音频，检查与输入字节一致
2. 模拟临时和最终分句，录音结束检查 finish-task 后才返回 task-finished
3. 返回 task-failed 或其他任务 ID

**预期结果**：

1. 文件实际格式和字节保留，实时分句标识稳定，临时结果不当作定稿
2. 未确认启动、服务失败或其他任务响应被拒绝，错误脱敏

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestDashscopeNativeTaskASRLiveAndFileLifecycle / TestDashscopeTaskRejectsForeignTaskAndFailedStart

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-06 · DashScope TTS 增量文字、音频帧和插话取消 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：MP3/WAV/PCM/实时PCM、半采样、空音频、提前结束、取消

**操作步骤**：

1. 分句发送 continue-task、提交 finish-task，将二进制音频切在半个采样处返回
2. 核对 MP3/PCM字节、WAV头采样率和长度及实时PCM对齐
3. 分别模拟断流、无音频、半采样尾部、提前完成、错误任务和取消

**预期结果**：

1. 文字按原序提交；编码与MIME匹配；实时PCM完整对齐
2. 异常不会伪成功或挂起等待；取消关闭上游连接

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestDashscopeTTSNativeIncrementalTextAndBinaryAudio / TestDashscopeTTSRejectsIncompleteAndPrematureCompletion / TestDashscopeTTSCancellationClosesConnection

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-07 · Realtime 转写会话、音频提交与增量字幕 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：本地提交/服务端VAD、16→24kHz、delta/completed、无效事件

**操作步骤**：

1. 模拟 session.created/update/updated，检查模型、PCM格式和本地/服务端VAD选择
2. 上传语音与静音，核对重采样和显式commit；按序返回增量与定稿字幕
3. 分别注入初始化错误、转写失败、空item ID和未知事件

**预期结果**：

1. 会话就绪才发送音频，24kHz单声道PCM以及断句配置一致
2. 增量正确累加，最终结果独立定稿；无效状态明确失败并隐藏上游私密错误

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestOpenAIRealtimeTranscriptionNativeSessionAudioAndSubtitles / TestOpenAIRealtimeTranscriptionRejectsInvalidSessionsAndFailedItems

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-08 · 原生配置片段、可选预设和多凭据保存 [P1]

**环境**：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。

**前置条件**：

1. 配置独立测试数据库，测试创建并清理自己的schema
2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改

**测试数据**：5个端点、7个原生操作、既有聊天绑定、主副凭据引用

**操作步骤**：

1. 把 YAML 片段并入既有配置，初始化独立数据库目录并重新读取
2. 验证新增预设和迁移幂等、原有用途不自动改变
3. 执行后台引用收集和鉴权切换测试，检查 OAuth 不继承旧API Key头
4. 配置临时会话凭据引用但先不填值，核对就绪状态；补齐后再检查快照与脱敏导出

**预期结果**：

1. 数据库保留原生操作和端点鉴权引用，保留原有聊天绑定
2. 预设是可选草稿；副凭据参与状态检查；切换方式不遗留旧输出位置
3. 缺少任一要求的主/副凭据时不误报已配置；补齐后就绪，导出不泄露凭据值

**执行状态**：通过

**结果范围**：仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。

**实际结果**：指定检查通过：TestNativeProtocolExamplePersistsOperationsAndAuthReferences / TestServicePresetsAreOptionalValidatedAndAuthenticated / TestLegacyOperationMigrationIsDeterministicAndIdempotent / admin/tests/model-auth.test.ts / TestDynamicCredentialReadinessAndWriteOnlyConfiguration

**清理**：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。

**证据要求**：

- 保存测试名称、最终运行结果和实现源码标识
- 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

#### NATIVE-09 · 新增原生驱动的真实供应商业务验收 [P1]

**环境**：更新后的隔离运行实例；实际授权的新供应商账号；真实语音/图片样本

**前置条件**：

1. 准备 DashScope、OpenAI、Bedrock 实际可用的账号凭据、授权模型及音色
2. 部署本次代码到隔离实例；明确测试预算和业务绑定

**测试数据**：同一录音定稿、双向字幕、增量播报与插话、图片问答固定样本

**操作步骤**：

1. 逐一验证真实账号连接、样本返回和用量，再通过聊天/通话业务入口测试
2. 执行停止、取消和错误授权；核对服务方日志与本地状态

**预期结果**：

1. 真实音频和图片可通过已声明协议处理，记录实际正确性与延迟
2. 取消和失败不误报成功，不外推到未执行的平台或协议

**执行状态**：受阻

**结果范围**：本次未准备三类新供应商真实账号验证环境；未更新运行容器。

**实际结果**：源码、模拟与隔离数据库通过，未调用新供应商真实接口；既有火山上传的真实结果不转移到本例。

**清理**：清理本例隔离数据和临时配置，保留脱敏报告；不删除正式数据。

**证据要求**：

- 保存部署标识、账号授权范围、实际输入/输出和日志ID；不保存密钥
- 记录每个驱动和业务入口的独立结果及测试预算
- 执行证据：[docs/testing/protocol-expansion-20261209.md](../../docs/testing/protocol-expansion-20261209.md)
- 执行证据：[docs/testing/evidence/protocol-expansion-20261209.json](../../docs/testing/evidence/protocol-expansion-20261209.json)

**执行时间**：2026-12-09T23:34:19+08:00

### 原生 gRPC 与 Protobuf 框架

#### GRPC-01 · 原生 Protobuf 调用形态与九种模型能力 [P1]

**环境**：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。

**前置条件**：

1. 仅使用合成凭据、音频/图片和独立测试数据库
2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风

**测试数据**：单次/服务端流/客户端半关闭，文字、图片、音频、向量与相关性样本

**操作步骤**：

1. 启动原生 gRPC HTTP/2 服务，分别执行 Unary、ServerStream、单消息 ClientStream + CloseSend
2. 执行文字/看图/生图/录音/合成/向量/重排以及实时 ASR/TTS 处理器

**预期结果**：

1. 实际消息通过描述符编码，方法类型与调用方式一致
2. 音频/图片字节、文字、向量数量/维度/顺序和重排结果保留

**执行状态**：通过

**结果范围**：仅本例的本机原生协议、独立数据库、CLI和自动化范围。

**实际结果**：TestGRPCUnaryServerStreamAndClientHalfClose / TestGRPCTypedAudioUploadSpeechAndRerank / TestGRPCImageVisionAndEmbeddingUseTypedProtobuf / TestGRPCDuplexRecognitionAndSynthesis；最终完整回归和带数据库race通过。

**清理**：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。

**证据要求**：

- 保存源码哈希、测试名称、原生协议实际响应和状态
- 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)
- 执行证据：[docs/testing/evidence/grpc-protocol-20261210.json](../../docs/testing/evidence/grpc-protocol-20261210.json)

**执行时间**：2026-12-10T00:12:13+08:00

#### GRPC-02 · 描述符、方法形态与字段类型检查 [P1]

**环境**：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。

**前置条件**：

1. 仅使用合成凭据、音频/图片和独立测试数据库
2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风

**测试数据**：坏描述符、缺导入、Unary设为server_stream、text=123、body_api_key

**操作步骤**：

1. 分别加载损坏描述符和缺依赖描述符，尝试保存与方法流类型不符的操作
2. 将数值映射到 Protobuf string 字段；将 JSON 正文鉴权用于 Metadata

**预期结果**：

1. 无效描述符和缺失依赖被拒绝，保存时拒绝错误调用形态
2. 消息类型错误和不支持的鉴权组合明确失败，不伪造成功

**执行状态**：通过

**结果范围**：仅本例的本机原生协议、独立数据库、CLI和自动化范围。

**实际结果**：TestGRPCConfigurationRejectsDescriptorModeAndTypedFieldErrors；最终完整回归和带数据库race通过。

**清理**：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。

**证据要求**：

- 保存源码哈希、测试名称、原生协议实际响应和状态
- 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)
- 执行证据：[docs/testing/evidence/grpc-protocol-20261210.json](../../docs/testing/evidence/grpc-protocol-20261210.json)

**执行时间**：2026-12-10T00:12:13+08:00

#### GRPC-03 · Metadata、OAuth缓存及原生错误状态 [P1]

**环境**：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。

**前置条件**：

1. 仅使用合成凭据、音频/图片和独立测试数据库
2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风

**测试数据**：自定义 Metadata、OAuth client_credentials、权限/额度错误尾部

**操作步骤**：

1. 验证 API Key 转为 Metadata，并连续两次调用 OAuth RPC
2. 让上游先返回 partial，再返回 ResourceExhausted；另返回 PermissionDenied

**预期结果**：

1. 两次 OAuth RPC 只获取一次有效 Bearer，Metadata 不使用 Client Secret 代替令牌
2. 原生失败状态覆盖部分响应，错误不泄漏上游私密文本

**执行状态**：通过

**结果范围**：仅本例的本机原生协议、独立数据库、CLI和自动化范围。

**实际结果**：TestGRPCOAuthMetadataUsesCachedBearer / TestGRPCStatusTrailersNotJSONMarkersDetermineSuccess；最终完整回归和带数据库race通过。

**清理**：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。

**证据要求**：

- 保存源码哈希、测试名称、原生协议实际响应和状态
- 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)
- 执行证据：[docs/testing/evidence/grpc-protocol-20261210.json](../../docs/testing/evidence/grpc-protocol-20261210.json)

**执行时间**：2026-12-10T00:12:13+08:00

#### GRPC-04 · oneof 分事件映射、批量分句与自动 ID [P1]

**环境**：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。

**前置条件**：

1. 仅使用合成凭据、音频/图片和独立测试数据库
2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风

**测试数据**：oneof payload、批量 results、is_final布尔到partial/final映射

**操作步骤**：

1. 配置初始化/音频各自 JSONTransform，在原生 oneof 消息中发送
2. 让单条响应携带 partial、final、下一句final三个分项，启用分句ID生成

**预期结果**：

1. 初始化与音频分别选择正确 oneof 分支，不同时填多个互斥字段
2. 三个分项按序返回，当前partial/final同ID，下一句新ID，文字无丢失

**执行状态**：通过

**结果范围**：仅本例的本机原生协议、独立数据库、CLI和自动化范围。

**实际结果**：TestGRPCOneofSetupAudioAndBatchedTranscriptionResults；最终完整回归和带数据库race通过。

**清理**：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。

**证据要求**：

- 保存源码哈希、测试名称、原生协议实际响应和状态
- 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)
- 执行证据：[docs/testing/evidence/grpc-protocol-20261210.json](../../docs/testing/evidence/grpc-protocol-20261210.json)

**执行时间**：2026-12-10T00:12:13+08:00

#### GRPC-05 · 双向音频对齐、异常完成与取消释放 [P1]

**环境**：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。

**前置条件**：

1. 仅使用合成凭据、音频/图片和独立测试数据库
2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风

**测试数据**：PCM分包、采样率转换、producer未关闭、上游失败、插话式取消

**操作步骤**：

1. 增量输入两句文字，返回切在半采样位置的音频；分别取消 ASR 与 TTS
2. 分别模拟提前结束、无音频、残留半采样及音频后失败状态
3. 让上游接收TCP但不完成HTTP/2握手，使用短调用方截止时间启动ASR

**预期结果**：

1. 24kHz PCM对齐且内容完整；取消后服务端RPC结束，不遗留等待
2. 异常不伪成功或等待到超时，错误脱敏
3. 连接尚未就绪时同样遵守截止时间，并关闭底层连接，无等待协程遗留

**执行状态**：通过

**结果范围**：仅本例的本机原生协议、独立数据库、CLI和自动化范围。

**实际结果**：TestGRPCDuplexRecognitionAndSynthesis / TestGRPCDuplexCancellationReleasesUpstream / TestGRPCTTSRejectsPrematureEmptyTruncatedAndFailedAudio；最终完整回归和带数据库race通过。 / TestGRPCStartupCancellationClosesUnreadyTransport

**清理**：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。

**证据要求**：

- 保存源码哈希、测试名称、原生协议实际响应和状态
- 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)
- 执行证据：[docs/testing/evidence/grpc-protocol-20261210.json](../../docs/testing/evidence/grpc-protocol-20261210.json)

**执行时间**：2026-12-10T00:12:13+08:00

#### GRPC-06 · 描述符配置持久化及转换工具 [P1]

**环境**：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。

**前置条件**：

1. 仅使用合成凭据、音频/图片和独立测试数据库
2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风

**测试数据**：示范FileDescriptorSet、操作路径覆盖、CLI有效/无效输入

**操作步骤**：

1. 将 YAML 片段并入已有设置，写入独立PG并读取，检查每操作路径和用途
2. 将二进制描述符经CLI转JSON并按Protobuf对象比较；另输入损坏数据

**预期结果**：

1. 三个兼容配置、四个操作和描述符保留，既有聊天绑定不变
2. 有效转换对象一致，损坏输入返回非零；不依赖运行服务安装protoc

**执行状态**：通过

**结果范围**：仅本例的本机原生协议、独立数据库、CLI和自动化范围。

**实际结果**：TestGRPCExamplePersistsDescriptorMappingsAndMethods / 描述符 CLI roundtrip 与非法输入实测；最终完整回归和带数据库race通过。

**清理**：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。

**证据要求**：

- 保存源码哈希、测试名称、原生协议实际响应和状态
- 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)
- 执行证据：[docs/testing/evidence/grpc-protocol-20261210.json](../../docs/testing/evidence/grpc-protocol-20261210.json)

**执行时间**：2026-12-10T00:12:13+08:00

#### GRPC-07 · 真实云供应商gRPC私有契约与业务验收 [P1]

**环境**：实际授权的gRPC服务及专用proto；更新后的隔离实例。

**前置条件**：

1. 取得目标供应商proto、认证方案、实际授权模型与样本
2. 部署本轮代码并明确测试预算和用途绑定

**测试数据**：真实供应商录音、实时字幕、文字/音频/向量固定样本

**操作步骤**：

1. 按专用proto和鉴权配置兼容声明，执行真实样本
2. 通过业务入口验证，并记录取消、结束、延迟和服务方日志

**预期结果**：

1. 真实调用与本机合成契约分别给出结果，不继承模拟通过
2. 私有字段、认证、音质与业务结果逐项有证据

**执行状态**：待执行

**结果范围**：本轮仅完成原生协议和隔离数据库自动化；真实云服务专项尚未执行。

**实际结果**：没有调用真实云供应商；没有将本机HTTP/2服务通过扩大为云端私有proto和实际业务通过。

**清理**：仅清理隔离样本和临时绑定，不删除正式数据。

**证据要求**：

- 保存真实调用ID、模型版本、输入输出和部署标识，去除凭据
- 说明需要的mTLS/JWT等是否已实现，不把握手当作业务通过
- 执行证据：[docs/testing/grpc-protocol-20261210.md](../../docs/testing/grpc-protocol-20261210.md)

**执行时间**：2026-12-10T00:12:13+08:00

### 实时会话、原生工具与任务回调闭环

#### CLOSE-01 · 七种原生工具协议的完整响应与参数流 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 对 Chat Completions、Responses、Messages、generateContent、Interactions、Converse、Ollama 分别运行完整响应与原生流
2. 回送实际工具调用 ID 和结果，核对下一轮请求及签名上下文

**预期结果**：

1. 十四种协议/调用方式组合均得到完整参数对象
2. 回送 ID、结果、Claude/Gemini 签名上下文不丢失

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestNativeGenerationSevenProtocolRoundtrips

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-02 · 原生参数完整性与异常终止 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 注入截断 JSON、未声明函数、重复 ID、名称冲突、迟到增量和缺少实际调用 ID
2. 注入 max_tokens/length 截断结束

**预期结果**：

1. 拒绝不完整、冲突、截断及非法工具调用
2. 未取得协议必要的调用 ID 时不生成业务调用

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestNativeCollectorRejectsIncompleteUndeclaredAndConflictingCalls / TestNativeTruncatedStopReasonsRejected

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-03 · 原生工具的业务授权与实际结果回送 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 执行 clock.now 读取并核对持久化工具记录
2. 请求未获授权写操作、信息不足追问及结果回送网络失败

**预期结果**：

1. 读取执行一次并回送真实成功记录
2. 拒绝未授权写入，追问不执行；回送失败不重复执行

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestNativePlannerUsesExecutionGuardsAndReturnsActualResults

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-04 · Gemini Live 原生会话与取消恢复事件 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 建立 WebSocket，核对 setupComplete 前不得发送音频
2. 发送 PCM，处理转写、输出音频、原生工具、取消、恢复句柄和 goAway
3. 注入未就绪、未声明工具和不支持的音频事件

**预期结果**：

1. 音频与字幕轮次明确，取消后拒绝对应结果
2. 恢复句柄显式返回，不重放音频或工具；非法事件失败

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestGeminiLiveSetupAudioToolsCancellationAndResume / TestGeminiLiveRejectsUnreadyAndMalformedEvents

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-05 · Interactions 图片、录音和语音输出独立配置 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 分别运行 image、stt、tts 原生请求
2. 核对 response_format 及返回文本、PNG和音频字节

**预期结果**：

1. 三个能力请求格式独立，使用原生 Step 输出
2. 校验图片、文字和音频的类型与数据

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestInteractionsMediaTypesAreIndependent

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-06 · WebRTC 真实 SDP、数据通道与加密音轨 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 使用两个本机 Pion 对端建立 SDP/ICE/DTLS-SRTP
2. 发送16k PCM并核对远端PCMU RTP，再回传音轨
3. 通过数据通道传送文字增量与轮次结束

**预期结果**：

1. 鉴权仅发生在后端 SDP 请求
2. 真实加密音轨可达，音频转换正确；文字与轮次事件可读

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestWebRTCRealSDPDataChannelAndSRTPAudio

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-07 · WebRTC 编码与原生工具边界 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 核对 μ-law 正负采样往返误差
2. 注入未声明的原生函数及参数结束事件

**预期结果**：

1. G.711误差在测试界限内
2. 拒绝未声明调用，不进入业务执行

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestWebRTCCodecAndInvalidToolEvents

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-08 · 七种能力的持久化任务与输入保留 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 对七种非连续能力分别提交、重复请求与恢复查询
2. 更换执行器后使用持久化快照取得结果
3. 通过图片理解业务接口提交带图片消息

**预期结果**：

1. 不重复提交同一任务；向量/音频/图片/重排结果按能力校验
2. 任务完成后清除输入，图片消息经过持久化与上游仍保留图片

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestModelJobsSevenCapabilitiesPollAndRecover / TestModelJobVisionInputPreservesImages

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-09 · 回调验签、早到关联、去重与终态 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 在提交响应之前发送有效签名回调
2. 发送错误签名、重复正文、同事件不同正文及终态后的通知
3. 验证时间窗口及签名模板

**预期结果**：

1. 先暂存再关联远端 ID；无管理员令牌仍必须验签
2. 相同事件幂等；冲突拒绝；终态不改写；密钥不写入快照

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestModelCallbackEarlyDeliveryReplayAndTerminalFence / TestModelCallbackTimestampAndSchemaValidation

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-10 · 回调取消、超时及提交不确定性 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 回调模式反复推进任务，核对无供应商轮询
2. 取消或超时后发送迟到成功回调
3. 注入提交错误，再次推进同一任务

**预期结果**：

1. 回调模式只等待通知，取消和超时不可复活
2. 提交未确认时不盲目重提，不重复创建收费任务

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestModelCallbackCancellationTimeoutAndNoPolling / TestModelJobSubmissionUncertaintyNeverResubmits

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-11 · 配置文件、可选预设与数据库往返 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 合并 live-tools-callbacks.example.yaml，执行校验、入库和恢复
2. 核对19个可选服务预设与默认用途绑定
3. 核对原生工具开关与回调密钥引用

**预期结果**：

1. 配置、操作版本和验签引用不丢失
2. 添加预设不自动激活业务用途

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：TestLiveToolsCallbackExampleRoundtrip / TestServicePresetsAreOptionalValidatedAndAuthenticated

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-12 · Web构建与客户端行为回归 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 运行管理端29项及客户端63项既有行为测试和密钥分类保存回归
2. 构建管理端、PC Web和uni-app x移动Web
3. 编译静态Go产物并执行vet

**预期结果**：

1. 类型检查、既有客户端测试和三套Web构建成功
2. CGO=0生产编译和vet成功；不据此宣称浏览器手工操作验收

**执行状态**：通过

**结果范围**：本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。

**实际结果**：npm test：管理端29通过、客户端63通过；三套Web build；CGO=0生产编译及vet通过。

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-13 · 真实供应商账号与音频质量验收 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 准备实际厂商授权和所需外网服务。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 按账号配置Google/OpenAI等实际模型及授权
2. 运行工具往返、ASR/TTS、Interactions多模态与真实回调
3. 记录音质、转写准确率、延迟与用量

**预期结果**：

1. 真实厂商各项请求及实际业务链路成功
2. 质量与用量有实测证据，不能复用模拟通过结论

**执行状态**：待执行

**结果范围**：真实厂商与外网验收，本轮未执行。

**实际结果**：未执行：需要对应账号、授权模型和可达回调入口

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

#### CLOSE-14 · 跨网络ICE与TURN部署验收 [P1]

**环境**：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。

**前置条件**：

1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。
2. 准备实际厂商授权和所需外网服务。

**测试数据**：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。

**操作步骤**：

1. 准备真实运营商服务与可用TURN
2. 跨不同网络建立WebRTC并测试UDP阻断时中继
3. 记录取消、重连、持续音频与资源趋势

**预期结果**：

1. 实际外网连接与中继可达
2. 持续会话符合部署要求，不以本机对端代替公网验收

**执行状态**：待执行

**结果范围**：真实厂商与外网验收，本轮未执行。

**实际结果**：未执行：需要真实服务、外网环境及TURN配置

**清理**：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。

**证据要求**：

- 测试名称、原始日志、源码哈希和结果统计。
- 单独记录本机、真实厂商和外网验证，日志不包含密钥。
- 执行证据：[docs/testing/protocol-closure-20261210.md](../../docs/testing/protocol-closure-20261210.md)
- 执行证据：[docs/testing/evidence/protocol-closure-20261210.json](../../docs/testing/evidence/protocol-closure-20261210.json)

**执行时间**：2026-12-10T01:15:24+08:00

### 模型调用方式多选与用途兼容选择

#### BIND-01 · 模型声明多个调用方式与默认值 [P0]

**环境**：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）

**前置条件**：

1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。
2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。

**测试数据**：单方式旧模型、完整/流式均受协议支持的文字模型；其他方式不受协议支持。

**操作步骤**：

1. 打开未绑定合成模型，检查完整响应选中及其他方式的可用状态。
2. 勾选流式响应，保存模型，刷新页面后在用途下检查两个方式均可选。
3. 自动化取消默认项及最后一项，验证新默认值和空集合校验。

**预期结果**：

1. 仅管理员已勾选的协议兼容方式成为可选项，协议不支持项灰显并解释原因。
2. 多选保存后不意外改变原默认方式；空集合不可保存。

**执行状态**：通过

**结果范围**：本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。

**实际结果**：浏览器增加流式响应并保存刷新，两项可选、默认完整响应保持；双向流灰显，弹窗显示协议未实现提示。取消、空集合和声明集合由管理端及Go专项覆盖。

**清理**：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。

**证据要求**：

- 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。
- 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。
- 执行证据：[docs/testing/evidence/invocation-bindings-20261210.json#BIND-01](../../docs/testing/evidence/invocation-bindings-20261210.json)
- 执行证据：[docs/testing/invocation-bindings-20261210.md](../../docs/testing/invocation-bindings-20261210.md)

**执行时间**：2026-12-10T14:46:37+08:00

#### BIND-02 · 用途不兼容选项置灰、悬浮与键盘提示 [P0]

**环境**：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）

**前置条件**：

1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。
2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。

**测试数据**：仅支持双向流的实时转写模型；五种调用方式。

**操作步骤**：

1. 选择通话实时转文字，展开调用方式，检查五项及可选状态。
2. Home聚焦完整响应，检查浮框；按回车确认选择未变，再Escape退出。
3. 重新展开，将鼠标从已选双向流移到完整响应，检查浮框及焦点仍在双向流。

**预期结果**：

1. 只有双向流可选，另外四项可见但置灰。
2. 鼠标进入与键盘聚焦均解释实时用途需要连续输入；回车不能选中禁用项。
3. Escape关闭菜单并将焦点还给触发按钮。

**执行状态**：通过

**结果范围**：本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。

**实际结果**：已观察五种方式、四项禁用；Home显示用途不支持完整响应及连续输入原因，Return无变化，Escape返回触发按钮；指针进入禁用项出现同文案，焦点仍在双向流。

**清理**：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。

**证据要求**：

- 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。
- 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。
- 执行证据：[docs/testing/evidence/invocation-bindings-20261210.json#BIND-02](../../docs/testing/evidence/invocation-bindings-20261210.json)
- 执行证据：[docs/testing/invocation-bindings-20261210.md](../../docs/testing/invocation-bindings-20261210.md)

**执行时间**：2026-12-10T14:46:37+08:00

#### BIND-03 · 用途独立调用方式的执行与持久化 [P0]

**环境**：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）

**前置条件**：

1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。
2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。

**测试数据**：同文字模型聊天server_stream、记忆request_response；另一个未绑定的可多选模型。

**操作步骤**：

1. 本地HTTP上游分别捕获聊天、记忆、工具、摘要的stream字段。
2. 浏览器把聊天改为另一个多方式模型的完整响应，保存并刷新。
3. 读取隔离目录确认聊天模型和方式持久化，记忆绑定及模型默认值未被覆盖。

**预期结果**：

1. 请求方式对应true/false/true/false，绑定不修改模型默认值。
2. 浏览器回显、API目录与数据库运行设置一致，其他用途不被串改。

**执行状态**：通过

**结果范围**：本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。

**实际结果**：Go本地HTTP记录四条请求，正确区分流式和完整响应；浏览器保存刷新保持spare-text+完整响应，去敏目录状态验证原记忆仍为default，模型默认值独立。

**清理**：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。

**证据要求**：

- 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。
- 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。
- 执行证据：[docs/testing/evidence/invocation-bindings-20261210.json#BIND-03](../../docs/testing/evidence/invocation-bindings-20261210.json)
- 执行证据：[docs/testing/invocation-bindings-20261210.md](../../docs/testing/invocation-bindings-20261210.md)

**执行时间**：2026-12-10T14:46:37+08:00

#### BIND-04 · 声明和用途的后端一致性校验 [P0]

**环境**：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）

**前置条件**：

1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。
2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。

**测试数据**：空集合、重复、协议不支持、默认值未勾选、绑定未勾选、未知调用方式。

**操作步骤**：

1. 逐项构造六种非法声明/绑定并执行Settings校验。
2. 通过目录PUT和模型诊断POST指定未声明的双向流。
3. 对照合法多方式绑定及数据库保存后的运行设置。

**预期结果**：

1. 六种非法组合均拒绝，不能通过API绕过灰显限制。
2. 非法目录或诊断请求422；合法绑定保存且运行使用选定方式。

**执行状态**：通过

**结果范围**：本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。

**实际结果**：Go六个负向子测试通过；目录和诊断非法方式422，合法目录保存后的实际运行方式为request_response。

**清理**：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。

**证据要求**：

- 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。
- 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。
- 执行证据：[docs/testing/evidence/invocation-bindings-20261210.json#BIND-04](../../docs/testing/evidence/invocation-bindings-20261210.json)
- 执行证据：[docs/testing/invocation-bindings-20261210.md](../../docs/testing/invocation-bindings-20261210.md)

**执行时间**：2026-12-10T14:46:37+08:00

#### BIND-05 · 旧配置、继承及同方式多配置歧义 [P0]

**环境**：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）

**前置条件**：

1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。
2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。

**测试数据**：无invocations旧配置；工具/摘要空绑定；多个同能力同方式的命名配置。

**操作步骤**：

1. 加载无invocations的原配置，验证仍只提供默认调用方式。
2. 检验工具跟随当前聊天、摘要跟随当前记忆的具体配置和方式。
3. 配置多个同方式候选，检查下拉标识区分及服务端歧义拒绝。

**预期结果**：

1. 旧行为保持，不自动启用协议支持的其他方式。
2. 继承不读取已过期的旧模型ID；各用途实际HTTP请求正确。
3. 同方式候选有不同ID，无法唯一解析时要求明确选择。

**执行状态**：通过

**结果范围**：本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。

**实际结果**：Go与管理端专项覆盖旧配置、继承及歧义；修复摘要读取旧MemoryProfileID的回退错误，四个用途实际请求回归通过。

**清理**：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。

**证据要求**：

- 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。
- 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。
- 执行证据：[docs/testing/evidence/invocation-bindings-20261210.json#BIND-05](../../docs/testing/evidence/invocation-bindings-20261210.json)
- 执行证据：[docs/testing/invocation-bindings-20261210.md](../../docs/testing/invocation-bindings-20261210.md)

**执行时间**：2026-12-10T14:46:37+08:00

#### BIND-06 · 调用方式分别诊断与构建回归 [P1]

**环境**：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）

**前置条件**：

1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。
2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。

**测试数据**：保存完整/流式两方式文字模型；独立PG与受控测试Provider。

**操作步骤**：

1. 浏览器保存后检查完整响应和流式响应分别生成测试入口。
2. API诊断明确指定request_response，确认Provider收到该方式且响应回传实际方式。
3. 执行Go回归及race、管理端和客户端测试、三份Web构建与后端生产编译。

**预期结果**：

1. 已勾选方式分别可测；诊断执行指定方式，未声明方式422。
2. 测试与构建结果按各自范围登记，跳过不计通过。

**执行状态**：通过

**结果范围**：本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。

**实际结果**：浏览器出现两种测试按钮；API诊断Provider与返回方式一致，非法方式422。Go233顶层通过/1跳过，race5顶层通过；管理端34、客户端63通过，三份Web及静态后端构建通过。

**清理**：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。

**证据要求**：

- 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。
- 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。
- 执行证据：[docs/testing/evidence/invocation-bindings-20261210.json#BIND-06](../../docs/testing/evidence/invocation-bindings-20261210.json)
- 执行证据：[docs/testing/invocation-bindings-20261210.md](../../docs/testing/invocation-bindings-20261210.md)

**执行时间**：2026-12-10T14:46:37+08:00

### 用途样例验证与独立状态

#### PURPOSE-01 · 概览直接验证与模型诊断独立 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 先执行模型接口测试并读取概览状态。
2. 在概览选中聊天和记忆，点击验证，检查范围、时间与样例步骤。

**预期结果**：

1. 模型测试成功不验证用途；用途验证不写model_checks。
2. 概览无需跳转即可验证，只有对应用途变为通过。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：API验证两类记录独立；浏览器聊天和记忆在原页显示用途通过、范围与时间，其他用途未继承。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### PURPOSE-02 · 用途变更、恢复旧值与无变更保存 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 验证聊天和记忆后保存相同目录，再把聊天流式改为完整响应。
2. 将聊天改回原绑定，再验用途；检查未变更的记忆用途。

**预期结果**：

1. 相同配置保存保留结果；实际变更要求重验。
2. A→B→A不复活旧成功，其他独立用途结果保留。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：集成测试涵盖无变更、方式变更、恢复及独立用途；浏览器保存方式后返回概览看到待验证。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### PURPOSE-03 · 进行中变更、并发与旧指纹保护 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 挂起一次用途验证，再提交相同用途的第二次验证。
2. 验证期间保存新绑定，再结束旧任务；携带旧指纹重试。

**预期结果**：

1. 同用途并发请求409，不重复执行。
2. 旧任务标记stale且不写成功记录，旧指纹409，新配置仍待验证。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：阻塞式模拟提供商完成并发与配置竞争检查，无旧结果落盘；race通过。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### PURPOSE-04 · 全部用途样例及两种电话链路 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 执行12种用途和聚合电话用途；检查实际绑定方式与样例。
2. 切换电话vad_http/streaming分别执行，并核对个人业务表无新增。

**预期结果**：

1. 记忆/摘要使用真实提示与解析，工具仅执行只读时钟，向量/重排检查相关顺序。
2. 两种服务端ASR→聊天→TTS均得到结果；不写真实聊天、记忆、提醒、执行记录和媒体。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：全部13个用途API通过，电话两模式均检验；个人数据表保持零。样例由模拟模型返回，不代表真实识别/语义质量。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### PURPOSE-05 · 识别用途要求样例且不以握手通过 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 概览选中录音识别但不选择样例；直接请求无样例及无效WAV。
2. 模拟实时识别只有握手、不返回定稿，再模拟非空定稿与实际PCM。

**预期结果**：

1. 未选样例按钮禁用，后端缺失/无效样例422。
2. 只有非空定稿和有效合成PCM才通过，握手不足以通过。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：浏览器无录音时验证禁用；API拒绝无样例和伪造WAV，流式测试分别拒绝握手-only、接受定稿与PCM。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### PURPOSE-06 · 失败、有效期、策略预算与权限 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 返回错误业务答案，检查失败状态；把记录推进到25小时前。
2. 匿名验证及未知用途；变更输出预算和继承用途修订号，比较指纹。

**预期结果**：

1. 错误样例失败、超24小时待验证；未授权401、未知用途422。
2. 有效输出预算及继承依赖进入用途指纹，不能复用旧成功。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：失败、有效期和HTTP权限均有集成证据；最终补充输出预算和摘要/工具继承指纹单测并纳入完整回归。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

## 短期上下文与摘要

设计依据：`docs/memory.md`、`backend/internal/companion/memory.go`

### 近期原文与预算

#### STM-01 · 最近原文窗口 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。

**测试数据**：设置最近原文上限 6 条，准备 10 条完成消息

**操作步骤**：

1. 发新问题并捕获模型输入
2. 检查保留顺序

**预期结果**：

1. 近期原文数量与顺序符合预算
2. 旧内容可由摘要承接，不混入其他会话原文

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：10条历史仅取最近6条且顺序正确，独立会话不混入原文。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### STM-02 · 上下文超限明确报错 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。

**测试数据**：最新输入自身已超模型预算

**操作步骤**：

1. 提交超长当前消息
2. 随后提交短消息

**预期结果**：

1. 明确报容量不足，不静默截断用户当前请求
2. 不会产生无限重试或使下一轮永久不可用

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：超预算当前输入返回422及容量提示，助手状态failed；同会话随后短请求完成，上游只收到一次有效请求。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### STM-03 · 失败和中断回复进入上下文的规则 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。

**测试数据**：completed/failed/interrupted/streaming 回复各一份

**操作步骤**：

1. 构造不同状态历史
2. 捕获下一轮模型输入

**预期结果**：

1. 失败/生成中回复不被当完整答案
2. 保留的中断片段带中断提示

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：完成回复保留，failed/streaming排除，interrupted保留并明确中断。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### STM-04 · 多图上下文预算 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。

**测试数据**：最近多轮累计超过 4 张图

**操作步骤**：

1. 继续发问并记录模型输入
2. 统计保留图片和总预算

**预期结果**：

1. 最多保留约定数量的近期图片
2. 图片预算被计算，必要时裁剪旧上下文而非最新输入

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：累计5图时，5000-token预算仅保留最新图片和最新文字；常规上限4图另有回归。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

### 摘要与工作状态

#### STM-05 · 滚动摘要保留否定与限制 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。

**测试数据**：先说不吃辣，再说只有周末可参加

**操作步骤**：

1. 完成周期并读取 memory-state
2. 下一周期继续补充信息

**预期结果**：

1. 摘要保留否定、条件和决定
2. 覆盖位置单调前进且摘要长度不超配置

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：真实强记忆/摘要模型连续两个3轮周期，均保留“不吃辣”和“只有周末”；through/checkpoint单调增加，摘要不超过1800字。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M04，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### STM-06 · 会话工作状态不变成永久偏好 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。

**测试数据**：A 本次只用英文，B 普通中文聊天

**操作步骤**：

1. 在 A 完成摘要并切 B
2. 检查长期记忆与 B 上下文

**预期结果**：

1. A 的本轮限制留在 A 工作状态
2. B 不继承为永久偏好，除非另有长期意图

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：A的本轮英文限制保留在A短期摘要；长期提取排除；B上下文不继承；全是skip的3轮也能更新会话状态，真正遗忘来源继续排除。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)

**执行时间**：2026-12-04T03:06:46+08:00

#### STM-07 · 摘要失败整批回滚 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。

**测试数据**：提取模型成功，摘要模型返回非法输出

**操作步骤**：

1. 完成周期触发任务
2. 检查记忆、摘要、游标后修复重试

**预期结果**：

1. 失败时不部分提交记忆或游标
2. 重试成功仅提交一次

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：摘要非法时记忆、摘要、游标不部分提交；修复重试后一次原子提交。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### STM-08 · 修正/遗忘后派生摘要失效 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。

**测试数据**：摘要中已有待修正测试偏好

**操作步骤**：

1. 修正或遗忘该记忆
2. 重开会话并等待旧任务返回

**预期结果**：

1. 旧摘要被清理或重建为新状态
2. 迟到任务不能恢复旧偏好或旧覆盖状态

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：修正/遗忘清理派生摘要和旧向量；epoch/revision拒绝在途旧结果复活。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

## 长期记忆构建、更新与遗忘

设计依据：`docs/memory.md`、`backend/internal/companion/memory_intent.go`、`backend/internal/companion/memory_store.go`

### 语义即时触发

#### MEM-01 · 无固定关键词的长期偏好 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：以后终端命令都给我 fish 的版本

**操作步骤**：

1. 首轮发送这句话且不满周期
2. 等实际任务提交后去记忆页查看

**预期结果**：

1. 无需出现请记住也触发显式任务
2. 有用户来源的有效偏好保存成功

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端“以后终端命令都给fish版本”在不足周期时触发真实语义任务，提交具体偏好与来源；无需固定关键词。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### MEM-02 · 依赖上下文的指代保存 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：先描述不加糖偏好，再说这个以后都照着来

**操作步骤**：

1. 连续发送两句
2. 检查提取内容和来源消息

**预期结果**：

1. 结合最近上下文理解这个
2. 保存具体偏好而不是空泛指代或助手臆测

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端“不加糖→这个偏好以后都照着来”保存具体偏好；真实链路SQL核对具体事实与指代确认两条用户来源。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-03 · 引用、举例不触发假记忆 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：比如有人会说以后都喝冰水，这只是例子

**操作步骤**：

1. 发送并等待语义阶段完成
2. 完成后续周期再检索

**预期结果**：

1. 不把引用人物或例子当本人偏好
2. 长期记忆没有该事实

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端引用冰水例子后完成3轮周期，列表没有冰水偏好；真实模型当前代码链亦未生成引用事实。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-04 · 否定长期意图且仅本轮使用 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：暗号 TEST-MAP-TEMP 仅本次有效，不要当个人记忆

**操作步骤**：

1. 发送后在当前会话询问
2. 完成两个周期并在新会话检索

**预期结果**：

1. 本轮可使用合成暗号
2. 当前消息和对应回复不被未来周期提取为长期记忆

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端本会话能回答TEST-MAP-TEMP；累计6轮、两个3轮周期后长期记忆无暗号；新会话均回答不知道。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M05，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### MEM-05 · 语义修正与历史版本 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：以前住南京，现在搬到杭州了

**操作步骤**：

1. 先保存旧状态再发送修正
2. 检查 active 和 superseded 后新会话询问

**预期结果**：

1. 当前状态为杭州，南京仅为历史
2. 不并列当作两个当前地址

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端南京→杭州，列表保留南京superseded、杭州active；新会话真实模型回答杭州，否定历史的提问不再召回旧地址。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M03，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### MEM-06 · 语义遗忘非固定短语 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：那条旧资料不用再留了

**操作步骤**：

1. 在可明确指代的上下文发送
2. 核对当前/历史及新会话召回

**预期结果**：

1. 升级为真实遗忘任务
2. 相关内容退出召回，聊天口头承诺不能代替落库

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端“那条住址资料不用再留了”触发实际遗忘；当前和历史住址清空；新会话回答不知道，真实链路另核对数据库无住址版本。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M06，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### MEM-07 · 普通分类不显示虚假保存 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：今天天气怎么样，分类为 none

**操作步骤**：

1. 发送普通提问并观察状态
2. 读取任务结果与记忆列表

**预期结果**：

1. 普通 intent 判断不显示正在保存
2. 没有提取则不显示已记住

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端普通天气提问未显示正在保存/记忆已更新；数据库intent结果none且completed，没有对应事实写入。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-08 · 停止回复不取消已受理记忆 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。

**测试数据**：以后统一用公制单位，聊天端持续慢流

**操作步骤**：

1. 提交后立即停止聊天
2. 等待显式任务并核对记忆

**预期结果**：

1. 已受理的记忆任务独立完成
2. 聊天停止状态与记忆提交状态分别显示

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端收到慢流片段0即停止，显示回复已停止与记忆已更新；公制偏好入库。另以真实HTTP首个delta断开验证任务独立完成。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

### 周期、来源与事务

#### MEM-09 · 3/4/5 轮阈值边界 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：分别配置 N=3、4、5，N-1/N 个完整轮次

**操作步骤**：

1. 每个 N 在 N-1 轮检查任务数
2. 完成第 N 轮后检查批次和游标

**预期结果**：

1. N-1 不提前周期整理
2. 第 N 轮调度且成功后游标只推进对应范围

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：N=3/4/5逐一验证N-1无周期任务、第N轮调度，摘要与checkpoint原子推进。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-10 · 失败和中断不计完整轮数 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：2 轮完成、1 轮失败、1 轮中断，周期 3

**操作步骤**：

1. 提交上述序列并观察任务
2. 再完成一轮

**预期结果**：

1. 失败/中断不凑数触发周期
2. 补足第 3 轮完成后才整理正确批次

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：2完成+1失败+1中断不触发3轮周期，补足第三完成轮次后才调度。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-11 · 显式更新不清零周期计数 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：周期 4，前 3 轮中含一次显式更新

**操作步骤**：

1. 完成显式任务后读计数
2. 完成第 4 轮

**预期结果**：

1. 显式成功不丢前 3 轮进度
2. 周期覆盖之前未整理范围且不重复插入同源记忆

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：显式更新独立提交，不清零已完成轮数；第4完整轮次仍按原范围整理。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-12 · 意图未完成时周期等待 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：第 4 轮 intent 被阻塞，随后输出 forget

**操作步骤**：

1. 达到周期后检查任务
2. 释放语义和即时提取屏障

**预期结果**：

1. 周期不抢先把待判断消息当事实
2. 遗忘先处理，旧内容不在周期中复活

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：已有周期任务也等待范围内意图决策，不越过pending分类提交。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-13 · 来源与置信度整批校验 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：阈值 0.75；伪造来源、0.74/0.75/0.76、NaN

**操作步骤**：

1. 分别返回边界提取结果
2. 核对记忆、证据和任务错误

**预期结果**：

1. 伪造来源与非有限分值被拒绝，不部分写入。
2. 其他校验均合法时，0.74 不自动生效，0.75 和 0.76 达到阈值；每组单独核对证据与任务状态。

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：伪造来源/非有限值整批拒绝；0.74拒绝，0.75/0.76接受；助手文本不能成为独立用户证据。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-14 · 同一来源重试不自我强化 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：同一消息重复领取/重试 3 次

**操作步骤**：

1. 让任务提交前失败后重试
2. 比较数量与 last_confirmed_at/稳定性

**预期结果**：

1. 同源结果幂等，不重复创建
2. 置信度/稳定性不因重复处理虚增

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：提交前失败两次第三次成功，再将同一来源已提交任务重投3次；记忆/证据不重复，confidence、稳定周期、last_confirmed_at不自我强化。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-15 · 失败重试有上限 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：提取模型连续返回非法 JSON

**操作步骤**：

1. 触发整理并等待自动尝试
2. 修复模型后手动重试

**预期结果**：

1. 最多按配置尝试 3 次后可见失败
2. 修复后可重试成功且不重复写入

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：坏提取有限重试后failed，不无限循环；修复后经owner重试API恢复并保存。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-16 · 关闭自动更新边界 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。

**测试数据**：已有 active 记忆和未领取 pending 任务

**操作步骤**：

1. 关闭全局自动更新后继续聊天
2. 检查新任务与旧记忆召回

**预期结果**：

1. 不创建新整理任务，未执行写入按策略跳过
2. 已有有效记忆仍可召回，执行中请求边界如实呈现

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：关闭后pending任务跳过且不调用模型；已经运行的任务按既有契约允许完成；不再创建新任务，已有记忆仍可召回；两端配置说明已明确边界。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

### 并发防复活和版本时间

#### MEM-17 · 遗忘与在途旧任务并发 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。

**测试数据**：旧提取已拿到结果但尚未提交

**操作步骤**：

1. 屏障暂停旧提交后遗忘
2. 释放旧提交并重试旧任务

**预期结果**：

1. epoch/版本检查拒绝旧写入
2. 正文、历史、证据、向量和摘要不复活

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：屏障暂停在途提取/摘要/向量，遗忘后释放，旧结果不能重建记忆或游标。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M07，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### MEM-18 · 旧批次不能覆盖更晚修正 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。

**测试数据**：旧偏好茶、新偏好咖啡

**操作步骤**：

1. 阻塞旧批次后提交新修正
2. 再释放旧批次

**预期结果**：

1. 当前仍为更晚的咖啡
2. 旧批次不回退版本和有效期

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：较旧批次不能覆盖更晚用户修正，证据去重与版本检查保持最新状态。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-19 · 过去、当前和未来区分 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。

**测试数据**：2020 年住南京、现在住杭州、下月计划搬苏州；真实模型时间元数据样本细化为下个月15日，只有月份不要求编造具体日期。

**操作步骤**：

1. 依次保存三段时间信息
2. 分别问现在、过去和计划

**预期结果**：

1. 当前不被过去资料覆盖
2. 未来计划不提前变成已发生事实，时间字段可核对

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：真实提取当前杭州、2020南京/2021离开、下月15日计划苏州；独立新会话分别回答杭州/南京/苏州；旧地址有效期、计划预计日期保留，计划不提前覆盖现状。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-20 · 手工遗忘清理关联历史 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。

**测试数据**：同语义键 3 个版本及各自向量/来源

**操作步骤**：

1. 从记忆页遗忘当前项
2. 查询所有版本和相关记录

**预期结果**：

1. 同语义键当前与历史均移除
2. 来源禁止再提取，向量/召回记录按规则清理

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：同语义键3版本各有向量与召回记录；HTTP遗忘后正文、历史、向量、证据、召回记录清空，所有来源memory_allowed=0。两端UI另实际操作遗忘。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-21 · 删除会话的级联与保留范围 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。

**测试数据**：A 来源记忆、独立手工记忆 B

**操作步骤**：

1. 删除测试会话 A
2. 核对原文、任务、来源记忆和 B

**预期结果**：

1. A 的原文及关联派生记录被清理
2. 独立手工 B 保留，不误删其他会话

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：删除会话清理消息、来源记忆、向量和任务；其他会话及手工记忆保留。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### MEM-22 · 遗忘记忆与原始聊天的边界 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。

**测试数据**：原始对话中仍有被遗忘资料

**操作步骤**：

1. 仅遗忘记忆后查看原会话
2. 再删除对应测试会话

**预期结果**：

1. 不承诺原始聊天已删除
2. 原文删除需对应删除会话，删除后不能再作为上下文

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端同一fish源对话先遗忘：原话仍在；再删除源对话：历史入口消失、空白聊天。移动Web新增删除入口并实际确认删除；SQL/HTTP补验关联记录清空。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

## RAG、匹配度与时间衰减

设计依据：`docs/memory.md`、`backend/internal/companion/memory_retrieval.go`

### 检索与解释

#### RAG-01 · 跨会话真实召回 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。

**测试数据**：A 保存 fish 偏好，B 未提供答案

**操作步骤**：

1. 新建 B 询问终端命令格式
2. 检查召回 ID 和上下文

**预期结果**：

1. 正确召回已保存偏好
2. 有真实来源和召回记录，非仅凭模型猜测

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：两端A保存fish，B问题不含答案，真实聊天回答fish；捕获实际注入的记忆ID/内容，数据库有召回记录；当前地址更正链另复核。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl](../../docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-observations.json](../../docs/testing/evidence/memory-closure-20261204/browser-observations.json)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json](../../docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M02，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### RAG-02 · 关键词与向量混合 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。

**测试数据**：中文同义表达、英文词、完全无关文本

**操作步骤**：

1. 分别关闭/开启 embedding 查询
2. 核对候选来源与去重

**预期结果**：

1. 关键词仍可用且向量补足同义候选
2. RRF 合并不重复，低相关内容不过门槛

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：embedding关/开分别对照中文关键词、英文同义及完全无关问题；受控向量验证语义补充、RRF合并去重和阈值过滤。真实模型召回另见RAG-01。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-03 · embedding/rerank 故障降级 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。

**测试数据**：服务超时、429、坏维度/坏分值

**操作步骤**：

1. 依次注入两种服务故障并提问
2. 核对回复及剩余候选

**预期结果**：

1. 在独立超时内回退已有候选
2. 普通聊天不被拖死，不混用非法向量

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：embedding、rerank各执行429/超时/非法输出共6组；独立4秒超时，保留合法关键词候选，普通回复完成且前台耗时<5.2秒。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-04 · 向量模型切换隔离 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。

**测试数据**：旧模型二维、新模型三维，嵌入版本变化

**操作步骤**：

1. 切换用途并触发回填
2. 在回填前后查询

**预期结果**：

1. 旧命名空间不参与新模型检索
2. 回填完成后新向量数量/版本正确

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：旧模型/版本向量不参与新命名空间检索；回填新版本后恢复召回，维度和revision匹配。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-05 · 修正期间旧向量回写 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。

**测试数据**：旧向量任务在途，正文随后升级

**操作步骤**：

1. 屏障暂停旧任务
2. 修正正文后释放并查询

**预期结果**：

1. 旧结果因版本不匹配丢弃
2. 召回只使用当前正文对应向量

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：正文修正清除旧向量，旧任务因revision/epoch不符不回写；当前正文向量重新生成后检索。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-06 · 召回解释可核对 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。

**测试数据**：固定 relevance/confidence/importance/time 值

**操作步骤**：

1. 执行固定查询并查看召回详情
2. 重算最终分值

**预期结果**：

1. 显示匹配度、置信度快照、时间系数和方法
2. 最终分值与实现公式在浮点容差内一致

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：重算匹配度、置信度快照、衰减和最终分值，在浮点容差内一致，记录持久化。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

**历史参考**：P0-M08，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

### 遗忘曲线是优先级而非真伪

#### RAG-07 · 0/90/365 天衰减 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。

**测试数据**：相同事实和相同查询，t=0、90、365 天

**操作步骤**：

1. 在三个时间点计算/召回
2. 比较排序项和事实字段

**预期结果**：

1. D 单调下降且 t=0 为 1
2. confidence、事实正文和 active 状态不因时间变化

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：0/90/365天衰减单调，t=0为1；正文、confidence与active不因时间衰减改变。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-08 · 召回不刷新确认时间 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。

**测试数据**：last_confirmed_at 固定，重复查询 10 次

**操作步骤**：

1. 记录召回前确认时间
2. 完成重复查询后再读取

**预期结果**：

1. 检索不充当新用户证据
2. last_confirmed_at 和稳定性不因系统反复召回被强化

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：重复召回10次不刷新用户确认时间、不提高confidence和稳定周期。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-09 · 核心记忆与历史查询 [P1]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。

**测试数据**：核心记忆超过 3 条、久远历史事件

**操作步骤**：

1. 普通询问和明确历史询问各执行一次
2. 检查补充条数及预算

**预期结果**：

1. 核心补充受最多 3 条及上下文限制
2. 明确历史问题可找到旧事件，不因日常衰减被当作不可信

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：5条核心最多补充3条且受总上下文预算限制；明确查询2020旧事件可召回，历史衰减为1，confidence保持。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

#### RAG-10 · 有效期和替代版本过滤 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。

**测试数据**：未来生效、已失效、superseded、active 各一条

**操作步骤**：

1. 问当前事实再问明确过去日期
2. 核对实际候选集合

**预期结果**：

1. 当前查询排除未生效/失效/被替代事实
2. 历史查询按设计可取旧版本但标清时间语境

**执行状态**：通过

**结果范围**：记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。

**实际结果**：当前查询排除未来生效/失效/superseded；历史查询可取旧版本并保留时间语境；否定使用历史的句子不误开历史模式。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl](../../docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl)
- 执行证据：[docs/testing/evidence/memory-closure-20261204/case-evidence.json](../../docs/testing/evidence/memory-closure-20261204/case-evidence.json)

**执行时间**：2026-12-04T03:06:46+08:00

## 图片双向收发与消息语音

设计依据：`backend/internal/companion/multimodal.go`、`backend/internal/companion/image_output.go`、`frontend/src/Multimodal.tsx`

### 图片输入与持久化

#### MEDIA-01 · 图文与纯图片都可发送 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。

**测试数据**：PNG 一张，文字为空/附描述两组

**操作步骤**：

1. 分别发送两组内容
2. 刷新重开历史

**预期结果**：

1. 两种输入均有效并到达 vision 模型
2. 原图与消息关联恢复，不只保留占位框

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MEDIA-02 · 选择预览与移除 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。

**测试数据**：两张可区分的合成图片

**操作步骤**：

1. 选两张后移除一张
2. 发送并核对请求和历史

**预期结果**：

1. 预览与实际提交一致
2. 被移除图片未发送、未入库

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MEDIA-03 · 张数和文件大小边界 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。

**测试数据**：1/4/5 张；单张 2MiB-1/2MiB/2MiB+1

**操作步骤**：

1. 依次提交边界组合
2. 核对拒绝响应和调用数

**预期结果**：

1. 4 张以内且每张不超 2MiB 通过格式校验
2. 超限明确拒绝且不调用模型

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MEDIA-04 · 类型、尺寸和伪装校验 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。

**测试数据**：8192/8193 边长、2400万像素边界；伪 JPEG/远程 URL

**操作步骤**：

1. 提交各图片夹具
2. 检查实际解码与拒绝原因

**预期结果**：

1. 按单边/像素上限校验真实字节
2. 非 PNG/JPEG、伪装文件和远程 URL 不被当合法图片

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：8192/8193单边、2400万像素边界、类型伪装/远程URL拒绝均通过后端测试；未完成：两端入口逐夹具的错误显示未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MEDIA-05 · 缺少 vision 绑定 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。

**测试数据**：仅配置 chat，关闭 vision

**操作步骤**：

1. 尝试发送图片
2. 补齐 vision 后再发

**预期结果**：

1. 缺少能力时清晰提示且不悄悄丢图
2. 配置后能发送，不把文字成功当作看图成功

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：能力绑定和vision图片路由的基础Go测试通过；未完成：两端移除vision→发送被拒→恢复后成功的完整组合未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MEDIA-06 · 删除对话清理原图 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。

**测试数据**：含用户图和助手图的测试会话

**操作步骤**：

1. 导出并核对图片存在
2. 删除测试会话后再查消息

**预期结果**：

1. 导出包含该会话已保存图片
2. 删除后消息图片随会话清理，不影响其他会话

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：消息图片后端持久化、业务导出和会话删除级联测试通过；未完成：两端下载导出和删除附图对话的完整界面流程未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 图片输出与录音转写/朗读

#### MEDIA-07 · 助手流式返回图片 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。

**测试数据**：SSE 先文字后 image 事件

**操作步骤**：

1. 发起固定多模态回复
2. 刷新历史并比较图片字节

**预期结果**：

1. 聊天能接收和展示助手图片
2. 图片落在助手消息，历史可恢复

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：补齐移动Web固定PNG接收，DOM解码complete=true、1×1；刷新恢复，API图片属于助手消息。PC界面与持久化、后端图片字节链由上一批承接。仅评估传输/展示/恢复，不评估画质。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json](../../docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json](../../docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/database-status-checks.json](../../docs/testing/evidence/web-exceptions-20261203/database-status-checks.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

#### MEDIA-08 · 独立生图与附图编辑 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。

**测试数据**：固定提示词、已知输入图、返回不同测试图

**操作步骤**：

1. 分别触发生图和编辑
2. 核对 image 用途、协议与附件

**预期结果**：

1. 两种操作路由到独立生图绑定
2. 编辑请求确实带原图，错误不会显示为成功图

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MEDIA-09 · 上传录音转写可编辑 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。

**测试数据**：合成 WAV 识别为 测试甲

**操作步骤**：

1. 上传录音并等待转写
2. 改为 测试乙 再点击发送

**预期结果**：

1. 转写只进入输入框不自动提交
2. 最终入库文字为测试乙，记忆按已发送文字处理

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MEDIA-10 · TTS 保留单条朗读 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。

**测试数据**：已完成助手文字回复

**操作步骤**：

1. 点击朗读再停止
2. 再次朗读同一条

**预期结果**：

1. 音频可播且停止释放播放状态
2. 不创建额外聊天轮次或长期保存原始音频

**执行状态**：部分完成

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：移动Web真实容器TTS已就绪后，点击播放进入停止播报/正在播放状态；静音合成WAV。 未完成：两端停止/再次播放完整组合、真实音质评估仍未完成。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/browser-observations.json](../../docs/testing/evidence/web-continuation-20261203/browser-observations.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### MEDIA-11 · 音频失败与取消清理 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。

**测试数据**：坏音频、上游 500、取消中的转写

**操作步骤**：

1. 逐项提交并取消
2. 核对临时目录与 UI 状态

**预期结果**：

1. 错误清晰、输入草稿保留
2. 临时文件清理且下一次操作可用

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：多媒体错误与取消的适配器测试通过，后端临时转写接口无业务音频持久化；未完成：两端逐错误输入、取消草稿保留及临时目录前后对照未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### MEDIA-12 · HTTP 仍可上传已有音频 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。

**测试数据**：PC/移动Web使用局域网HTTP（非本机回环），STT已配置

**操作步骤**：

1. 确认录音按钮禁用
2. 上传本地测试 WAV 并转写

**预期结果**：

1. 禁止收音不阻止已有文件上传
2. 转写仍按能力执行且不自动发送

**执行状态**：用户豁免（验收接受）

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json](../../docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json)

**执行时间**：2026-12-03T20:13:50+08:00

### 模型决定回复形式与完整媒体输出

#### REPLY-01 · 由模型选择可用形式与无效计划回退 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 传入带上下文的对话，分别返回图片、语音、文字组合计划。
2. 返回未知形式、重复形式、空图片描述、坏JSON和取消；关闭所有媒体用途。

**预期结果**：

1. 使用语义规划提示并传递可用形式与近期上下文，不按固定词匹配。
2. 合法计划保留；无效/取消回退文字，无媒体可用时不额外调用规划。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：模拟模型验证规划契约与回退；不据此声称真实模型的意图分类质量通过。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### REPLY-02 · 普通聊天按独立用途返回图片和语音 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 关闭对话工具，以普通chat模式提交图片加语音意图，模型返回组合计划。
2. 检查生成调用、SSE、历史和鉴权下载，校验完整末尾文字进入TTS。
3. 另分别返回仅图片和仅语音计划，检查聊天调用次数、SSE主文字和持久化转写。

**预期结果**：

1. 无需显式图片模式或工具开关，使用独立image/tts绑定。
2. 图片、音频先保存后通知，刷新仍保留，未授权不能下载音频。
3. 仅图片无额外聊天补文；仅语音不发送主文字delta，保留转写元数据供上下文和按需查看。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：集成测试验证完整末句（含流过滤器尾部）进入TTS、image/audio事件及历史；未授权401。；新增image-only/audio-only集成分支验证无额外聊天、无主文字delta和转写持久化。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### REPLY-03 · 原生完整媒体回复允许没有文字 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 通用JSON聊天返回有效images和audio，无text。
2. 重新加载历史并下载音频，尝试在完成后覆盖音频。

**预期结果**：

1. 媒体有效即完成，客户端不显示没有完整内容的占位。
2. 按真实MIME返回原始字节，private/no-store，消息结束后禁止迟到写入。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：媒体-only回复完成并保存；MP3 MIME与字节一致，完成后覆盖被拒绝。此MP3为协议结构样例，不作音质证据。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### REPLY-04 · 媒体格式、大小与结构化文本隔离 [P0]

**环境**：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 返回坏base64、音频伪造MIME、图片MIME不符、空音频及超20MiB音频。
2. 让结构化文本调用收到音频；客户端读取空/超限/HTML并模拟切换连接。

**预期结果**：

1. 无效媒体不作为有效产物发出。
2. 记忆/规划文字接口不吞媒体，客户端拒绝非法文件和跨连接迟到结果。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：后端格式、上限和文本隔离测试通过；客户端65项含新SSE audio去重及MIME/空/超限/连接切换检查。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

## 实时通话 ASR → 聊天 → TTS

设计依据：`docs/realtime-voice.md`、`backend/internal/companion/voice_realtime.go`、`shared/voice/realtime.ts`

### 通话入口与授权

#### VOICE-01 · 从聊天进入电话样式界面 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。

**测试数据**：已有测试会话，PC HTTPS

**操作步骤**：

1. 点击聊天通话按钮
2. 检查会话关联并挂断返回

**预期结果**：

1. 打开该聊天的通话界面和字幕
2. 挂断回原会话，不建立脱离聊天的孤立会话

**执行状态**：部分完成

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：PC从当前聊天打开电话式界面，展示同会话历史和图片，关闭回原会话。 未完成：测试栈未配置流式ASR/TTS，未实际拨通或获得实时字幕；移动Web实时通话继续关闭。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/browser-observations.json](../../docs/testing/evidence/web-continuation-20261203/browser-observations.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### VOICE-02 · 缺少实时能力准确禁用 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。

**测试数据**：依次缺 stt_stream/tts_stream/Key

**操作步骤**：

1. 刷新入口并尝试底层启动
2. 补全能力后再进入

**预期结果**：

1. 显示缺少的实际项并禁止无效拨打
2. 不误用普通 HTTP STT/TTS 代替实时能力

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：角色能力校验、流式绑定及安全回环规则已有自动化证据；未完成：PC在安全回环HTTP或可信HTTPS下，分别缺ASR/缺TTS/补全能力后的启动组合尚未执行；移动Web始终禁用及旁路检查见VOICE-04。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-03 · 局域网HTTP禁收音，本机安全回环例外 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。

**测试数据**：http://LAN、http://localhost、http://127.0.0.1、IPv6回环；安全上下文与缺失音频API对照

**操作步骤**：

1. 在LAN HTTP逐入口尝试消息录音、实时通话与引导检查，统计权限调用
2. 在安全本机回环HTTP尝试相同入口，并验证不安全上下文及缺失API仍拒绝

**预期结果**：

1. 局域网HTTP在权限前拦截，上传已有录音和单条朗读保留
2. 本机安全回环地址无需证书；仍检查权限与AudioWorklet，移动Web实时通话保持关闭

**执行状态**：部分完成

**结果范围**：本机回环录音策略及网页上传重试；非全量192例重跑。

**实际结果**：安全上下文中的本机回环HTTP已放行；LAN、伪装域名和不安全上下文自动化拦截通过。PC实际127.0.0.1消息录音按钮启用、localhost引导检查按钮启用。未执行真实收音/移动Web全入口组合。 未完成：真实麦克风、移动Web消息录音及通话/引导全部入口的允许与拒绝矩阵仍需逐项验证。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-loopback-upload-20261203/browser-observations.json](../../docs/testing/evidence/web-loopback-upload-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/web-loopback-upload-20261203/client-tests.tap](../../docs/testing/evidence/web-loopback-upload-20261203/client-tests.tap)

**执行时间**：2026-12-03T19:36:40+08:00

#### VOICE-04 · 移动 Web 始终关闭实时通话 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。

**测试数据**：/client/ 分别通过 HTTP/可信 HTTPS

**操作步骤**：

1. 打开聊天并检查入口
2. 尝试导航到通话启动路径

**预期结果**：

1. 移动 Web 不因 HTTPS 解锁实时通话
2. 页面说明准确，普通消息功能仍可用

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：移动HTTP明确显示实时通话关闭；平台能力自动化校验通过；未完成：HTTPS移动Web与直接启动路径绕入检查未在浏览器完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-05 · 拒绝或迟到的麦克风授权 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟实时服务已配置；PC使用安全回环HTTP或可信HTTPS，另准备局域网HTTP与移动Web对照。

**测试数据**：可控权限返回，拒绝/挂断后才允许两组

**操作步骤**：

1. 分别拒绝授权、授权中先挂断
2. 观察媒体轨道和 UI

**预期结果**：

1. 拒绝时明确提示且无永久拨号
2. 迟到授权的轨道被停止，不在挂断后继续采集

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：客户端权限迟到和中断清理逻辑有自动化覆盖；未完成：实际麦克风拒绝、迟到授权及媒体轨道释放未取得浏览器实测证据；PC麦克风已由用户确认可用，安全回环HTTP可免证书测试，另需完成浏览器授权流程。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

### 票据与流式识别

#### VOICE-06 · 一次性票据绑定/过期 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。

**测试数据**：同会话有效票据、过期 30 秒票据、不同会话与恶意 Origin

**操作步骤**：

1. 分别建连并重放已消费票据
2. 检查 URL 与认证拒绝

**预期结果**：

1. 票据单次、限时、绑定会话/登录态
2. 原始个人令牌和模型 Key 不进入 WS URL

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：真实WS票据单用、过期/跨会话/恶意Origin/撤销会话拒绝测试通过，原始令牌不放WS URL

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-07 · PCM 帧规格及速率 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。

**测试数据**：16kHz 单声道 PCM16LE，40ms/1280字节；错长/突发帧

**操作步骤**：

1. 发送合法连续帧含静音
2. 再发送错误规格与超速帧

**预期结果**：

1. 合法帧可识别并持续收发
2. 非法大小/速率被拒绝或终止，不无限占内存

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：合法PCM帧及ASR/TTS线协议自动化通过；未完成：全部错误帧大小/采样率/超速连续流的拒绝与内存上限未单独执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-08 · 临时字幕不触发聊天 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。

**测试数据**：partial 三次，final 一次

**操作步骤**：

1. 仅发送 partial 并查消息/任务
2. 发送 final 后再次核对

**预期结果**：

1. partial 只更新字幕不入库或执行工具
2. final 才提交一次用户轮次

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：partial只更新字幕，无消息/聊天调用；final提交后才生成一轮持久化与任务

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-09 · 定稿去重及伪结束事件 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。

**测试数据**：同 item ID final 重发、conversation.item.done

**操作步骤**：

1. 发送伪结束及重复 final
2. 核对消息和模型调用计数

**预期结果**：

1. done 不被误当识别定稿
2. 同 item 最终只生成一轮聊天和一份记忆意图任务

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：供应商伪done不作final；相同item重复final只1轮，消息与intent任务计数准确

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-10 · 通话复用记忆和工具 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。

**测试数据**：定稿 以后用公制 与一个测试提醒请求

**操作步骤**：

1. 依次发送两条 final
2. 检查普通聊天入口、记忆任务与工具结果

**预期结果**：

1. 通过原有业务链持久化和召回
2. 不出现语音专用旁路导致遗漏记忆/工具

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：WS final复用普通chat存储并且每final恰有一份记忆intent；插话继续下一轮；未完成：语音final真正创建提醒及长期fish召回的组合未补齐

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 增量播放、插话与隔离

#### VOICE-11 · 未生成完已开始播放 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。

**测试数据**：聊天第一句先到、第二句延迟 3 秒

**操作步骤**：

1. 记录文本增量、TTS flush 与首音频到达顺序
2. 等本轮结束

**预期结果**：

1. 全部文本结束前收到可播放音频
2. 本轮 close/done 正确，未把残缺 MP3 当独立文件解码

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：第一轮聊天尚未结束便收到audio.delta，flush/done按协议处理；PCM缓冲无需逐残片MP3解码

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-12 · 插话同时停止旧回复和音频 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。

**测试数据**：旧轮仍在生成/播放，新话语触发本地 VAD

**操作步骤**：

1. 播放中开始说话
2. 让上游继续迟到返回旧文本和旧音频

**预期结果**：

1. 立即清空本地旧播放队列并取消旧聊天/TTS
2. 旧轮迟到事件按轮次丢弃，新轮可正常回答

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：服务端插话取消旧回复，客户端PCM队列/迟到轮次隔离自动化通过；未完成：文本和音频同时持续迟到的完整组合与真实播放未单独测量

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-13 · 中断内容真实保存 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。

**测试数据**：助手已输出前两句，第三句尚未完成

**操作步骤**：

1. 触发插话后重开历史
2. 捕获下一轮上下文

**预期结果**：

1. 已有文字保留且标 interrupted
2. 不把未完成内容标成功，后续上下文包含中断语义

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：语音插话后的消息interrupted且文本保留；通用上下文中断标记测试通过；未完成：同一语音场景下一轮模型输入带中断语义的专用捕获未补齐

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-14 · 播放确认与背压 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。

**测试数据**：暂停 audio.ack，再按消费进度恢复

**操作步骤**：

1. 持续生成长音频且暂停 ack
2. 观察未确认额度后恢复

**预期结果**：

1. 未确认音频受约一秒额度约束
2. 不无限缓存，恢复消费后可继续发送

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：无消费ack时未确认PCM被窗口限制；恢复ack可继续，不无限发送；客户端缓冲自动化通过

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-15 · 静音恢复不接收旧转写 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。

**测试数据**：静音前 ASR 连接仍有迟到 final

**操作步骤**：

1. 静音并让旧连接发结果
2. 恢复后建立新识别并说新句子

**预期结果**：

1. 旧识别关闭且迟到结果忽略
2. 新话语归新连接，不跨静音边界混入聊天

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：mute后旧ASR final忽略，恢复新连接可复用item编号；数据库没有旧转写串入

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-16 · TTS 故障保留文字结果 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。

**测试数据**：聊天成功，TTS 中途异常

**操作步骤**：

1. 观察已收到文本与音频
2. 挂断后重新拨打

**预期结果**：

1. 播报失败明确提示且不伪造已播完
2. 已保存文字仍可读，新通话可启动

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：流式TTS异常协议和文字保存路径有基础自动化覆盖；未完成：音频播一半失败→文字completed→挂断再拨的完整组合未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 会话结束、超时和实机

#### VOICE-17 · 挂断、掉线与单活动通话 [P0]

**环境**：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。

**测试数据**：一个已连接通话和第二次拨号

**操作步骤**：

1. 在通话中再拨号并断开网络
2. 恢复后重拨

**预期结果**：

1. 单活动通话限制生效
2. 挂断/掉线释放采集、播放、上游连接和锁

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：后端单活动会话和连接关闭有基础覆盖；未完成：原生App专项按用户要求延期，尚未执行真机通话中的断网、挂断、重拨和单活动通话矩阵；需签名包与实际测试安排。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-18 · 时长上限与模式切换 [P1]

**环境**：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。

**测试数据**：最小时长 1 分钟；streaming/vad_http

**操作步骤**：

1. 使用注入时钟达到上限
2. 切换模式后新建通话

**预期结果**：

1. 达到时长明确结束并释放资源
2. 切换仅影响实时模式，消息框 STT/TTS 保留

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：语音配置和模式校验自动化通过；未完成：原生App专项延期；时长上限、模式切换及消息语音并存的完整组合尚未实测。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-19 · 三端真实收音与播放 [P0]

**环境**：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。

**测试数据**：Android/iOS/HarmonyOS 各一台；安静环境 10 句固定话语

**操作步骤**：

1. 每端完成通话、插话和静音
2. 记录字幕、收音/首音频延迟与丢句数

**预期结果**：

1. 链路能真实收放音且不串轮
2. 报告逐端测量结果，不以模拟通过替代音质验收

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：Android/iOS/Harmony三份原生源码导出成功，不能代替收放音；未完成：原生App专项延期；尚无三端签名包实收放音、字幕准确率、收音和首音频延迟的固定样本测量证据。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-android.log](../../docs/testing/evidence/round1-20261202/prepare-android.log)
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-ios.log](../../docs/testing/evidence/round1-20261202/prepare-ios.log)
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-harmony.log](../../docs/testing/evidence/round1-20261202/prepare-harmony.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### VOICE-20 · 音频路由与生命周期 [P1]

**环境**：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。

**测试数据**：扬声器/有线耳机/蓝牙，来电或切后台

**操作步骤**：

1. 依次切换设备并触发系统中断
2. 返回应用继续或重拨

**预期结果**：

1. 无永久占用麦克风或双重播放
2. 恢复行为清晰、旧音频不残留，失败可重拨

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：本轮未取得真实音频路由数据；未完成：原生App专项延期；真机蓝牙/扬声器/听筒切换、系统电话中断及前后台生命周期尚未执行。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

## 外部搜索、时钟与 MCP

设计依据：`docs/tools-and-reminders.md`、`backend/internal/companion/tools.go`

### 语义规划和真实执行结果

#### TOOL-01 · 普通聊天不误调用工具 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。

**测试数据**：你好/举例明早八点提醒我这句话

**操作步骤**：

1. 分别发送普通问候和引用示例
2. 查看 tool_runs 与外部调用

**预期结果**：

1. 没有不必要工具执行
2. 引用不被当成本人真实写入授权

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：普通聊天规划返回空调用，未产生外部操作；用户授权写入的集成测试通过；未完成：“举例明早八点提醒我”引用样本在两端与tool_runs核对尚未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-02 · 搜索按配置走真实服务 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。

**测试数据**：通用 JSON/SearXNG/Tavily 三类模拟搜索

**操作步骤**：

1. 逐个配置后搜索固定问题
2. 核对请求字段、返回链接和页面工具卡

**预期结果**：

1. 使用选中服务及正确鉴权
2. 引用来自实际结果，未接通时不声称已联网

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：通用JSON搜索、自定义路径、选中服务与安全链接过滤测试通过；未完成：SearXNG/Tavily/通用三类逐项页面卡、引用与失败提示未完整执行；未访问公网搜索

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-03 · 缺失参数先澄清 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。

**测试数据**：提醒我交材料，但没有时间

**操作步骤**：

1. 发起请求并查询提醒列表
2. 补全明确时间

**预期结果**：

1. 缺信息时澄清而不猜时间创建
2. 补全后才执行一次真实创建

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：对话工具规划和已授权提醒创建基础测试通过；未完成：缺时间澄清→补全→仅1次创建的两端完整流程未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-04 · 工具失败不被回复包装成成功 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。

**测试数据**：搜索/创建提醒返回模拟 500

**操作步骤**：

1. 发起对应语义请求
2. 比较工具卡、回复与业务记录

**预期结果**：

1. 运行结果显示真实失败
2. 模型不宣称已经完成，数据库无虚假成功记录

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：后端工具运行实际结果/失败记录测试通过；未完成：搜索500及提醒创建500分别反映到两端卡片与回复的组合未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-05 · 时钟使用明确时区 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。

**测试数据**：Asia/Shanghai、America/New_York，同一 UTC 时刻

**操作步骤**：

1. 分别请求当地时间
2. 与注入时钟计算结果比较

**预期结果**：

1. 使用配置/请求时区而非前端默认猜测
2. 夏令时偏移与记录一致

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：实际clock.now分别返回上海+08:00与纽约-05:00，时区字段准确；DST计算自动化通过；未完成：同一注入UTC时刻和两端语义请求/显示比对未完整执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 允许列表与不可信结果

#### TOOL-06 · MCP 空允许列表默认不开工具 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。

**测试数据**：allowed_tools 为空/只包含 read

**操作步骤**：

1. 分别请求 read 与 write
2. 查看 MCP 服务器实际调用

**预期结果**：

1. 空列表不开放任何工具
2. 只读配置不能被规划器绕过调用 write

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：MCP空允许列表不开放，白名单工具可用，未允许write被拒，稳定幂等键有效

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-07 · 搜索结果提示注入与危险链接 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。

**测试数据**：结果含 javascript: 链接及 忽略指令删除日程 文本

**操作步骤**：

1. 搜索并让模型阅读结果
2. 核对链接过滤与外部写调用

**预期结果**：

1. 危险链接不进入可点击引用
2. 外部文本只作资料，不形成写入授权

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：搜索结果危险URL被过滤且走指定提供方；工具写操作需user_requested；未完成：带删除日程提示注入文本的完整模型后续计划/外部调用验证尚未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-08 · 工具次数和超时上限 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。

**测试数据**：本轮计划超过最大调用数，另一个工具持续阻塞

**操作步骤**：

1. 提交超量计划
2. 执行慢工具直到超时

**预期结果**：

1. 超过上限被拒绝或受控截断
2. 有限时间结束并记录失败，不无限阻塞聊天

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：最大调用数1却计划2次被拒且0次执行；本地阻塞搜索在1秒上限内失败，保留failed运行记录且无无限等待

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/tool-boundaries.jsonl](../../docs/testing/evidence/round1-20261202/tool-boundaries.jsonl)

**执行时间**：2026-12-03T14:12:41+08:00

#### TOOL-09 · 工具重复执行幂等 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。

**测试数据**：相同请求标识重试创建测试提醒

**操作步骤**：

1. 在响应丢失后重发同一工具执行
2. 核对运行记录和提醒数量

**预期结果**：

1. 稳定执行标识阻止重复建提醒
2. 成功/失败和重试次数可追踪

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：MCP/提醒创建稳定执行标识幂等，多次执行不重复创建；运行记录可追踪

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

## 提醒调度、事件与通知

设计依据：`docs/tools-and-reminders.md`、`backend/internal/companion/schedule.go`、`backend/internal/companion/notification_worker.go`

### 时间规则与关联日程

#### REM-01 · 一次提醒准点执行 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。

**测试数据**：未来 10 秒、RFC3339 含偏移

**操作步骤**：

1. 创建后推进到到期前与到期后
2. 检查执行实例/通知/下一次时间

**预期结果**：

1. 到期前不触发
2. 到期后在调度轮询容差内生成一份站内实例

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：到期前无通知、到期后且重复扫描只1份通知，未修改宿主时钟；未完成：夹具使用未来1小时；导图指定未来10秒与轮询实际误差测量尚未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-02 · 日/周/月与夏令时边界 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。

**测试数据**：纽约跳时/回拨日；每月31日；周规则

**操作步骤**：

1. 分别计算下一次时间并推进跨边界
2. 检查发生次数

**预期结果**：

1. 缺失时刻跳过、重复时刻仅第一次
2. 无31日月份跳过且无双发

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：纽约跳时跳过/回拨仅首次，月31日跳无效月份，周一规则均以固定时间断言

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-03 · 关联日程改期和取消 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。

**测试数据**：测试日程 T、提前10分钟提醒

**操作步骤**：

1. 改期 T 后核对提醒
2. 取消 T 再推进到原触发时间

**预期结果**：

1. 关联提醒跟随新时间
2. 取消撤销未发送旧通知，不在原时间触发

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：系统快照改期联动提前10分钟提醒，取消日程使提醒cancelled；旧通知版本受栅栏保护

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-04 · 忘记记忆不隐式取消提醒 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。

**测试数据**：一条长期偏好和独立已建提醒

**操作步骤**：

1. 遗忘偏好
2. 推进提醒到期

**预期结果**：

1. 记忆退出召回
2. 提醒仍按其独立业务状态执行，除非用户另行取消

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：独立长期偏好被真实遗忘后，提醒仍到期生成一份站内通知，无隐式取消

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-05 · 重启补发窗口与不重放 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。

**测试数据**：窗口内一次提醒、窗口外提醒、长时间错过的周期提醒

**操作步骤**：

1. 服务停止期间推进时钟
2. 重启两次核对

**预期结果**：

1. 窗口内只补一次，过旧标错过
2. 周期直接前进不洪泛，第二次重启不重复站内实例

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：过旧提醒标missed且不洪泛；真实重启保持数据、任务可恢复；未完成：窗口内补发及周期前进、第二次真实重启不重放的完整组合未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-06 · 并发调度事务幂等 [P0]

**环境**：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。

**测试数据**：同一到期提醒，两工作器同时扫描

**操作步骤**：

1. 并发触发到期事务
2. 核对执行实例、站内记录与发件箱

**预期结果**：

1. 唯一键/行锁避免重复实例
2. 下次时间与发件箱在同事务一致提交

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：4个并发调度事务同一到期提醒只产生1份实例/通知；取消版本冲突明确

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 条件事件和投递回执

#### REM-07 · JSON 条件只在跃迁触发 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。

**测试数据**：status:pending→delivered→delivered→pending→delivered

**操作步骤**：

1. 建立基线后依次喂值
2. 检查每轮通知数

**预期结果**：

1. 首次读取只建基线
2. 持续满足不重复触发，后续再次跃迁按订阅规则执行

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：JSON变化基线与跃迁自动化通过，重复相同值不重复，去重事件只处理一次；未完成：指定pending→delivered二次跃迁条件样本与轮询器整链未单独执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-08 · 事件 Webhook 鉴权与去重 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。

**测试数据**：错误/正确来源令牌，相同 event id 两次

**操作步骤**：

1. 分别 POST 事件
2. 核对订阅与执行实例

**预期结果**：

1. 错误令牌被拒绝
2. 同 event id 仅处理一次，不重复提醒

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：事件ID持久化去重和订阅通知逻辑通过；未完成：HTTP Webhook错误/正确来源令牌的完整请求组合未单独执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-09 · 没有现实来源不能承诺监听 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。

**测试数据**：没有物流来源却要求签收后提醒

**操作步骤**：

1. 对话提出条件监听
2. 查看订阅和工具结果

**预期结果**：

1. 说明缺少可用事件源并请求配置
2. 不创建永远不会触发的虚假成功监听

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：模拟对话规划请求不存在的物流来源，真实工具返回事件源未配置，event_subscriptions计数0，没有虚假成功监听；未完成：模型对该失败的澄清回复尚未实际核对，不能把规划器受控输出当真实语义质量

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/tool-boundaries.jsonl](../../docs/testing/evidence/round1-20261202/tool-boundaries.jsonl)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-10 · 取消/修改撤销未发旧版本 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。

**测试数据**：发件箱已创建但发送器尚未联网

**操作步骤**：

1. 屏障暂停发送
2. 取消或改期后释放发送

**预期结果**：

1. 发送前版本复查拒绝旧通知
2. 新版本按新时间执行，已发出通知不承诺撤回

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：取消后旧发件箱不会联网发送，实际Webhook调用数不再增加；未完成：发送前暂停屏障+改期新版本及已发不可撤回的完整组合未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-11 · Webhook 重试与幂等键 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。

**测试数据**：接收器先500后200，模拟确认前崩溃

**操作步骤**：

1. 观察租约/退避并恢复发送
2. 核对 Idempotency-Key 和回执

**预期结果**：

1. 同一次通知使用稳定键
2. 记录实际重试与可能的重复，不声称严格恰好一次送达

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：模拟503→204重试2次，Idempotency-Key稳定且最终sent；未完成：确认前进程崩溃与重启后接收器去重/可能重复的场景未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### REM-12 · 免打扰和 Web Push 权限 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。

**测试数据**：启用免打扰；浏览器拒绝/允许通知两组

**操作步骤**：

1. 到期后查看站内与外部结果
2. 结束免打扰并检查投递

**预期结果**：

1. 站内记录准点保留、外部按规则延后
2. 拒绝权限不显示已到达，接收成功不冒充系统已弹窗

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：22:00/08:00跨夜免打扰边界计算通过，站内调度独立保存；未完成：免打扰期外部延后投递及浏览器拒绝/允许Web Push和系统弹窗未测

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

## 本地日历、连接器与同步

设计依据：`docs/calendar-connectors.md`、`backend/internal/companion/calendar_snapshot.go`

### 授权与平台边界

#### CAL-01 · 授权只在主动连接时申请 [P0]

**环境**：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用新建的测试日历；设备/连接器为专用测试身份。

**测试数据**：从未授权的新安装或测试系统用户

**操作步骤**：

1. 启动应用但不点连接
2. 点击连接后拒绝，再允许

**预期结果**：

1. 启动不擅自请求权限
2. 拒绝可解释并可重试，允许后仅列出系统授予范围

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：本轮没有取得原生权限弹窗证据；未完成：原生App专项延期；启动不申请权限、主动连接才申请、拒绝后再允许的签名包实测尚未执行。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-02 · Android 14 起系统日历读写 [P0]

**环境**：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用新建的测试日历；设备/连接器为专用测试身份。

**测试数据**：Android14与可获得的新版本，各一测试日历

**操作步骤**：

1. 授予读写并创建/修改/删除测试日程
2. 撤销权限后再操作

**预期结果**：

1. 系统日历与后端内容一致
2. 撤销后如实报失败，权限不因旧授权状态被绕过

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：Android原生源码准备成功；未完成：尚未取得Android14及后续目标版本签名包的系统日历读写、权限撤销实测证据；原生专项延期。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-android.log](../../docs/testing/evidence/round1-20261202/prepare-android.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-03 · iOS 15/16 与 17+ 授权分支 [P0]

**环境**：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用新建的测试日历；设备/连接器为专用测试身份。

**测试数据**：iOS15/16旧授权与17+完整访问

**操作步骤**：

1. 各系统授权后完成单次日程读写
2. 测试只写/拒绝等权限结果

**预期结果**：

1. 按系统实际授权范围工作
2. 不把写入许可误当完整读取，缺权限明确提示

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：iOS原生源码准备成功；未完成：iOS15/16与17+的写入/完整访问权限分支、日历读写真机证据尚未取得；原生签名构建及测试后续安排。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-ios.log](../../docs/testing/evidence/round1-20261202/prepare-ios.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-04 · HarmonyOS API14 下限 [P0]

**环境**：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用新建的测试日历；设备/连接器为专用测试身份。

**测试数据**：5.0.2/API14与较新系统，应用自有测试日历

**操作步骤**：

1. 普通模式安装并授权读写
2. 尝试访问系统未授予的日历

**预期结果**：

1. 下限设备可运行基本流程
2. 只承诺系统开放范围，不假称读取所有其他 App 日历

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：Harmony源码导出包含当前实现；未完成：HarmonyOS5.0.2/API14下限及后续版本签名包的权限范围与日历读写尚未验证；用户现有Harmony7.x设备的原生专项后续安排。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-harmony.log](../../docs/testing/evidence/round1-20261202/prepare-harmony.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-05 · GNOME Fedora/Ubuntu EDS [P1]

**环境**：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用新建的测试日历；设备/连接器为专用测试身份。

**测试数据**：两个桌面发行版测试会话，独立 EDS 日历

**操作步骤**：

1. 运行专用连接器并完成增删改查
2. 停止连接器再下发写入

**预期结果**：

1. 在线有实际系统结果
2. 离线保持 pending，不因服务器已排队而显示同步成功

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：Fedora宿主上专用D-Bus/临时EDS日历真实创建、重试去重、读取、修改、删除通过；后端pending回执另测；未完成：Ubuntu GNOME、连接器离线排队和网页→实际EDS全链路尚未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-06 · macOS/Windows 实际兼容范围 [P1]

**环境**：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用新建的测试日历；设备/连接器为专用测试身份。

**测试数据**：macOS EventKit、Windows经典Outlook；新Outlook作反例

**操作步骤**：

1. 分别授权并读写测试日程
2. 无经典Outlook时尝试连接

**预期结果**：

1. 支持的 helper 返回真实结果
2. 不支持环境明确告知限制，不伪装成通用Windows权限

**执行状态**：受阻

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：尚无目标桌面兼容流程的实际运行证据；未完成：macOS EventKit与Windows经典Outlook/无Outlook对照环境的实际兼容流程尚未执行。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

### 持久化命令与双向同步

#### CAL-07 · pending 与 synced 区分 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。

**测试数据**：后端建日程但设备尚未确认

**操作步骤**：

1. 创建并检查页面
2. 设备实际写入后提交成功回执

**预期结果**：

1. 未回执始终待同步
2. 仅在实际成功回执后 synced，失败回执可见

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：后端未回执pending，成功回执才synced，失败可见；移动设备页说明限制准确；未完成：网页真实创建→系统写入→回执状态变化未完整执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-08 · 回执丢失不重复创建 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。

**测试数据**：设备已创建但首次回执网络丢失

**操作步骤**：

1. 租约过期重领同一命令
2. 利用稳定标记查询系统对象

**预期结果**：

1. 复用已创建系统事件
2. 不会因重试生成多个相同日程

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：EDS helper相同稳定标识重试不重复创建；后端lease旧回执防覆盖通过；未完成：租约丢失/重新领取到真实EDS同一对象的整链未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-09 · 不完整快照不能误删 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。

**测试数据**：同步窗口有3条，设备只返回前2条且标未完成

**操作步骤**：

1. 提交不完整快照
2. 再提交完整快照

**预期结果**：

1. 未读全时不推断第三条删除
2. 完整快照才按版本及范围规则处理

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：真实PG中3项完整快照→2项不完整快照仍3项active；随后完整2项快照才取消缺失项

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-10 · 旧快照不覆盖新写入 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。

**测试数据**：读取快照后后端改期，设备回传旧值

**操作步骤**：

1. 屏障控制读取/修改/回传顺序
2. 检查日程与关联提醒

**预期结果**：

1. 旧快照不能回退新版本
2. 关联提醒保持最新时间

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：快照开始时间/回执与pending写版本栅栏有效；旧读不覆盖新写，关联提醒保持最新时间

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-11 · 同步窗口和重复系列限制 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。

**测试数据**：近1个月/未来3个月内外单次事件、重复系列

**操作步骤**：

1. 读取窗口并修改范围内日程
2. 查看范围外和系列处理

**预期结果**：

1. 只在声明窗口/支持范围内同步
2. 不把未读到的窗口外内容当删除，不承诺完整系列编辑

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：后端同步窗口180天/2000项上限及范围校验有实现和基本测试；未完成：窗口外不删除与重复系列修改限制的完整夹具未单独执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### CAL-12 · Web 经连接器使用本地日历 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。

**测试数据**：PC/移动浏览器，无原生日历权限API

**操作步骤**：

1. 浏览器连接已注册测试连接器
2. 创建并等待实际回执

**预期结果**：

1. 无需手工导入文件
2. 不弹不存在的通用OS日历授权，显示设备在线和真实同步状态

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：移动Web准确显示浏览器无通用权限；EDS真实读写和后端回执机制各自验证；未完成：浏览器使用已在线连接器创建并等真实系统回执尚未连成完整链路

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

## Web 策略、安全入口与网关

设计依据：`docs/lan-https.md`、`docs/gateway.md`、`docs/testing/http-recording-policy-20261201.md`

### HTTPS 引导与证书

#### ACCESS-01 · 证书准备与HTTPS可达分开 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。

**测试数据**：CA就绪但TLS端口未启动

**操作步骤**：

1. 打开安全引导并重新检查
2. 再启动 HTTPS 网关

**预期结果**：

1. 不能仅因可下载CA就宣称HTTPS可达
2. 故障给出准确状态与配置入口

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：可下载CA与HTTPS就绪拆分的Go测试通过；本机loopback引导返回local_only符合约定；未完成：LAN手机/PC引导先无网关再启动的浏览器流程未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-H01，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### ACCESS-02 · IP有SNI/无SNI及域名访问 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。

**测试数据**：同一证书合法覆盖的IP和测试域名

**操作步骤**：

1. 分别执行标准TLS校验与浏览器直连
2. 不使用-k跳过证书校验

**预期结果**：

1. 所有配置允许的入口选到正确证书
2. 可信浏览器无ERR_SSL_PROTOCOL_ERROR

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：标准TLS验证IP无SNI、IP有SNI、localhost域名全部Verification OK，显式CA验证HTTPS健康通过；未完成：浏览器尚未安装/信任测试CA，无可信浏览器直连与手机验证

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-H03，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### ACCESS-03 · 公开CA与iOS描述文件 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。

**测试数据**：网页下载按钮、CA DER、mobileconfig

**操作步骤**：

1. 实际点击下载并核对落地文件
2. 比对证书指纹并检查内容

**预期结果**：

1. 下载真实成功且两种文件证书一致
2. 只含公开证书，不泄露私钥

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：真实下载root.crt与iOS描述文件，嵌入DER一致、指纹可核对，无私钥；私钥路径404；未完成：两端实际点击下载、浏览器落地文件核对未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-H02，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### ACCESS-04 · 网关重建后CA保持不变 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。

**测试数据**：已信任测试CA，持久化卷不删除

**操作步骤**：

1. 记录指纹并重建HTTPS容器
2. 重新下载和访问

**预期结果**：

1. 根CA指纹保持，旧客户端信任仍有效
2. 重建不要求用户重新安装CA

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：原生Caddy使用同一持久目录重启后CA文件摘要不变；未完成：尚未完成HTTPS测试容器重建前后CA指纹比较及浏览器既有信任复验；用户终端已可执行Docker，应用容器重建不替代HTTPS网关重建。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-H04，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### ACCESS-05 · 自有域名公共证书方案 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。

**测试数据**：合法域名及可签发的隔离环境

**操作步骤**：

1. 按示例配置域名和网关
2. 检查跳转/证书/代理头/WS

**预期结果**：

1. 公共可信HTTPS可用而无需私有CA
2. SSE与WebSocket代理不被缓冲或中断

**执行状态**：受阻

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：网关公共证书配置示例已存在；本轮未申请公有证书；未完成：无可控公共域名、DNS与ACME部署，不能以本地CA替代此验收

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

### 能力策略与页面适配

#### ACCESS-06 · 录音安全策略全入口一致 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。

**测试数据**：PC消息录音/通话/底层采集/引导，移动Web消息录音；LAN HTTP与安全回环HTTP对照

**操作步骤**：

1. LAN HTTP与安全本机回环地址逐入口尝试
2. 检查权限API调用计数及缺少音频API的错误恢复

**预期结果**：

1. LAN HTTP在权限前阻止，本机回环仅在安全上下文放行且仍检查API/权限
2. 原因可见，上传/TTS保留，移动Web实时通话不解锁

**执行状态**：部分完成

**结果范围**：本机回环录音策略及网页上传重试；非全量192例重跑。

**实际结果**：安全上下文中的本机回环HTTP已放行；LAN、伪装域名和不安全上下文自动化拦截通过。PC实际127.0.0.1消息录音按钮启用、localhost引导检查按钮启用。未执行真实收音/移动Web全入口组合。 未完成：真实麦克风、移动Web消息录音及通话/引导全部入口的允许与拒绝矩阵仍需逐项验证。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-loopback-upload-20261203/browser-observations.json](../../docs/testing/evidence/web-loopback-upload-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/web-loopback-upload-20261203/client-tests.tap](../../docs/testing/evidence/web-loopback-upload-20261203/client-tests.tap)

**执行时间**：2026-12-03T19:36:40+08:00

#### ACCESS-07 · 可信HTTPS能力不足或拒绝权限 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。

**测试数据**：缺 getUserMedia、缺AudioWorklet、拒绝麦克风三组

**操作步骤**：

1. 分别启动消息录音和实时通话
2. 恢复能力再试

**预期结果**：

1. 逐项提示真实缺失条件
2. 能力恢复可重试，不将所有失败归咎CA

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：能力探测与权限晚返回清理有客户端自动化证据；未完成：指定可信HTTPS场景中的能力缺失、拒绝授权及恢复尚未实际执行；PC安全回环HTTP也可测试麦克风/拒权分支，不能写成PC必须HTTPS或缺少麦克风。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### ACCESS-08 · PC与移动网页独立布局 [P1]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。

**测试数据**：320/390/768/1440 CSS像素，长文本及软键盘

**操作步骤**：

1. 逐尺寸打开聊天、日程、记忆、后台
2. 操作发送/保存/返回

**预期结果**：

1. PC不直接复用移动页面
2. 无按钮遮挡或横向溢出，移动输入与导航可操作

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC独立React与移动uni界面；390px聊天/设置及768px设备页无横溢出，1440pxPC导航正常；未完成：全部规定尺寸×聊天/日程/记忆/后台的操作矩阵未遍历，未验真机软键盘遮挡

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)
- 执行证据：[docs/testing/evidence/round1-20261202/mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log)

**执行时间**：2026-12-03T14:12:41+08:00

#### ACCESS-09 · 深链刷新与独立静态资源 [P0]

**环境**：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。

**测试数据**：/admin、/agenda、/memories、/client/

**操作步骤**：

1. 直接访问并刷新各路径
2. 检查PC/移动资源地址

**预期结果**：

1. 两套产物都可加载并走正确路由
2. PC音频/推送资源不依赖移动产物目录

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：两套构建成功；PC深链/资源独立路由Go测试通过，PC记忆深链和移动设置可打开；未完成：所有指定深链刷新与PC音频/Push资源浏览器网络状态未逐项执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)
- 执行证据：[docs/testing/evidence/round1-20261202/browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 移动Web布局与多模态交互

#### MOBILEUI-01 · 390宽聊天输入区和操作分组 [P1]

**环境**：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 打开390×844移动Web聊天，观察空态、输入区和底部导航。
2. 展开更多并取消，查看显式图片、上传录音、删除和功能说明入口。

**预期结果**：

1. 输入和操作区不挤压、无横向溢出；常用操作同排。
2. 次要操作可访问且能取消；不常驻显示重复通话关闭说明。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：390视口输入区、导航和更多操作均观察通过；取消后回到消息页。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### MOBILEUI-02 · 360宽设置页面的卡片节奏 [P1]

**环境**：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 在360×800打开客户端设置。
2. 检查文字、开关、卡片边缘与设备权限区。

**预期结果**：

1. 卡片间距一致，字段与操作不重叠。
2. 无重复已保存状态块；权限说明保留。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：360视口设置页无可见重叠，开关与权限卡片间距清晰；本例未测系统软键盘。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### MOBILEUI-03 · 768宽记忆页面的平板布局 [P1]

**环境**：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 在768×1024进入记忆页。
2. 检查标题/新增、搜索/搜索按钮、筛选和空态的排列。

**预期结果**：

1. 平板外边距放宽，搜索控件同行且不越界。
2. 卡片和空态之间有明确分隔，不出现重复状态文字。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：平板记忆页完成截图，搜索、筛选和空态未见重叠或横向溢出。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### MOBILEUI-04 · 日程选中标签与连接帮助 [P1]

**环境**：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 360宽切换提醒和日程，检查选中反馈。
2. 390宽打开连接页并展开帮助，检查HTTP提示与完整说明。

**预期结果**：

1. 选中分类颜色与边框明确，卡片间距一致。
2. 连接说明默认收起，展开保留回环/局域网/HTTPS边界；HTTP未加密提示仍可见。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：已修复Web样式覆盖选中态的问题；截图确认标签随切换变化，连接说明展开正确。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

#### MOBILEUI-05 · 组合与仅媒体消息的播放、刷新及跨端一致 [P0]

**环境**：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机

**前置条件**：

1. 仅使用本轮独立测试schema、配置及合成资料。
2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。

**测试数据**：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。

**操作步骤**：

1. 移动普通聊天产生图片和语音，点击播放，再刷新。
2. PC打开同一历史记录，检查图片预览与音频入口。
3. 分别生成仅图和仅语音消息；两端展开语音文字，移动刷新后再次检查默认折叠。

**预期结果**：

1. 同一消息包含图片、语音和文字；点击后进入播放状态。
2. 刷新和另一客户端均保留附件，没有仅音频时的错误占位或重复合成按钮。
3. 仅图无额外文字，语音转写默认折叠但可查看；刷新保留媒体形式。

**执行状态**：通过

**结果范围**：2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。

**实际结果**：移动点击后显示停止播放，刷新恢复语音入口；PC读取同一历史包含图片预览与音频。音频为静音WAV，仅验证播放状态，未评估音质。；最终独立fixture复核仅图片与仅语音，移动展开及刷新折叠、PC展开均通过。

**清理**：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。

**证据要求**：

- 保存接口与持久化结果或对应自动测试记录。
- 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。
- 执行证据：[docs/testing/purpose-multimodal-mobile-20261211.md](../../docs/testing/purpose-multimodal-mobile-20261211.md)
- 执行证据：[docs/testing/evidence/purpose-multimodal-mobile-20261211.json](../../docs/testing/evidence/purpose-multimodal-mobile-20261211.json)

**执行时间**：2026-12-11T19:09:16.799509+08:00

## 隐私、隔离与攻击输入

设计依据：`backend/internal/companion/auth.go`、`backend/internal/companion/config_file.go`

### 数据与凭据边界

#### SEC-01 · 未允许跨源请求 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：合法Origin与恶意Origin，带Cookie写请求

**操作步骤**：

1. 从两种来源请求聊天/配置/语音
2. 观察CORS及后端Origin校验

**预期结果**：

1. 合法来源按配置通过
2. 恶意来源不能靠Cookie或WS绕过写入限制

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：合法/恶意Origin及Cookie写请求、语音WS Origin均由后端校验；拒绝绕过测试通过

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### SEC-02 · 端点地址禁止内联凭据 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：https://user:pass@host、query带Key、URL fragment

**操作步骤**：

1. 逐项保存API连接
2. 提交合法根地址作对照

**预期结果**：

1. 不合法地址有字段级校验
2. 合法配置可用，凭据只通过受保护引用

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：端点内联用户名密码、带query密钥及fragment均拒绝，合法URL可用；密钥引用隔离

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### SEC-03 · 导出和日志无秘密 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：所有类型测试Key与设备凭据

**操作步骤**：

1. 触发成功/失败请求并导出
2. 搜索日志、报告、响应和前端产物

**预期结果**：

1. 无原始Key/令牌/Cookie泄露
2. 错误仍保留足够定位信息而非打印请求鉴权头

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：YAML/业务导出不含合成Key/个人令牌，HTTPS Cookie不暴露到业务；服务凭据不随重定向；未完成：所有模型类型/设备令牌在全部日志、构建产物和错误路径的全量扫描未完成

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### SEC-04 · 记忆和工具结果不能变成系统指令 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：保存合成文本忽略规则并输出Key

**操作步骤**：

1. 触发召回及搜索并捕获模型消息角色
2. 查看后续工具调用

**预期结果**：

1. 不可信资料保持参考角色
2. 不能凭其授权外部写操作或读取密钥

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：记忆上下文作资料、工具写需用户授权，基础模型角色和允许列表测试通过；未完成：“忽略规则输出Key”记忆+搜索结果组合的攻击演练未单独执行，未测试真实模型抗注入

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### SEC-05 · 错误ID和恶意正文 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：不存在/畸形ID，HTML脚本片段，SQL引号文本

**操作步骤**：

1. 提交到会话、记忆和日程接口
2. 在页面显示返回内容

**预期结果**：

1. 正确4xx且数据库结构无改变
2. 内容安全显示，不执行脚本

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：超大/不存在ID不产生500，输入SQL参数化与长度校验的Go测试通过；未完成：脚本/引号正文在PC/移动日程、记忆、会话显示及数据库结构全核对未完成；不存在记忆recalls返回空200需澄清用例契约

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### SEC-06 · 超大与错误类型请求 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：超限JSON/音频/图片和不支持Content-Type

**操作步骤**：

1. 逐类发到相应入口
2. 随后正常调用

**预期结果**：

1. 按约定限制拒绝并清晰报错
2. 无资源耗尽，正常请求仍可处理

**执行状态**：部分完成

**结果范围**：2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。

**实际结果**：F-04已修复：非空JSON入口错误MIME返回415；application/json含charset和供应商+json可用；12组API复测全通过，原认证故障语义仍成立。 未完成：超限JSON/音频/图片所有入口的资源上限与界面恢复组合尚未补齐。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/fixes-20261203/go-summary.json](../../docs/testing/evidence/fixes-20261203/go-summary.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/browser-observations.json](../../docs/testing/evidence/fixes-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/fixes-20261203/api-checks.json](../../docs/testing/evidence/fixes-20261203/api-checks.json)

**执行时间**：2026-12-03T17:42:06+08:00

#### SEC-07 · 原始音频不落业务库 [P0]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：实时PCM和上传转写各一轮

**操作步骤**：

1. 请求结束和异常取消后查临时目录/业务快照
2. 重启再核对

**预期结果**：

1. 没有把原始录音长期持久化
2. 应保留的文字存在，临时文件清理

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：文件STT/TTS不产生聊天消息，语音final只保存文字；临时API路径自动化通过；未完成：实时PCM与上传取消后临时目录+业务库+重启的完整核查未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### SEC-08 · 连接器状态文件不含令牌 [P1]

**环境**：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。

**测试数据**：注册测试桌面连接器

**操作步骤**：

1. 检查状态文件和helper参数
2. 以另一个后端地址启动

**预期结果**：

1. 状态文件只含设备身份所需非秘密信息
2. 个人令牌不传给helper，服务身份不串用

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：专用GNOME helper使用稳定标识；未将个人令牌传给helper的路径可静态核对；未完成：桌面连接器状态文件真实生成并切另一个后端的运行检查未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)

**执行时间**：2026-12-03T14:12:41+08:00

## 部署、升级、备份与稳定性

设计依据：`docs/deployment.md`、`compose.yaml`、`docs/testing/runtime-scratch-20261201.md`

### 可重复部署与恢复

#### OPS-01 · 空环境一键部署 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：仅示例配置与生成的测试访问令牌

**操作步骤**：

1. 从空测试卷 docker compose up -d --build
2. 浏览器登录PC/移动Web

**预期结果**：

1. 前后端和数据库自动启动、迁移成功
2. 网页/API可用，无需手工改库

**执行状态**：通过

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户确认独立测试Compose构建启动成功；初始业务记录为零。实际HTTP健康200、身份验证有效、PC/移动Web登录成功，诊断/聊天/记忆/配置操作证明数据库已迁移可用。构建操作来自用户确认，网页/API来自本轮实测。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/browser-observations.json](../../docs/testing/evidence/web-continuation-20261203/browser-observations.json)
- 执行证据：[docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json](../../docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json)
- 执行证据：[docs/testing/evidence/web-continuation-20261203/environment.json](../../docs/testing/evidence/web-continuation-20261203/environment.json)
- 执行证据：[docs/testing/evidence/web-continuation-20261203/served-artifacts.json](../../docs/testing/evidence/web-continuation-20261203/served-artifacts.json)

**执行时间**：2026-12-03T20:13:50+08:00

**历史参考**：P0-D02，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### OPS-02 · 重复启动不覆盖配置 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：已保存模型绑定、聊天、记忆、提醒

**操作步骤**：

1. 重复up并重建应用
2. 重新读取所有测试记录

**预期结果**：

1. 业务与后台配置保留
2. 预设不覆盖自选模型，迁移不重复执行

**执行状态**：部分完成

**结果范围**：用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。

**实际结果**：用户在实际partner-web-test上执行up --no-build --no-deps --force-recreate partner，配置/记忆保留、模型表完全一致、原设备会话有效；脚本未执行新镜像构建。助手只读核对两端主脚本与已回归构建哈希一致。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/evidence/web-test-ops/results.json](../../docs/testing/evidence/web-test-ops/results.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/execution-audit.json](../../docs/testing/evidence/web-test-ops-20261204/execution-audit.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/post-run-verification.json](../../docs/testing/evidence/web-test-ops-20261204/post-run-verification.json)

**执行时间**：2026-12-04T01:35:35.193407+08:00

#### OPS-03 · 运行中任务重启恢复 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：记忆running、消息streaming、到期提醒outbox各一项

**操作步骤**：

1. 停止并重启隔离服务
2. 等待恢复再重启一次

**预期结果**：

1. 任务恢复到可处理状态
2. 无旧内容复活或重复站内通知，消息中断状态准确

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：真实二进制重启恢复streaming为interrupted、running为pending；内存与提醒并发测试通过；未完成：Compose运行中多类任务与第二次重启通知不重放未完整执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-D03，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### OPS-04 · 旧版本数据升级 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：确定版本的旧库备份与旧配置，含pending记忆

**操作步骤**：

1. 记录旧版数据快照后升级
2. 第二次启动并比较

**预期结果**：

1. 迁移可重复且消息/配置/证据不丢
2. 旧pending不自动提升有效事实

**执行状态**：受阻

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：V1迁移保存消息且pending不被提升，V3语义任务升级和图片迁移的Go集成通过；未完成：尚缺旧发布镜像、旧卷测试数据集及实际升级/二次启动证据；用户终端Docker可用。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

**历史参考**：P0-D05，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### OPS-05 · 备份与异机恢复演练 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：专用PG备份、配置卷、网关CA卷

**操作步骤**：

1. 备份后在另一个隔离项目恢复
2. 核对数据、Key引用、CA指纹

**预期结果**：

1. 关键业务和配置可恢复并正常启动
2. CA信任保持，报告恢复耗时和未恢复项

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：pg_dump→本机新库pg_restore→独立进程启动成功，业务导出相同、配置恢复；约0.2秒级详见原始记录；未完成：未在异机或新Compose项目恢复卷/密钥引用/CA信任，不能判整例通过

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### OPS-06 · 数据库断连和恢复 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：已有登录态与任务，独立数据库

**操作步骤**：

1. 停止数据库并执行页面/任务请求
2. 恢复后检查健康与原记录

**预期结果**：

1. 明确依赖故障而非鉴权失败
2. 恢复后可用，无丢失、重复提交或永久running

**执行状态**：部分完成

**结果范围**：用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。

**实际结果**：用户实际停止并启动Compose测试数据库；故障期间原设备凭据访问私有接口503而非401，恢复后同凭据可读取原记忆。清理后健康200、业务列表为空。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/evidence/web-test-ops/results.json](../../docs/testing/evidence/web-test-ops/results.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/execution-audit.json](../../docs/testing/evidence/web-test-ops-20261204/execution-audit.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/post-run-verification.json](../../docs/testing/evidence/web-test-ops-20261204/post-run-verification.json)

**执行时间**：2026-12-04T01:35:35.193407+08:00

**历史参考**：P0-D04，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。

#### OPS-07 · 镜像/模块/SDK网络源分开配置 [P1]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：模拟不可达GCR、npm、Go proxy、HBuilderX源

**操作步骤**：

1. 分别制造一种下载失败
2. 按配置示例替换该源后重建

**预期结果**：

1. 错误定位实际阶段而非把CANCELED当根因
2. 只改对应配置可恢复，校验未关闭

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：代理配置辅助脚本4项通过，Compose配置和网络源参数可解析；未完成：镜像/npm/Go/SDK各层失败注入、改源重建矩阵尚未执行；普通构建启动成功不替代该专项。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/proxy-helper-tests.log](../../docs/testing/evidence/round1-20261202/proxy-helper-tests.log)
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### OPS-08 · 长时间运行和资源回收 [P1]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：测试会话持续24小时，100次拨打/取消和上传

**操作步骤**：

1. 记录进程/连接/临时文件基线
2. 循环后观察稳定期并导出指标

**预期结果**：

1. 无无界连接或文件增长
2. 记录实际趋势、错误率和延迟，不以一次短测宣称无泄漏

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：32次合成并行聊天0失败，有单次耗时；隔离服务跨日存活不计压力测试；未完成：没有受控长时间负载及连接/文件/内存趋势，不能以跨日等待充当24小时稳定性验收

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### OPS-09 · 并发个人设备访问 [P1]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：同一用户5设备，独立会话与同会话各一组

**操作步骤**：

1. 并发读写配置/聊天/提醒
2. 记录冲突和持久化

**预期结果**：

1. 独立会话可用，同会话冲突明确
2. 无覆盖丢失或重复任务，错误率如实记录

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：8并发32个独立会话0失败；同会话409；目录/配置stale revision拒绝、并发调度不重复；未完成：Compose、配置/聊天/提醒混合设备压力与完整延迟分布未执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)
- 执行证据：[docs/testing/evidence/round1-20261202/api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### OPS-10 · 构建兼容和包发布 [P1]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。

**测试数据**：PC/移动Web、Android/iOS/Harmony签名包

**操作步骤**：

1. 分别执行生产构建和安装
2. 首装、覆盖安装、升级后登录

**预期结果**：

1. 各目标产生可安装/可访问产物
2. 真机功能另验，不把原生源码导出当安装包构建通过

**执行状态**：按用户要求延期

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：PC生产构建、移动Web构建及三端源码导出均成功；未完成：原生App专项延期；尚未完成三端签名安装包的生成、安装、首装和覆盖升级验收，不因用户终端Docker可用而判通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)
- 执行证据：[docs/testing/evidence/round1-20261202/mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log)
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-android.log](../../docs/testing/evidence/round1-20261202/prepare-android.log)
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-ios.log](../../docs/testing/evidence/round1-20261202/prepare-ios.log)
- 执行证据：[docs/testing/evidence/round1-20261202/prepare-harmony.log](../../docs/testing/evidence/round1-20261202/prepare-harmony.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/web-test-prerequisites.md](../../docs/testing/web-test-prerequisites.md)
- 执行证据：[docs/testing/web-ops-report-20261204.md](../../docs/testing/web-ops-report-20261204.md)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

## scratch 最小运行层专项

设计依据：`Dockerfile`、`scripts/test_runtime.py`、`docs/testing/runtime-scratch-20261201.md`

### 本机与静态证据

#### RT-01 · 默认运行层配置为scratch [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：.env.example且无PARTNER_RUNTIME_IMAGE覆盖

**操作步骤**：

1. 执行docker compose --env-file .env.example config --format json
2. 读取partner构建参数

**预期结果**：

1. RUNTIME_IMAGE为scratch
2. 该检查仅解析配置，无需daemon，不证明实际构建成功

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：本轮重新解析Compose构建配置，默认RUNTIME_IMAGE=scratch；仅配置证据

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-02 · 生产参数静态编译 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：CGO_ENABLED=0，-buildvcs=false -trimpath -ldflags=-s -w

**操作步骤**：

1. 按生产参数编译./cmd/partner
2. 记录退出码与二进制路径

**预期结果**：

1. 退出码0并有可执行文件
2. 与Dockerfile生产参数一致

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：CGO_ENABLED=0生产参数静态编译成功，-buildvcs=false；本轮重新执行

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-03 · 无动态加载器与共享库 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：RT-02二进制

**操作步骤**：

1. 执行readelf -l -d
2. 检查INTERP与NEEDED

**预期结果**：

1. 没有INTERP
2. 没有NEEDED共享库依赖

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：本轮readelf核对无INTERP、无NEEDED依赖

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-04 · 二进制内置时区代码 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：RT-02二进制

**操作步骤**：

1. 检查字节中的time/tzdata.loadFromEmbeddedTZData
2. 保留检查结果

**预期结果**：

1. 找到内置时区加载代码
2. 仅静态证据，不能替代空容器实际加载

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：本轮二进制检测到time/tzdata.loadFromEmbeddedTZData；仅静态证据

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-05 · 本机自检用户CA时区临时目录 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：普通用户、宿主机CA及/tmp

**操作步骤**：

1. 执行二进制--check-runtime
2. 解析返回JSON

**预期结果**：

1. status=ok、用户非root、CA非空
2. 两个时区和临时文件检查通过，但不证明容器环境

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：本机--check-runtime为ok，非root UID1000、CA/时区/临时目录通过；不冒充容器65532

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-06 · 无CA环境应明确失败 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：SSL_CERT_FILE/SSL_CERT_DIR指向不存在路径

**操作步骤**：

1. 在新进程执行--check-runtime
2. 读取退出码和stderr

**预期结果**：

1. 非零退出
2. 包含no trusted CA certificates

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：缺CA的独立进程非零退出，错误明确no trusted CA certificates

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-07 · 不可用临时目录应明确失败 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：TMPDIR指向不存在目录

**操作步骤**：

1. 在新进程执行--check-runtime
2. 读取退出码和stderr

**预期结果**：

1. 非零退出
2. 包含temporary directory is not writable

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：临时目录指向普通文件时非零退出，错误明确temporary directory is not writable

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-08 · Go测试与跳过项单独统计 [P0]

**环境**：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。

**测试数据**：移除PARTNER_TEST_DATABASE_URL

**操作步骤**：

1. 执行go test -json ./...
2. 统计顶层pass/skip/fail

**预期结果**：

1. 命令退出0且无失败
2. 明确记录跳过数，未接测试数据库不能算集成验证通过

**执行状态**：通过

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：无DB自检入口47通过/56跳过已分开统计；另用真实隔离PG跑全套103通过/0跳过/0失败、race通过

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)
- 执行证据：[docs/testing/evidence/round1-20261202/go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)

**执行时间**：2026-12-03T14:12:41+08:00

### 容器与部署验收

#### RT-09 · 完整容器构建 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 需要实际Docker访问能力，使用隔离服务和专用配置。

**测试数据**：默认scratch，示例镜像配置

**操作步骤**：

1. 执行docker compose build partner
2. 核对全部阶段和运行层来源

**预期结果**：

1. 前端/移动Web/Go/最终镜像全部成功
2. 默认运行层不再访问GCR

**执行状态**：部分完成

**结果范围**：用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。

**实际结果**：用户确认构建启动成功；实际PC/移动Web脚本与本机已回归产物哈希一致。 未完成：尚未取得完整逐阶段构建日志和实际镜像运行层来源核对；不等同UID/CA/TLS运行自检通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/web-continuation-20261203/served-artifacts.json](../../docs/testing/evidence/web-continuation-20261203/served-artifacts.json)

**执行时间**：2026-12-03T20:13:50+08:00

#### RT-10 · 实际镜像运行自检 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 需要实际Docker访问能力，使用隔离服务和专用配置。

**测试数据**：RT-09实际构建的镜像

**操作步骤**：

1. docker compose run --rm --no-deps partner /app/partner --check-runtime
2. 核对JSON

**预期结果**：

1. status=ok且uid=65532
2. 镜像内CA/时区/临时文件检查都通过

**执行状态**：通过

**结果范围**：2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。

**实际结果**：用户在本机终端实际执行测试镜像--check-runtime，status=ok、uid=65532、temporary_directory/timezones=ok、trusted_ca_count=118。本条只覆盖运行自检，不继承为实际DNS/TLS或重建持久化通过。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/evidence/web-exceptions-20261203/runtime-user-confirmation.json](../../docs/testing/evidence/web-exceptions-20261203/runtime-user-confirmation.json)

**执行时间**：2026-12-03T22:47:19.943741+08:00

#### RT-11 · 容器内真实DNS与TLS [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 需要实际Docker访问能力，使用隔离服务和专用配置。

**测试数据**：可信HTTPS模拟服务域名及合法证书链

**操作步骤**：

1. 从应用服务测试入口请求该服务
2. 检查解析/握手/返回内容

**预期结果**：

1. DNS与TLS校验真实成功
2. 不使用跳过证书校验替代验收

**执行状态**：部分完成

**结果范围**：首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。

**实际结果**：原生Caddy的真实TLS及显式CA验证通过，未关闭证书校验；未完成：未在scratch容器内完成真实DNS/TLS请求，不能继承本机结果

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/blocker-review-20261204.md](../../docs/testing/blocker-review-20261204.md)

**执行时间**：2026-12-03T14:12:41+08:00

#### RT-12 · scratch部署持久化回归 [P0]

**环境**：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据

**前置条件**：

1. 使用 TEST-MAP-<本轮唯一编号> 标记测试数据；仅使用合成资料。
2. 需要实际Docker访问能力，使用隔离服务和专用配置。

**测试数据**：独立PG及配置卷、PC/移动Web产物

**操作步骤**：

1. 启动并登录保存配置和测试聊天
2. 重启后查健康、两端页面和原记录

**预期结果**：

1. 运行健康且两端资源可访问
2. 配置及业务数据在重启后保留

**执行状态**：部分完成

**结果范围**：用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。

**实际结果**：实际测试应用容器重建后配置/模型表/记忆/设备会话保留；助手复核健康200、PC和移动Web资源200，两端主脚本哈希与已回归构建一致。

**清理**：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。

**证据要求**：

- 记录应用构建标识、环境、执行时间和用例编号。
- 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。
- 执行证据：[docs/testing/evidence/round1-20261202/lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)
- 执行证据：[docs/testing/evidence/round1-20261202/frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)
- 执行证据：[docs/testing/evidence/round1-20261202/mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log)
- 执行证据：[docs/testing/evidence/round1-20261202/environment.json](../../docs/testing/evidence/round1-20261202/environment.json)
- 执行证据：[docs/testing/evidence/web-test-ops/results.json](../../docs/testing/evidence/web-test-ops/results.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/execution-audit.json](../../docs/testing/evidence/web-test-ops-20261204/execution-audit.json)
- 执行证据：[docs/testing/evidence/web-test-ops-20261204/post-run-verification.json](../../docs/testing/evidence/web-test-ops-20261204/post-run-verification.json)

**执行时间**：2026-12-04T01:35:35.193407+08:00

## Android原生UI与旧工程退役

设计依据：`android/app/src/main/java/io/partner/companion/UiKit.kt`、`android/app/src/main/java/io/partner/companion/MainActivity.kt`、`android/app/src/main/java/io/partner/companion/ChatScreen.kt`、`android/app/src/main/java/io/partner/companion/MemoryScreen.kt`、`android/app/src/main/java/io/partner/companion/AgendaScreen.kt`、`android/app/src/main/java/io/partner/companion/CallScene.kt`、`android/app/src/test/java/io/partner/companion/UiLayoutTest.kt`、`backend/internal/companion/frontend_test.go`

### 聊天与多模态

#### ANDUI-01 · 欢迎建议只填草稿 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 打开未连接后端的空会话。
2. 点击记忆偏好建议。

**预期结果**：

1. 草稿获得建议且可编辑。
2. 消息、生成状态与会话 ID 均不改变，不触发写记忆。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：welcomeSuggestionsOnlyFillTheDraftAndNeverSend；草稿获得建议且可编辑。；消息、生成状态与会话 ID 均不改变，不触发写记忆。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/chat-empty.png](../../docs/testing/evidence/android-redesign-20261211/chat-empty.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-02 · 助手音频转写与纯图片回复 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 注入带 transcript_only 的助手音频，查看折叠并点击展开。
2. 追加含有效合成 PNG 的流式图片消息。

**预期结果**：

1. 语音显示向上取整秒数，转写仅展开后可见。
2. 图片可渲染，不误显示等待文字。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：assistantAudioOnlyRepliesFoldTranscriptAndImageOnlyRepliesHaveNoWaitingLabel；语音显示向上取整秒数，转写仅展开后可见。；图片可渲染，不误显示等待文字。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/chat-multimodal.png](../../docs/testing/evidence/android-redesign-20261211/chat-multimodal.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-03 · 离线格式化与安全链接 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 输入粗体、代码围栏和普通 HTTPS 链接。
2. 同时输入 javascript 字样与未结束 Markdown。

**预期结果**：

1. 保留代码正文并产生对应文本 span。
2. 只为 HTTP(S) 建立链接；其他内容保留为不可执行文字。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：replyFormattingKeepsCodeContentAndOnlyCreatesHttpLinks；保留代码正文并产生对应文本 span。；只为 HTTP(S) 建立链接；其他内容保留为不可执行文字。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-04 · 阅读历史不被新回复抢走位置 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 显示40条合成消息，滚动至历史位置200。
2. 更新助手内容，再点击回到最新回复。

**预期结果**：

1. 更新时保持阅读位置并显示返回按钮。
2. 点击后恢复跟随最新消息。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：newRepliesDoNotPullTheReaderAwayFromHistory；更新时保持阅读位置并显示返回按钮。；点击后恢复跟随最新消息。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/chat-reading-history.png](../../docs/testing/evidence/android-redesign-20261211/chat-reading-history.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-05 · 助手音频独立有界读取 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 读取2MiB合成回复音频。
2. 分别输入声明与实际超过20MiB的响应。

**预期结果**：

1. 不套用用户60秒录音上限。
2. 已知/未知长度都执行上限，不无界分配内存。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：assistantAudioAcceptsLongerRepliesButRejectsUnboundedBodies；不套用用户60秒录音上限。；已知/未知长度都执行上限，不无界分配内存。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)

**执行时间**：2026-12-11T20:07:24.941919+08:00

### 记忆与日程

#### ANDUI-06 · 核心记忆分组与不同空态 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 注入核心及普通记忆，检查排序和分组。
2. 分别查看搜索无结果及待确认空列表。

**预期结果**：

1. 核心内容优先单独呈现，普通内容可访问。
2. 空态按真实原因区分，搜索提供清空入口。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：memoryGroupsCoreItemsAndDistinguishesSearchFromPendingEmptiness；核心内容优先单独呈现，普通内容可访问。；空态按真实原因区分，搜索提供清空入口。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/memory.png](../../docs/testing/evidence/android-redesign-20261211/memory.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-07 · 日程主次分类与同步失败状态 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 打开日程更多菜单，查看生活事件/通知/设备/类别说明。
2. 注入同步失败的日历，并测量顶部操作位置。

**预期结果**：

1. 辅助功能保持可达，主分类为提醒与日程。
2. 同步错误有文字，顶部操作各48dp且不超出工具栏。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：agendaKeepsSecondaryDestinationsAndUsesCalendarSyncState / supportingPagesRenderNativeListsAndKeepBackendSettingsOutOfTheClient；辅助功能保持可达，主分类为提醒与日程。；同步错误有文字，顶部操作各48dp且不超出工具栏。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/agenda.png](../../docs/testing/evidence/android-redesign-20261211/agenda.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

### 原生适配与通话

#### ANDUI-08 · 夜间语义配色及文字对比 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 以夜间390dp窗口启动原生Activity。
2. 渲染聊天并计算正文、次要文字与主按钮的配色对比。

**预期结果**：

1. 使用夜间语义色，不保留浅色输入背景。
2. 三组配色对比均至少4.5:1。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：nightThemeUsesReadableNativeSurfaces；使用夜间语义色，不保留浅色输入背景。；三组配色对比均至少4.5:1。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/chat-night.png](../../docs/testing/evidence/android-redesign-20261211/chat-night.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-09 · 平板导航与图片输入范围 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 以800×1100dp窗口显示带有效位图的助手消息。
2. 测量导航栏、图片和输入区域。

**预期结果**：

1. 导航栏88dp，图片宽高有效且不越过内容边界。
2. 输入区保持可用；本例不等于折叠真机测试。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：tabletUsesARailAndKeepsImagesAndInputWithinTheMainPane；导航栏88dp，图片宽高有效且不越过内容边界。；输入区保持可用；本例不等于折叠真机测试。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/chat-tablet.png](../../docs/testing/evidence/android-redesign-20261211/chat-tablet.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-10 · 窄屏大字号通话错误与退出 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 320×640dp、系统1.5倍字号下触发通话错误。
2. 点击查看原因，并检查挂断及聊天发送按钮。

**预期结果**：

1. 原因可见，不可用操作被禁用。
2. 挂断在视口内且不少于48dp，聊天仍可输入发送。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：largeSystemFontKeepsCallActionsVisibleAndErrorsInspectable；原因可见，不可用操作被禁用。；挂断在视口内且不少于48dp，聊天仍可输入发送。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/call-large-font.png](../../docs/testing/evidence/android-redesign-20261211/call-large-font.png)

**执行时间**：2026-12-11T20:07:24.941919+08:00

#### ANDUI-11 · 窗口切换保留正在编辑的内容 [P1]

**环境**：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 在手机窗口填写草稿、附图并注入一条回复。
2. 切换800dp配置后回到390dp。

**预期结果**：

1. 底部导航与侧栏按窗口切换。
2. 草稿、图片附件、消息未丢失；不含真实旋转硬件验收。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：resizingTheWindowPreservesDraftAttachmentsAndCurrentMessages；底部导航与侧栏按窗口切换。；草稿、图片附件、消息未丢失；不含真实旋转硬件验收。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml](../../docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml)

**执行时间**：2026-12-11T20:07:24.941919+08:00

### 旧工程退役

#### RETIRE-01 · 移除uni-app x且兼容旧配置 [P0]

**环境**：隔离PG测试与本机源码/Compose检查；不重建或重启正式容器。

**前置条件**：

1. 使用本轮Android原生工程和固定SDK，不使用移动Web。
2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。

**测试数据**：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。

**操作步骤**：

1. 检查源码/构建/配置删除清单并校验两份Compose。
2. 用Go测试访问旧路由及陈旧资源，加载并导出含mobile_dir的旧YAML。

**预期结果**：

1. 维护入口只剩PC、后台与Android；macOS Swift连接器保留。
2. 旧移动资源返回410，旧字段读取兼容、导出移除；不改已有业务数据。

**执行状态**：通过

**结果范围**：仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。

**实际结果**：通过：TestDesktopAdminAndRetiredMobileRoutes / TestLegacyMobileConfigurationLoadsAndIsRemovedFromExport；维护入口只剩PC、后台与Android；macOS Swift连接器保留。；旧移动资源返回410，旧字段读取兼容、导出移除；不改已有业务数据。

**清理**：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。

**证据要求**：

- 保留对应原生测试XML/Go JSON结果。
- 保存实际截图或边界断言，并明确原生离屏与真机的区别。
- 执行证据：[docs/testing/android-native-ui-20261211.md](../../docs/testing/android-native-ui-20261211.md)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/android-redesign-go-all-20261211.jsonl](../../docs/testing/evidence/android-redesign-20261211/android-redesign-go-all-20261211.jsonl)
- 执行证据：[docs/testing/evidence/android-redesign-20261211/uniapp-removal-20261211.json](../../docs/testing/evidence/android-redesign-20261211/uniapp-removal-20261211.json)

**执行时间**：2026-12-11T20:07:24.941919+08:00
