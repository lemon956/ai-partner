# 实时会话、原生工具与任务回调测试 · 2026-12-10

本轮补齐 WebRTC、Gemini Live/Interactions、原生工具参数流/结果回送，以及多模态异步任务与签名回调。源码、配置、可选服务预设和后台入口同步更新；没有修改正式模型、密钥或用途，也没有部署到现有 Docker 实例。

## 最终结果

| 检查 | 结果 |
| --- | --- |
| Go完整回归 + 隔离PG | 228个顶层通过；含子测试384通过，0失败；1个Caddy检查跳过 |
| 新协议专项 race + 隔离PG | 16个顶层、含子测试53通过；0失败/跳过 |
| 管理端 | 29项测试通过；TypeScript与生产构建通过 |
| 客户端 | 63项测试通过；PC Web、uni-app x移动Web构建通过 |
| Go生产产物 | CGO=0静态链接编译与vet通过 |
| 导图专项 | CLOSE-01～12通过；CLOSE-13～14真实账号/外网待执行 |

完整回归跳过的是 `TestGatewayCaddyAcceptsAllGeneratedModes`：环境未提供外部Caddy程序，不把跳过计为通过。四个命令包没有测试文件，不计入测试用例数量。专项只计本地协议、独立数据库与构建范围，不代表267条产品用例全部重跑。

中间发生工具执行中断、数据库连接/迁移超时和临时目录配额不足；中间日志不计入最终通过。最终使用工作区 `GOTMPDIR` 完整重跑，保留原始日志与最终源码哈希。使用的数据库每例创建独立schema并自动清理，不对正式数据故障注入。

## 逐项闭环

| 用例 | 测试点 | 最终状态 |
| --- | --- |
| CLOSE-01 | 七种原生工具协议的完整响应与参数流 | 本地通过 |
| CLOSE-02 | 原生参数完整性与异常终止 | 本地通过 |
| CLOSE-03 | 原生工具的业务授权与实际结果回送 | 本地通过 |
| CLOSE-04 | Gemini Live 原生会话与取消恢复事件 | 本地通过 |
| CLOSE-05 | Interactions 图片、录音和语音输出独立配置 | 本地通过 |
| CLOSE-06 | WebRTC 真实 SDP、数据通道与加密音轨 | 本地通过 |
| CLOSE-07 | WebRTC 编码与原生工具边界 | 本地通过 |
| CLOSE-08 | 七种能力的持久化任务与输入保留 | 本地通过 |
| CLOSE-09 | 回调验签、早到关联、去重与终态 | 本地通过 |
| CLOSE-10 | 回调取消、超时及提交不确定性 | 本地通过 |
| CLOSE-11 | 配置文件、可选预设与数据库往返 | 本地通过 |
| CLOSE-12 | Web构建与客户端行为回归 | 本地通过 |
| CLOSE-13 | 真实供应商账号与音频质量验收 | 待执行：真实环境 |
| CLOSE-14 | 跨网络ICE与TURN部署验收 | 待执行：真实环境 |

每条例子的前置条件、数据、步骤、预期、实际结果及剩余工作见[详细用例](test-cases-detailed.md)和[可展开导图](test-cases-interactive.html)。测试名称、计数、日志和源码哈希见[结构化证据](evidence/protocol-closure-20261210.json)。

## 实现与修复要点

- 七种HTTP生成协议使用原生工具声明、调用ID、参数增量与结果回送；Claude/Gemini签名等上下文保留，截断与未声明调用拒绝执行。Chat与Ollama工具结果字段分别编码，Converse续轮保留工具声明。
- 工具规划显式开启原生模式，仍经过已有允许列表、写操作授权、追问和幂等执行器；结果回送失败不重复执行。
- Gemini Live等待setupComplete，支持PCM、字幕、轮次、打断、工具取消和显式恢复句柄；Interactions使用原生Step/SSE和独立多模态输出。
- WebRTC使用真实Pion对端验证SDP、ICE、DTLS/SRTP音轨和数据通道，协商PCMU并转换应用PCM；非模拟JSON握手。
- 七种能力任务保存不可变配置快照，恢复时复用远端ID；图片理解消息经过专用DTO保留图片。回调验签、时间窗口、去重、早到通知、取消、超时及终态保护均有隔离数据库证据。
- 注册版本14迁移，保留旧任务和旧版升级数据；服务预设数量断言同步更新，新增预设不自动激活用途。
- 后台可保存回调签名密钥，模型ID及实时配置有编辑入口；服务与回调分类的密钥保存/撤销分别取本分类引用，保留其他分类草稿。

## 复现与证据

- [完整Go原始日志](../../.build/protocol-closure-all-20261210.jsonl)、[专项race原始日志](../../.build/protocol-closure-race-20261210.jsonl)。
- [管理端测试](../../.build/protocol-closure-admin-tests-20261210.log)、[客户端测试](../../.build/protocol-closure-client-tests-20261210.log)及结构化证据中的三份构建日志。
- Go命令：`go -C backend test -buildvcs=false ./... -count=1`；需要独立的 `PARTNER_TEST_DATABASE_URL` 才会实际执行PG集成测试。
- 专项竞态：`go -C backend test -race -buildvcs=false ./internal/companion -run "^Test(NativeGeneration|NativeCollector|NativeTruncated|NativePlanner|GeminiLive|InteractionsMedia|WebRTC|ModelJob|ModelCallback|LiveToolsCallback)" -count=1`。
- 生产编译使用 `CGO_ENABLED=0`、`-buildvcs=false -trimpath -ldflags="-s -w"`，产物为 `.build/partner-protocol-closure`。

## 真实环境与部署边界

CLOSE-13需实际供应商账号、授权模型和可达的回调入口；CLOSE-14还需真实外网和可用TURN。音质、语义、延迟、额度与费用没有通过本地测试推断。这两项是实测待执行，不是缺少相应协议执行代码。浏览器新增管理表单未在本轮手工点击验收；构建、单元回归和后台配置持久化测试单独记录。

本机静态编译成功不等于已构建Docker镜像或更新运行服务。新增数据库迁移需要随新版后端启动执行；旧版应用不应接回版本14数据库。部署前按既有部署说明备份配置和数据库，并重新构建启动。

[配置说明](../live-tools-callbacks.md) · [可合并YAML示例](../../config/live-tools-callbacks.example.yaml) · [协议覆盖审计更新](../protocol-coverage-audit-20261209.md)
