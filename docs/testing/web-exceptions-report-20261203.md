# Web 异常恢复、真实模型样本与镜像自检补测

日期：2026-12-03，Asia/Shanghai。承接[上一批报告](web-continuation-report-20261203.md)。本批继续测试 Web；原生移动 App 仍延期，8 条文件选择器相关用例继续按用户决定豁免。

后续：用户已于2026-12-04完成隔离容器重建/数据库恢复脚本，结果及最新状态见[后续验证报告](web-ops-report-20261204.md)。本文保留本批执行时的结论。

## 结果与执行环境

本批闭合 **9 条**原来未完成的用例，另有 CHAT-07 从受阻改为部分完成。发现 **2 处页面缺陷，已修复并完成网页回归**。导图累计为 **62 通过、99 部分完成、23 受阻、8 用户豁免、0 当前失败，共 192 条**。这是多批次累计结果，不能称为本批重跑全部 192 条，也不代表第一轮已全部验收通过。

业务 API 和数据库使用已运行的独立测试容器：项目 `partner-web-test`，HTTP `127.0.0.1:18080`、PostgreSQL `127.0.0.1:15432`。测试模型为只监听测试网桥的合成上游；故障网关 `127.0.0.1:18889` 仅转发到该测试栈，不修改正式服务。

**修复前使用容器中的前端；修复后网页回归使用本机新构建的 PC 与移动 Web 资源，API 仍连接实际测试容器。** 当前工具不能操作 Docker，因此尚未将本批前端修复重新构建进运行镜像。移动 Web 在桌面浏览器中测试，没有将其写成手机实机结果。没有本批独立截图，页面证据为 CUA 的 AX/DOM 观察汇总。

## Web 异常和边界检查

| 用例 | 本批实际操作及结果 | 最新状态 |
| --- | --- | --- |
| AUTH-04 | PC 退出，另一 PC 标签和移动 Web 刷新清空私有内容、要求登录；重新登录后从移动页退出，PC 刷新同样失效；匿名私有 API 401 | 通过 |
| CHAT-02 | 网关以每块 1 字节发送 SSE；两端中文、emoji 完整，刷新历史仍与流式正文一致 | 通过 |
| CHAT-04 | 两端慢流收到部分正文后停止；重开/刷新保留正文并标 interrupted；下一轮成功 | 通过 |
| CHAT-05 | 同会话由 PC 标签占用，第二 PC 标签/移动 Web 提交均提示正在生成；草稿保留，释放后手动重试成功；没有重复写入 | 通过 |
| CHAT-07 | 首个 delta 后物理切断活动 SSE 的 TCP；修复后同步已提交消息和部分回复、标停止，两端草稿为空，无自动重发；下一轮和刷新恢复 | 部分完成：尚未覆盖页面全部 API 长期离线及恢复 |
| CHAT-08 | 两端上游 401，错误可识别、回复未完成；上游恢复后下一轮成功 | 通过 |
| CHAT-10 | 两端上游不返回响应头，显示超时并释放发送锁；正常下一轮成功。另在实际容器 API 使用单调时钟测得 **45.042 秒**，符合 45 秒配置及 44～49 秒断言窗口 | 通过 |
| CHAT-11 | 两端部分正文 ABC 后异常 EOF，保留 ABC、标失败；数据库未计为完成轮数 | 通过 |
| MEDIA-07 | 移动 Web 收到助手生成的固定 PNG，complete=true、解码为 1×1；刷新后恢复，图片归属于助手消息。PC 相应证据由上一批承接 | 通过 |

页面共执行 **31 轮**合成输入，位于两个测试会话；读取持久化历史逐一核对用户/助手配对、错误状态和唯一输入。API 另做 2 轮超时计时及恢复，不混入网页轮数。计时前数据库核对：0 条 streaming 残留，0 条失败/中断回复被计完成，16 条 completed 助手对应 16 个完成用户轮次。两端超时恢复后读取的 error 日志均为空。

