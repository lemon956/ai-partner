# 原生 gRPC 模型框架验证 · 2026-12-10

## 问题与实现

原需求包含市场协议的可配置接入，此前没有 gRPC 执行器，不能用 HTTP JSON 映射或“后续扩展”代替实现。本轮新增 `generic.grpc`，按所配 FileDescriptorSet、服务方法和映射执行真正的 HTTP/2 / Protobuf 调用；源码驱动由 29 个增至 30 个，但整体协议补齐仍未完成。

支持单次请求/响应、服务端流、单消息客户端流半关闭，以及实时 ASR/TTS 双向流。消息类型、oneof 初始化/音频分支、Metadata、分项结果和结束状态均可按契约配置，不按运营商名称分支。通用 HTTP JSON 与 gRPC 复用相同能力结果校验，保留原有聊天、记忆和工具执行流程。

接入说明：[gRPC 模型配置](../grpc-models.md)；[YAML](../../config/grpc.example.yaml)；[示范 proto](../../config/grpc-inference.example.proto)。它们是自托管示范契约，不是任何云账号的授权或价格保证。

## 执行结果

| 检查 | 实际验证 |
| --- | --- |
| 原生协议 | 本机启动真实 Go gRPC HTTP/2 服务，使用动态 Protobuf 消息收发；没有用 JSON HTTP 模拟 gRPC |
| 三种完整/流式形态 | Unary、ServerStream、ClientStream 单消息后 CloseSend；原生响应内容及结束状态正确 |
| 九类能力接口样本 | 文字、图片理解、图片生成、上传音频转写、音频合成、向量、重排，以及实时 ASR/TTS 均执行对应处理器；图片及字节保留、向量数量/顺序及重排范围校验通过 |
| oneof 与结果批次 | 初始化配置和音频分别使用映射；一条原生响应含三项结果时依次返回 partial/final/final，前两项同 ID，下一句换新 ID，无结果丢失 |
| Metadata | 自定义 API Key Header 到 Metadata；OAuth 两次 RPC 共用一个已获取的 Bearer 令牌 |
| 结束与错误 | 先返回 partial 再返回 ResourceExhausted 仍失败；PermissionDenied 脱敏；提前结束、无音频、半采样尾部和音频后错误状态均不计成功 |
| 实时语音 | PCM 采样率转换、半采样跨消息拼接、增量文字、客户端半关闭、ASR/TTS 取消后服务端 RPC 结束；上游未完成HTTP/2握手时，调用方超时关闭底层连接，连接及初始化阶段另有10秒上限；不涉及真实麦克风 |
| 配置检查 | 无效描述符、缺失依赖、错误消息类型、不匹配流式方式在相应阶段拒绝；保存模型时检查方法形态 |
| 持久化 | 配置片段并入现有设置，三个兼容声明、四个操作及描述符经独立 PostgreSQL 写入/读取，保留已有聊天绑定和每操作路径 |
| 描述符工具 | 二进制描述符转 JSON 后按 Protobuf 对象比较一致；损坏输入返回非零；工具成功构建。没有安装/调用 protoc 编译器，示范二进制由官方 Protobuf 库构造 |
| 全部后端回归 | **212 个顶层通过、含子项 331 项通过、0 失败**；1 项 Caddy 外部程序校验因缺程序跳过 |
| 带独立数据库的针对性 race | **18 个顶层、含子项 33 项通过，0 失败/跳过**，未报告竞态；只覆盖本轮 gRPC 与相关鉴权，不等于所有项目测试都执行 race |
| Web | 管理后台 28、客户端 63 项测试通过；PC、后台、移动 Web 构建通过；后台为已有 JSON 编辑器增加 gRPC 配置说明，未做本轮浏览器手工验收 |
| Go | 主服务与描述符工具在 CGO_ENABLED=0 下构建通过；go vet 通过 |

测试在本机受控上游及独立 PostgreSQL/pgvector 完成，各测试清理自己的 schema；没有改正式模型目录或业务数据。Go 原始日志为 `.build/grpc-db-tests-20261210.jsonl` 与 `.build/grpc-race-db-tests-20261210.jsonl`，脱敏统计及源码哈希见[执行证据](evidence/grpc-protocol-20261210.json)。

最初未给 race 配置测试库时，描述符持久化被明确跳过；之后配置独立库重新执行，最终上述 race 结果无跳过，初次日志保留为 `.build/grpc-race-tests-20261210.jsonl`。完整后端的 Caddy 跳过不计通过。

## 尚未验证和未实现

- 本轮没有调用真实云端 gRPC 供应商，没有验证其专用 proto、真实语义、音质、性能、额度和授权。
- 本驱动尚无 mTLS、二进制 Metadata、服务账号 JWT 自动换取令牌；客户端流完整响应目前发送一个完整消息，不提供任意文件分块序列编辑器。
- 原生 gRPC 不代表 gRPC-Web、ConnectRPC、WebRTC。Gemini Live/Interactions、原生工具流、供应商回调和通用异步产物仍属于原任务的未完成项，见[审计](../protocol-coverage-audit-20261209.md)。
- 运行容器未重建。本轮源码与静态产物已更新，不代表现有实例已装载新驱动；模型目录不会自动改绑。

依赖下载曾遇到官方校验服务 TLS 超时，后改用镜像地址并保留官方校验签名，没有关闭 GOSUMDB。新增依赖锁定在 go.mod/go.sum；框架运行保持纯 Go 构建。

标准调用契约依据：[Go gRPC 官方教程](https://grpc.io/docs/languages/go/basics/)。本轮对“为什么未覆盖”的处理是补实际执行器及验收证据，而不是把缺项改为范围外或向用户再次索要接入许可。
