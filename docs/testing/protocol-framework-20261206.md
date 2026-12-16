# 可配置协议兼容框架验证 · 2026-12-06

原设计把一部分运营商默认资源、参数范围、音频限制和协议切换行为混入代码。本轮将它们拆为驱动与兼容声明，增加后台“协议兼容”页面和 YAML 配置。新增兼容方案不再要求修改 Go 中的运营商判断；全新传输或二进制编码仍需实现驱动。

本轮使用可控模拟上游、真实独立 PostgreSQL/pgvector schema 和 Chrome 合成后台。没有改变正式模型分配、真实密钥、云端权限或当前服务进程。本报告是框架专项，不表示整个用例导图再次全量验收。

## 自动化与构建

| 检查 | 实际结果 |
| --- | --- |
| Go 全量回归，含独立 PostgreSQL 集成测试 | 176 个顶层通过；含子测试共 253 条通过记录，0 失败，1 跳过 |
| 新增框架测试 | 17 个顶层测试均通过，包含实际本机 HTTP/WebSocket 请求和数据库恢复 |
| Go vet | 通过 |
| 后台单元测试 | 26 通过，0 失败 |
| uni-app x 客户端单元测试 | 62 通过，0 失败 |
| 管理后台 / PC Web / 移动 Web 构建 | 三份均通过，移动 Web 使用 HBuilderX 5.34 |
| Chrome 页面验收 | 创建兼容方案、下拉选择、动态字段、JSON 校验、参数保留及保存通过；控制台 error 列表为空 |

唯一跳过为原有 `TestGatewayCaddyAcceptsAllGeneratedModes`：未设置 `PARTNER_TEST_CADDY_BIN`。本轮未修改 Caddy 生成逻辑，不将此跳过计作通过。各级父子测试不能相加视为独立业务用例。

[脱敏 Go 执行记录](evidence/protocol-framework-20261206/go-results.json)仅保留测试名、结果与时间；同目录保存后台/客户端测试、三份构建及 vet 日志。工作区完整原始 Go 日志为 `.build/framework-db-tests-20261206.jsonl`。

## 用例与覆盖

新增 `FRAME-01～12` 已加入[交互思维导图](test-cases-interactive.html)、[FreeMind 文件](test-cases.mm)与[详细用例](test-cases-detailed.md)。现有用例与历史记录保留；`PROTO-21` 的 URL 合同按本轮要求调整为支持可配置内网 HTTP(S)，旧结论转入历史记录。

| 用例 | 已验证内容 |
| --- | --- |
| FRAME-01 | 未安装驱动/未实现流程拒绝；模板值不递归执行；URL 编码；映射次序稳定 |
| FRAME-02 | 声明自定义字段范围并校验；`fields: []` 移除提供商范围；自定义资源与温度/输出不被替换 |
| FRAME-03 | 私有路径、Header、Query、请求字段改名/删除及响应映射实际到达本机服务 |
| FRAME-04 | 不要求模型 ID 的通用 ASR；Query/正文鉴权；图片、音频、向量和重排响应；无模型 ID 的实际聊天、向量回填和 RAG |
| FRAME-05 | 通用 SSE 字段与结束标识映射；现有生成驱动异常和取消回归 |
| FRAME-06 | multipart 文件/普通字段改名，文件名和内容保留 |
| FRAME-07 | WebSocket 路径、鉴权、事件映射、48kHz 输入；PCM 分块与整块转换逐字节一致；无模型 ID/音色路径/鉴权的自托管 TTS |
| FRAME-08 | 服务端分配任务 ID，状态映射，完整兼容快照在新 Provider 中恢复；允许内网 HTTP 媒体 URL |
| FRAME-09 | 兼容声明与模型在 PG/YAML 往返；仍被引用的声明不能删除 |
| FRAME-10 | 兼容声明影响能力指纹；相同有效配置指纹一致，向量版本隔离与回填 |
| FRAME-11 | 真实管理 API 返回自定义兼容目录及 24 个驱动；新 YAML 示例可通过后端校验 |
| FRAME-12 | 后台创建、保存、选择、动态字段、参数保留、无效 JSON 阻止保存及表单同步 |

[逐例测试名称和结果](evidence/protocol-framework-20261206/case-evidence.json)。后台测试也验证了切换协议保留资源/路径/媒体/流程，以及兼容版本和明确确认的操作版本在保存时原子更新。

## 浏览器验证

页面为 `http://127.0.0.1:38628/admin/`，顶部标明合成验收环境；API 保存到独立夹具文件。真实管理 API 与 PG 存储由 Go 集成测试另行验证，浏览器夹具结果不冒充真实云模型调用。

实际创建 `operator.browser`，声明自定义字段、默认参数、Query 和请求映射；保存后从模型操作下拉选择。填写资源 `custom-resource-99` 和温度 `7.5`，切换到另一协议再切回，值保留。无效兼容 JSON 与模型参数 JSON 均禁用保存，修正后可以保存操作及路径 `/tenant/chat`。保存结果及观察见[浏览器记录](evidence/protocol-framework-20261206/browser-observations.json)。

![自定义兼容方案、动态表单及已保存参数](protocol-framework-model-20261206.jpg)

测试发现并修复：高级参数 JSON 未随上方字段刷新；音频重采样使用浮点位置时产生分块差异；向量指纹在未解析的旧配置与恢复后的配置间不一致。修复后对应页面与自动化复测通过。

## 配置与升级

参见[框架说明](../model-protocols.md)及[可直接参考的兼容 YAML](../../config/protocol-compatibilities.example.yaml)。数据库迁移到版本 13，新增兼容配置表；启动时自动迁移，需要按现有流程重建并重启服务。本轮没有替用户部署新镜像，也没有替换当前语音模型或资源。

可选的内置兼容声明位于 `backend/internal/companion/protocols/builtin.json`。除提供商驱动外，提供 `generic.http_json` 和 `generic.http_task`。字段映射、HTTP 方法/路径、Header/Query、multipart 名称、JSON 事件、默认值和表单范围可配置。原生 ASR 的错误解释规则也移至声明；该错误解释扩展目前不作为所有驱动的统一错误归一化器。

新传输/编码（例如 gRPC、WebRTC、Bedrock 二进制事件流）及供应商回调尚未实现，不可通过勾选能力使其生效。通用异步驱动目前覆盖 URL 转写，不把图片任务或其他后台任务列为已实现。未进行真实云服务权限/额度、准确率、音质、端到端通话延迟、移动安装包或生产 Docker 构建验收；火山 403 仍需运营商为实际所选资源授权。
