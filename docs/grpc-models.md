# 可配置 gRPC 模型接入

`generic.grpc` 实现原生 HTTP/2 gRPC 和 Protobuf。服务名、方法、消息结构及字段映射均来自配置，不按域名或运营商推断。规范输入/输出与 [HTTP JSON 驱动](model-protocols.md#通用-json-与异步任务驱动)共用；网络上发送的是 Protobuf 二进制。

## 配置步骤

1. 获取目标服务 `.proto` 和全部依赖，生成 FileDescriptorSet。
2. 将其转换为 Protobuf JSON，填入 `wire.grpc.descriptor_set`。
3. 配置 `/包名.服务名/方法名` 路径及请求、响应或事件映射。
4. 建立服务连接、模型操作，测试后再绑定用途。

[YAML 示例](../config/grpc.example.yaml)与[对应 proto](../config/grpc-inference.example.proto)采用自托管示范契约，需合并到现有配置；不是云服务预设或可覆盖全部配置的独立部署文件。真实服务应替换描述符和方法。

以下命令可在 Fish 逐条运行。应用运行时不依赖 protoc：

```fish
protoc -I /你的/proto根目录 --include_imports --descriptor_set_out=/tmp/model.pb /你的/proto根目录/model.proto
go -C backend run -buildvcs=false ./cmd/partner-proto-descriptor --input /tmp/model.pb --output /tmp/model-descriptor.json
```

把 JSON 对象填入 `wire.grpc.descriptor_set`。工具及运行时均检查导入完整性，JSON 最大 512 KiB。后台在“协议兼容配置”选择 gRPC 驱动，于“请求、响应与事件兼容”编辑 JSON；操作保存时校验方法的流式类型。

## 地址、鉴权与结束

- `https://主机:443` 使用 TLS、系统受信任 CA 和 HTTP/2；`http://主机:50051` 使用 h2c。根地址不带路径前缀。容器回环地址指容器自身。
- Metadata 鉴权支持 none、bearer、header_api_key、oauth2_client_credentials。OAuth 复用后端令牌缓存；Query、JSON 正文及 HTTP 签名不能直接作为 Metadata。mTLS、服务账号 JWT 自动换取令牌尚未实现。
- `request_response` 支持单次请求/响应，也可对 client-streaming 方法发送一个完整消息后 CloseSend；未提供任意文件的多消息上传编辑器。
- `server_stream` 发送完整消息并结束发送，逐条读取响应，要求方法声明服务端流。
- `duplex_stream` 用于实时 ASR/TTS，要求方法同时声明客户端/服务端流。
- 原生 gRPC 状态和 trailers 决定完成，JSON 的 done 标记不能绕过最终错误。消息上限 32 MiB，音频仍受原有 20 MiB 限制。取消释放 RPC；没有响应或完整音频不能报告成功。

## 双向语音事件

规范发送事件为 `session.create`、`audio`、`text`、可选 `finish`。字段包括模型、parameters、media、text、voice_id、audio.data；音频 bytes 在 Protobuf JSON 中使用 Base64。每个事件提供空 text/audio.data 默认值。`finish_event: true` 会在文字结束时发送 finish，之后仍 CloseSend；默认仅关闭发送。

使用 oneof 的接口应配置 `grpc.outgoing_by_type`，为初始化、音频和文字分别选择 JSONTransform，避免同一消息填写多个 oneof 分支。例如：

```yaml
grpc:
  descriptor_set: # 实际完整的 FileDescriptorSet JSON 对象
  wait_ready: false
  outgoing_by_type:
    session.create:
      only_mapped: true
      set: {/streamingConfig: '{{parameters.extra.streaming_config}}'}
    audio:
      only_mapped: true
      copy: {/audioContent: /audio/data}
```

上面字段名仅演示语法，须按真实 proto 修改。没有专门映射时使用 `wire.outgoing_events`。`wait_ready: true` 等待映射为 `type: ready` 的确认，初始化最多 10 秒；服务没有确认事件时设为 false。

转写响应映射为 `type: speech/item/partial/final`、item_id、text。批量结果通过 `grpc.incoming_items` 指定数组 JSON Pointer，再逐项应用 incoming_events；每包最多 512 项。用 values 可将布尔定稿状态转换为 partial/final。缺少上游分句 ID 时可设置 `generate_item_ids: true`，后端为当前分句分配稳定 ID，final 后换新 ID。

合成响应映射为 audio.data 的 Base64 PCM16。源采样率和声道由 media 声明，输出转换为客户端要求的 24 kHz 单声道，处理跨消息的半采样。只有文字发送结束、收到完整音频及正常 RPC 结束才成功。

## 验证范围

已验证本机原生 gRPC HTTP/2、动态描述符、oneof、批量分句、Metadata、取消和数据库持久化；尚未调用真实云端供应商或验收其私有 proto、mTLS、音质和性能。[本轮报告](testing/grpc-protocol-20261210.md)区分这些范围。

gRPC-Web、ConnectRPC、WebRTC 不会因为新增原生 gRPC 而自动支持。四种标准 RPC 形态参见 [官方 Go gRPC 说明](https://grpc.io/docs/languages/go/basics/)，项目支持范围以上述实现为准。