证据：[修复前观察](evidence/web-exceptions-20261203/browser-before-fix.json)、[修复后观察](evidence/web-exceptions-20261203/browser-after-fix.json)、[31轮历史断言](evidence/web-exceptions-20261203/persisted-browser-turns.json)、[数据库状态](evidence/web-exceptions-20261203/database-status-checks.json)、[超时计时](evidence/web-exceptions-20261203/timeout-timing.json)、[故障网关事件](evidence/web-exceptions-20261203/proxy-events.jsonl)。固定 1px 图片只检验传输、解码和持久化，不评估生图质量。

## 本批发现并修复的缺陷

| 编号 | 修复前实际行为 | 修改与复测 |
| --- | --- | --- |
| F-05，P1 | 首个回复事件附近断流，后端已保存本轮；PC 未同步历史并放回原文，可能诱发手动重复发送；移动 Web 暂留“正在听你说”占位 | 两端断流后有界读取历史，区分已受理与未受理；已受理则同步部分正文及中断状态，不放回草稿、不自动重发。历史无法确认时显示明确提示。PC 统一中文网络错误。两端实际切 TCP、续聊、刷新复测通过 |
| F-06，P2 | 移动 Web 的并发提交被 409 拒绝时，将另一标签仍在生成的助手误标为“已停止” | 结束处理只标记本次已开始的回复；拒绝提交保留草稿和另一标签真实状态。复测 409 时显示“正在听你说”，另一标签仍继续生成；取消后原文重试成功 |

代码：[共享历史恢复](../../shared/chat-recovery.ts)、[PC聊天](../../frontend/src/App.tsx)、[PC流式传输](../../frontend/src/api.ts)、[移动聊天](../../client/pages/chat/chat.uvue)。恢复流程只读取历史，不通过重发探测是否成功。

新增 **7 个**回归测试覆盖丢失 start、旧同文消息、并发拒绝、纯图片匹配、有界恢复、无法读取历史、PC 传输异常及 HTTP/取消语义。前端测试共 **56 通过、0 失败**；PC 类型检查及生产构建、移动 Web 生产构建均通过。首次测试发现 Node strip-types 不支持旧的构造参数属性写法，已改为普通属性，未放宽断言。

证据：[回归用例](../../client/tests/chat-recovery.test.ts)、[测试日志](evidence/web-exceptions-20261203/client-tests.log)、[PC构建](evidence/web-exceptions-20261203/frontend-build.log)、[移动Web构建](evidence/web-exceptions-20261203/mobile-web-build.log)。本批没有修改后端生产逻辑，也没有把仍运行的浏览器夹具计为后端测试套件通过。

## 真实模型样本检查

对已配置服务的聊天、强记忆聊天、向量和 TTS 诊断接口进行了 4 次调用，均返回成功。但是该服务仍使用仅返回 ok/latency 的旧诊断格式，不能根据它宣称实际正文、识别文字或音质通过。[诊断记录](evidence/web-exceptions-20261203/real-provider-diagnostics.json)

随后用当前后端适配器和真实生产提示词直接执行了 **8 个合成小样本**，全部通过；不连接正式数据库，不读取个人聊天/记忆。调用使用实际服务用量。

| 能力与模型 | 样本 | 结果 |
| --- | --- | --- |
| 强记忆 `deepseek-v4-1-flash-261017` | 无“请记住”的 fish 偏好、第三方引用、明确不保存、普通提醒、杭州状态修正、bash 资料遗忘，共6项意图 | remember / none / skip / none / update / forget 均符合预期 |
| 同上，自动记忆提取提示词 | “我不吃辣，只有周末有空跑步。” | 保留否定和周末条件，2条内容均指向原始用户来源ID |
| `doubao-embedding-vision-251215`，2048维 | 同义偏好与无关内容，共3条输入 | 相关余弦0.746，高于无关0.280；维度正确 |

