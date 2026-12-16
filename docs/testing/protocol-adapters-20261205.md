# 模型协议重构验证报告 · 2026-12-05

> 历史报告。2026-12-06 的可配置框架、URL 合同和数据库版本更新见[后续报告](protocol-framework-20261206.md)，本文保留当时实际行为。

本轮实现显式协议注册、调用流程、六种模型类型、按操作绑定和标准版异步录音。验证使用本机 Go、独立 PostgreSQL/pgvector 测试 schema、可控模拟供应商及 Chrome 合成后台页面。没有更改正式模型分配，没有调用真实收费模型，也不把模拟输出当作准确率或云端权限验证。

## 结果

| 检查 | 结果 |
| --- | --- |
| 后端完整测试，包含真实 PostgreSQL 集成测试 | 159 个顶层测试通过；含子测试共 235 条通过记录，0 失败，1 跳过 |
| Go vet | 通过 |
| 管理后台自动测试 | 22 通过，0 失败 |
| uni-app x 客户端自动测试 | 62 通过，0 失败 |
| 管理后台、PC Web、移动 Web 构建 | 均通过；移动 Web 使用 HBuilderX 5.34 编译器 |
| 浏览器现场检查 | 协议/参数编辑、操作保存、绑定、普通 Header、异步状态与格式选择通过；控制台无 error |

唯一跳过项为原有 `TestGatewayCaddyAcceptsAllGeneratedModes`，因本轮未设置 `PARTNER_TEST_CADDY_BIN`，未运行官方 Caddy 二进制校验；没有将其计作通过。本次没有修改网关生成逻辑。

原始自动化日志位于工作区 `.build/protocol-refactor-db-tests.jsonl`、`protocol-admin-tests.txt`、`protocol-client-tests.txt`，三份构建日志分别为 `protocol-admin-build.txt`、`protocol-frontend-build.txt`、`protocol-mobile-web-build.txt`。Go 统计包含父测试和子测试，不能与其他批次或业务用例数相加。

## 用例与对应结果

新用例 `PROTO-01～27` 已追加到[统一思维导图](test-cases-interactive.html)、[FreeMind 文件](test-cases.mm)及[详细用例](test-cases-detailed.md)，保留原有用例及历史状态。每例包含前置条件、数据、步骤、预期和本轮证据，以下为执行索引。