这证明所列固定样本的输出符合断言，**不是完整准确率或质量基准**；也不替代真实模型的跨周期落库、修正、遗忘、防复活全链测试。原有 MEM/RAG 用例保留未完成步骤。语音 ASR、双向流式通话、真人音质和麦克风采集没有因 TTS 诊断成功而通过。

证据：[真实调用测试源码](../../backend/internal/companion/live_acceptance_test.go)、[8项结果](evidence/web-exceptions-20261203/live-model-samples.json)、[执行日志](evidence/web-exceptions-20261203/live-model-tests.log)。密钥只在子进程环境使用，临时设置文件已删除，报告不包含密钥。

## 部署与运行层检查

用户在本机终端实际执行镜像自检，返回 status=ok、uid=65532、CA=118、时区和临时目录均正常，**RT-10 改为通过**。这是用户提供的实际镜像执行证据，不写成由当前工具直接运行。[原始输出记录](evidence/web-exceptions-20261203/runtime-user-confirmation.json)

重建持久化与数据库中断恢复仍未执行。已准备[隔离运维验证脚本](../../scripts/verify_web_test_ops.py)：只允许固定 `partner-web-test` 项目，要求业务列表初始为空，创建自有标记记忆和临时称呼，重建现有镜像的应用容器，验证配置/模型表/记忆/会话保留；短暂停止测试数据库，检查私有接口503而非401，恢复后检查同会话仍有效；最后只删除自己创建的记忆并恢复称呼，保留容器运行。它不做新镜像构建，不删除卷，不覆盖正式配置，也不调用外部模型。

脚本的 4 个隔离/清理保护测试通过，全部使用假的 Docker/API；**运维脚本本身尚未对实际 Docker 执行**。因此 OPS-02、OPS-06 等不提前标通过，任务重启、旧版迁移、异机恢复和长期稳定性也仍未闭合。[保护测试](../../scripts/test_verify_web_test_ops.py)、[日志](evidence/web-exceptions-20261203/ops-script-tests.log)

在项目根目录可执行以下命令（Fish兼容）。第一条把本批前端修复构建进测试镜像；第二条只对隔离测试栈执行上述恢复验证，结果写入 `docs/testing/evidence/web-test-ops/results.json`。当前工具没有 Docker socket 权限，所以这一步需要本机终端执行，无需提供 sudo 密码。

**Bash / Zsh · Fish**

```sh
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml up -d --build
sudo python3 scripts/verify_web_test_ops.py
```

此脚本的成功结果也只覆盖列出的重建/断连子步骤，不自动补齐所有升级、通知恢复与压力测试。

## 清理与后续条件

本批测试对话和来源记忆已删除，原始空模型表及配置已恢复；临时浏览器标签、网关和合成模型服务已关闭。夹具 runner 以143退出，未执行 Go 清理回调，核对发现的两个残留 schema 已按本轮私有 manifest 精确删除并再次确认零残留；没有把该 runner 记作测试通过。实际测试容器保持健康运行，正式业务数据和配置未修改。[清理核对](evidence/web-exceptions-20261203/cleanup.json)

下一步仍可继续：执行上述 Docker 验证；在独立测试配置中接入可用流式 ASR/TTS，在真实 Chrome/Edge 上完成麦克风授权和收放音；使用较完整的固定样本进行模型质量评估。**本机回环 HTTP 支持录音，不需要安装 CA**；本批没有取得实际收音证据，不能据此说 PC 麦克风不支持。移动 Web 实时通话仍按产品决定关闭。完整条件见[未完成项说明](web-test-prerequisites.md)。

导图与详细用例已同步：[交互思维导图](test-cases-interactive.html)、[可导入XMind的FreeMind文件](test-cases.mm)、[详细用例](test-cases-detailed.md)、[结构化记录](test-cases.json)。