| ID | 验证点 | 实际结果 |
| --- | --- | --- |
| PROTO-01 | 已保存适配器迁移、重复迁移 | 原协议显式映射；再次迁移不改变配置，不根据域名或模型名猜协议 |
| PROTO-02 | 六种类型与参数隔离 | 不兼容的模型类型、能力与参数被拒绝；七个示例模型可以导入并往返保存 |
| PROTO-03 | 未知协议、版本、调用方式 | 保存校验拒绝不存在或不支持的组合 |
| PROTO-04 | 连接选择、鉴权、Header/Query | 操作使用所选连接；凭据 Header 与普通参数到达对应模拟接口；注入字段被拒绝 |
| PROTO-05 | 多个同能力操作与用途跟随 | 未明确选择时拒绝歧义；工具跟随聊天操作、摘要跟随记忆操作 |
| PROTO-06 | PostgreSQL / YAML 往返兼容 | 自定义路径、密钥引用、操作与绑定保留；导出不包含密钥值 |
| PROTO-07 | 向量协议与索引隔离 | 改变 embedding 协议会产生独立命名空间，避免复用旧向量 |
| PROTO-08 | Chat Completions | JSON 完整响应通过；原有 SSE、图文与错误处理回归通过 |
| PROTO-09 | Responses | JSON / 类型化 SSE、图文输入、文本与用量归一化通过 |
| PROTO-10 | Claude Messages | system/图片块、版本 Header、JSON / content-block SSE 与用量通过 |
| PROTO-11 | Gemini generateContent | 模型 action 路径、inlineData、JSON / SSE 与用量通过 |
| PROTO-12 | Ollama | 图片数组、JSON / NDJSON、结束标识与用量通过 |
| PROTO-13 | 错误事件、中断、取消 | 非法 JSON、缺少结束事件与失败事件不被报为成功；调用取消生效 |
| PROTO-14 | 标准录音提交线格式 | WAV / MP3 / OGG 格式、语言、资源、UUID 与提交/查询 Header 通过 |
| PROTO-15 | 任务去重 | 同配置和同录音复用任务，提交仅一次 |
| PROTO-16 | 任务恢复和排队状态 | 新 Provider 实例只凭数据库快照恢复；先排队后完成，远端 ID 不变 |
| PROTO-17 | 取消与延迟结果竞态 | 已取消任务不再推进；查询中的晚到成功结果也不能覆盖取消状态 |
| PROTO-18 | 失败/取消后的新尝试 | 取消后重新提交生成新本地任务，不被旧缓存永久阻断 |
| PROTO-19 | 临时故障与重复提交风险 | 提交 503 后先核对原 ID；查询 429 保留任务，恢复后完成，未重新提交 |
| PROTO-20 | 过期及暂存音频 | 超时任务结束；公开音频到期后 404；worker 删除过期媒体记录 |
| PROTO-21 | URL、上传参数与访问边界 | 拒绝本机/局域网/带凭据 URL 及 URL+文件混用；任务状态仍需登录 |
| PROTO-22 | 用量、密钥与诊断结果 | 快照不含密钥值；提交/查询不重复计量；异步诊断完成后保存能力检查结果 |
| PROTO-23 | 后台协议/参数动态表单 | 切到 Responses 后展示正确字段，完整响应和温度 0.4 保存成功 |
| PROTO-24 | 后台同能力操作与用途绑定 | 新建 chat-2，绑定后详情显示其 fixture-second-model 及对应协议，保存成功 |
| PROTO-25 | 服务连接普通 Header | 添加 X-Region=test-region，保存成功，鉴权配置保持清晰独立 |
| PROTO-26 | 后台异步任务界面 | 提交后显示等待，再显示完成；关闭抽屉后可用保存的任务 ID 查询结果 |
| PROTO-27 | URL 格式选择与页面异常 | MP3 选择明确显示，任务完成可见，Chrome 控制台无 error |

自动化实现见 `model_operations_test.go`、`model_tasks_test.go`、原有 `service_adapters_test.go`、`multimodal_test.go`、`voice_stream_test.go`、`model_diagnostics_test.go`，以及 `admin/tests/model-operations.test.ts`、`client/tests/model-tasks.test.ts`、`client/tests/media.test.ts`。任务恢复测试重新创建了 Provider，未把它描述为实际重启生产容器。

## 浏览器证据与边界

浏览器使用 `http://127.0.0.1:38627/admin/`，页面顶部明确标识合成验收环境。页面接口保存到 `.build/protocol-ui-state.json`，异步结果由本地夹具返回，未访问示例音频域名。数据库与供应商协议行为由独立集成测试验证，浏览器结果主要证明控件、状态、保存和显示逻辑。

![标准录音协议、显式音频格式和异步任务结果](protocol-adapters-admin-20261205.jpg)

本轮未执行真实供应商权限、余额、识别准确率、合成音质、端到端语音延迟、移动安装包和生产 Docker 构建验收。WebRTC、gRPC、回调协议、Bedrock 等未注册的扩展不计为已实现或已测试。浏览器文件选择器没有列为本轮新增通过项。

## 使用与部署

更新代码后需重建并重启服务，数据库启动迁移到版本 12。参见[协议说明](../model-protocols.md)与[配置示例](../../config/protocols.example.yaml)。原有密钥和模型绑定保留；本次实现不会自动把正式 STT 从极速版切换到标准版，也不会为云账号开通权限。

标准版识别要求可拉取的音频 URL。只测音频 URL 可直接使用后台任务入口；要上传本地录音，必须先配置本服务的公开 HTTPS 暂存根地址。仅局域网 HTTP 或局域网自签证书不提供这种云端可达性。
