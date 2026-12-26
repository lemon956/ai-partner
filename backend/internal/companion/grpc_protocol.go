package companion

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

const grpcMessageLimit = 32 << 20

// 从描述文件构建运行时方法和消息定义，按配置定位请求、响应和流式方法。
func grpcDescriptors(raw json.RawMessage) (*protoregistry.Files, error) {
	if len(raw) == 0 || len(raw) > 512<<10 {
		return nil, ProviderError("gRPC 需要不超过 512 KiB 的 Protobuf JSON FileDescriptorSet")
	}
	var set descriptorpb.FileDescriptorSet
	if err := (protojson.UnmarshalOptions{RecursionLimit: 100}).Unmarshal(raw, &set); err != nil || len(set.File) == 0 || len(set.File) > 128 {
		return nil, ProviderError("gRPC descriptor_set 无效；须包含方法、消息及导入依赖的描述符")
	}
	files, err := protodesc.NewFiles(&set)
	if err != nil {
		return nil, ProviderError("gRPC 描述符引用或消息定义无效")
	}
	return files, nil
}

func grpcMethod(v Profile) (protoreflect.MethodDescriptor, string, error) {
	w := v.definition().Wire
	if w.GRPC == nil {
		return nil, "", ProviderError("请先建立 gRPC 兼容配置，填写 wire.grpc.descriptor_set 和 RPC 路径")
	}
	files, err := grpcDescriptors(w.GRPC.DescriptorSet)
	if err != nil {
		return nil, "", err
	}
	path := w.Path
	if path == "" {
		path = v.apiPath(v.resolvedOperation.Capability)
	}
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) != 2 || !strings.HasPrefix(path, "/") {
		return nil, "", ProviderError("gRPC 路径须为 /包名.服务名/方法名")
	}
	descriptor, err := files.FindDescriptorByName(protoreflect.FullName(parts[0] + "." + parts[1]))
	if err != nil {
		return nil, "", ProviderError("gRPC 路径未在所配描述符的服务方法中定义")
	}
	method, ok := descriptor.(protoreflect.MethodDescriptor)
	if !ok {
		return nil, "", ProviderError("gRPC 路径不是服务方法")
	}
	mode := v.resolvedOperation.Invocation
	if mode == "duplex_stream" && (!method.IsStreamingClient() || !method.IsStreamingServer()) || mode == "server_stream" && !method.IsStreamingServer() || mode == "request_response" && method.IsStreamingServer() {
		return nil, "", ProviderError("gRPC 描述符的流式类型与操作调用方式不一致")
	}
	return method, path, nil
}

func grpcAdapter() ProtocolAdapter {
	d := ProtocolDefinition{ID: "generic.grpc", Driver: "generic.grpc", Name: "多能力接入 · gRPC / Protobuf", Version: 1, Transport: "grpc", Framing: "http2 + protobuf", Capabilities: []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank", "stt_stream", "tts_stream"}, Invocations: []string{"request_response", "server_stream", "duplex_stream"}, CapabilityInvocations: map[string][]string{"chat": {"request_response", "server_stream"}, "vision": {"request_response", "server_stream"}, "image": {"request_response"}, "stt": {"request_response"}, "tts": {"request_response"}, "embedding": {"request_response"}, "rerank": {"request_response"}, "stt_stream": {"duplex_stream"}, "tts_stream": {"duplex_stream"}}, Paths: map[string]string{}, Description: "以 FileDescriptorSet 配置 RPC 方法和消息；JSON Pointer 映射后按描述符编码为 Protobuf。支持完整响应、服务端流和实时 ASR/TTS 双向流。不是 HTTP JSON 或 gRPC-Web。"}
	a := normalizedProtocolAdapter(d, genericGRPCCall)
	a.ASR = func(ctx context.Context, p *CompatibleProvider, v Profile, _ VoiceSettings) (ASRStream, error) {
		rpc, err := p.openGRPCStream(ctx, v)
		if err != nil {
			return nil, err
		}
		if err := rpc.initialize(ctx); err != nil {
			rpc.close()
			return nil, err
		}
		rate, channels := v.providerAudio(16000)
		return &grpcASR{rpc: rpc, audio: newProtocolPCM(16000, rate, 1, channels)}, nil
	}
	a.TTS = func(ctx context.Context, p *CompatibleProvider, v Profile) (SpeechStream, error) {
		rpc, err := p.openGRPCStream(ctx, v)
		if err != nil {
			return nil, err
		}
		if err := rpc.initialize(ctx); err != nil {
			rpc.close()
			return nil, err
		}
		return &grpcTTS{rpc: rpc}, nil
	}
	return a
}

// gRPC has native Metadata and trailers, not arbitrary HTTP request bodies or
// query authentication. Keep the supported mechanisms explicit.
// 根据连接与认证方式创建 gRPC 通道，调用完成后需释放底层连接。
func (p *CompatibleProvider) grpcConnection(ctx context.Context, v Profile, path string) (*grpc.ClientConn, context.Context, error) {
	u, err := url.Parse(v.BaseURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || strings.Trim(u.Path, "/") != "" {
		return nil, ctx, ProviderError("gRPC 连接使用无路径前缀的 HTTP(S) 地址；RPC 方法放在兼容配置路径中")
	}
	if v.auth != nil && !containsString([]string{"none", "bearer", "header_api_key", "oauth2_client_credentials"}, v.auth.Type) {
		return nil, ctx, ProviderError("当前 gRPC Metadata 鉴权支持 none、bearer、header_api_key、oauth2_client_credentials；HTTP 正文、Query 和签名鉴权不能直接当作 Metadata")
	}
	w := v.definition().Wire
	if len(v.connectionQuery) > 0 || len(w.Query) > 0 || w.Method != "" && w.Method != "POST" {
		return nil, ctx, ProviderError("gRPC 使用 POST 和 Metadata，不能配置 URL Query 或其他 HTTP 方法")
	}
	req, err := http.NewRequestWithContext(protocolContext(ctx, v), "POST", v.BaseURL+path, nil)
	if err != nil {
		return nil, ctx, ProviderError("gRPC 地址无效")
	}
	req.Header.Set("Content-Type", "application/grpc")
	p.authorize(req, v)
	if _, err := p.prepareProtocolRequest(req); err != nil {
		return nil, ctx, err
	}
	if req.URL.EscapedPath() != path || req.Method != "POST" || req.URL.RawQuery != "" {
		return nil, ctx, ProviderError("gRPC Metadata 映射不能改变已解析的 RPC 路径、方法或 Query")
	}
	md := metadata.MD{}
	for key, values := range req.Header {
		key = strings.ToLower(key)
		if containsString([]string{"content-type", "content-length", "connection", "host", "te", "user-agent"}, key) {
			continue
		}
		if !validHTTPHeaderName(key) || strings.HasPrefix(key, "grpc-") || strings.HasSuffix(key, "-bin") {
			return nil, ctx, ProviderError("gRPC 普通 Metadata 名称无效或使用了保留字段")
		}
		md[key] = append([]string{}, values...)
	}
	target := u.Host
	if u.Port() == "" {
		port := "443"
		if u.Scheme == "http" {
			port = "80"
		}
		target = net.JoinHostPort(u.Hostname(), port)
	}
	var transport credentials.TransportCredentials = insecure.NewCredentials()
	if u.Scheme == "https" {
		transport = credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: u.Hostname()})
	}
	conn, err := grpc.NewClient("dns:///"+target, grpc.WithTransportCredentials(transport), grpc.WithAuthority(u.Host), grpc.WithDisableRetry(), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(grpcMessageLimit), grpc.MaxCallSendMsgSize(grpcMessageLimit)))
	if err != nil {
		return nil, ctx, ProviderError("gRPC 连接初始化失败")
	}
	return conn, metadata.NewOutgoingContext(ctx, md), nil
}

func grpcFailure(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err == io.EOF {
		return io.EOF
	}
	return ProviderError(fmt.Sprintf("gRPC 调用未完成（%s），请检查方法、消息格式、权限、额度和服务状态", status.Code(err).String()))
}

func grpcInput(v Profile, bindings map[string]any, input map[string]any, transform JSONTransform, descriptor protoreflect.MessageDescriptor) (*dynamicpb.Message, error) {
	input["model_id"], input["resource_id"], input["parameters"], input["media"] = v.Model, v.resolvedOperation.Parameters.ResourceID, v.resolvedOperation.Parameters, v.resolvedOperation.Media
	raw, err := json.Marshal(input)
	if err != nil || len(raw) > grpcMessageLimit {
		return nil, ProviderError("gRPC 输入编码无效或超过大小预算")
	}
	raw, err = transformJSON(raw, transform, bindings)
	if err != nil {
		return nil, err
	}
	message := dynamicpb.NewMessage(descriptor)
	if err := (protojson.UnmarshalOptions{RecursionLimit: 100}).Unmarshal(raw, message); err != nil {
		return nil, ProviderError("映射后的请求不符合 gRPC 方法的 Protobuf 输入消息；请检查字段类型、枚举和 bytes 编码")
	}
	return message, nil
}

func grpcOutput(message *dynamicpb.Message, transform JSONTransform) (map[string]any, error) {
	raw, err := (protojson.MarshalOptions{EmitUnpopulated: true}).Marshal(message)
	if err != nil || len(raw) > grpcMessageLimit {
		return nil, ProviderError("gRPC 响应编码失败或超过大小预算")
	}
	raw, err = transformJSON(raw, transform, nil)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if json.Unmarshal(raw, &out) != nil {
		return nil, ProviderError("gRPC 响应映射没有产生 JSON 对象")
	}
	return out, nil
}

// 将业务参数映射为动态消息并调用选定方法，返回值再转换成通用响应结构。
func genericGRPCCall(ctx context.Context, p *CompatibleProvider, v Profile, input map[string]any, emit func(map[string]any) error) (resultErr error) {
	if v.resolvedOperation.Execution.TimeoutSeconds <= 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
	}
	meter := p.meter(ctx, v)
	defer func() { meter.err = resultErr; meter.finish() }()
	method, path, err := grpcMethod(v)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", v.BaseURL+path, nil)
	if err != nil {
		return ProviderError("gRPC 地址无效")
	}
	input["stream"] = v.resolvedOperation.Invocation == "server_stream"
	message, err := grpcInput(v, p.protocolBindings(v, req), input, v.definition().Wire.Request, method.Input())
	if err != nil {
		return err
	}
	conn, callContext, err := p.grpcConnection(ctx, v, path)
	if err != nil {
		return err
	}
	defer conn.Close()
	consume := func(response *dynamicpb.Message) error {
		out, err := grpcOutput(response, v.definition().Wire.Response)
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(out)
		meter.observe(raw)
		return emit(out)
	}
	if !method.IsStreamingClient() && !method.IsStreamingServer() {
		response := dynamicpb.NewMessage(method.Output())
		if err := conn.Invoke(callContext, path, message, response); err != nil {
			return grpcFailure(ctx, err)
		}
		return consume(response)
	}
	stream, err := conn.NewStream(callContext, &grpc.StreamDesc{ClientStreams: method.IsStreamingClient(), ServerStreams: method.IsStreamingServer()}, path)
	if err != nil {
		return grpcFailure(ctx, err)
	}
	if err := stream.SendMsg(message); err != nil && err != io.EOF {
		return grpcFailure(ctx, err)
	}
	if err := stream.CloseSend(); err != nil {
		return grpcFailure(ctx, err)
	}
	received := 0
	for {
		response := dynamicpb.NewMessage(method.Output())
		err := stream.RecvMsg(response)
		if err == io.EOF {
			if received == 0 {
				return ProviderError("gRPC 方法正常结束但没有返回响应消息")
			}
			return nil
		}
		if err != nil {
			return grpcFailure(ctx, err)
		}
		received++
		if err := consume(response); err != nil {
			return err
		}
	}
}

// 双向流需要同时维护发送、接收和关闭状态，任一方向失败都可能使整条会话结束。
type grpcDuplex struct {
	conn     *grpc.ClientConn
	stream   grpc.ClientStream
	method   protoreflect.MethodDescriptor
	v        Profile
	ctx      context.Context
	cancel   context.CancelFunc
	bindings map[string]any
	meter    *usageMeter
	once     sync.Once
	failed   atomic.Bool
	pending  []map[string]any
	startup  *time.Timer
}

func (p *CompatibleProvider) openGRPCStream(ctx context.Context, v Profile) (*grpcDuplex, error) {
	method, path, err := grpcMethod(v)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	startup := time.AfterFunc(10*time.Second, cancel)
	conn, callContext, err := p.grpcConnection(ctx, v, path)
	if err != nil {
		startup.Stop()
		cancel()
		return nil, err
	}
	stream, err := conn.NewStream(callContext, &grpc.StreamDesc{ClientStreams: true, ServerStreams: true}, path)
	if err != nil {
		failure := grpcFailure(ctx, err)
		startup.Stop()
		cancel()
		conn.Close()
		return nil, failure
	}
	req, _ := http.NewRequest("POST", v.BaseURL+path, nil)
	return &grpcDuplex{conn: conn, stream: stream, method: method, v: v, ctx: ctx, cancel: cancel, bindings: p.protocolBindings(v, req), meter: p.meter(ctx, v), startup: startup}, nil
}
func (g *grpcDuplex) send(ctx context.Context, event map[string]any) error {
	if _, ok := event["text"]; !ok {
		event["text"] = ""
	}
	if _, ok := event["audio"]; !ok {
		event["audio"] = map[string]any{"data": ""}
	}
	stop := context.AfterFunc(ctx, g.cancel)
	defer stop()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	wire := g.v.definition().Wire
	transform := wire.OutgoingEvents
	if kind, ok := event["type"].(string); ok {
		if selected, exists := wire.GRPC.OutgoingByType[kind]; exists {
			transform = selected
		}
	}
	message, err := grpcInput(g.v, g.bindings, event, transform, g.method.Input())
	if err != nil {
		return err
	}
	if err := g.stream.SendMsg(message); err != nil {
		return grpcFailure(ctx, err)
	}
	return nil
}
func (g *grpcDuplex) read(ctx context.Context) (map[string]any, error) {
	stop := context.AfterFunc(ctx, g.cancel)
	defer stop()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	for len(g.pending) == 0 {
		message := dynamicpb.NewMessage(g.method.Output())
		if err := g.stream.RecvMsg(message); err != nil {
			return nil, grpcFailure(ctx, err)
		}
		wire := g.v.definition().Wire
		if wire.GRPC.IncomingItems == "" {
			value, err := grpcOutput(message, wire.IncomingEvents)
			if err != nil {
				return nil, err
			}
			g.pending = []map[string]any{value}
			break
		}
		root, err := grpcOutput(message, JSONTransform{})
		if err != nil {
			return nil, err
		}
		value, ok := jsonPointer(root, wire.GRPC.IncomingItems)
		if !ok {
			return nil, ProviderError("gRPC 响应未包含配置的分项结果路径")
		}
		items, ok := value.([]any)
		if !ok || len(items) > 512 {
			return nil, ProviderError("gRPC 分项结果必须是最多 512 项的数组")
		}
		for _, item := range items {
			raw, _ := json.Marshal(item)
			mapped, err := transformJSON(raw, wire.IncomingEvents, nil)
			if err != nil {
				return nil, err
			}
			var event map[string]any
			if json.Unmarshal(mapped, &event) != nil {
				return nil, ProviderError("gRPC 分项事件映射未产生对象")
			}
			g.pending = append(g.pending, event)
		}
	}
	value := g.pending[0]
	g.pending[0] = nil
	g.pending = g.pending[1:]
	return value, nil
}

// 处理需要先发送配置帧的协议，后续音频分片无需重复携带完整初始化参数。
func (g *grpcDuplex) initialize(ctx context.Context) error {
	defer g.startup.Stop()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := g.send(ctx, map[string]any{"type": "session.create"}); err != nil {
		g.failed.Store(true)
		return err
	}
	if g.v.definition().Wire.GRPC.WaitReady {
		out, err := g.read(ctx)
		if err != nil {
			g.failed.Store(true)
			return err
		}
		if out["type"] != "ready" {
			g.failed.Store(true)
			return ProviderError("gRPC 语音会话未返回已映射的 ready 事件")
		}
	}
	if err := g.ctx.Err(); err != nil {
		g.failed.Store(true)
		return err
	}
	return nil
}
func (g *grpcDuplex) close() {
	g.once.Do(func() {
		g.startup.Stop()
		g.cancel()
		g.conn.Close()
		if g.failed.Load() {
			g.meter.err = ProviderError("gRPC 流未正常完成")
		}
		g.meter.finish()
	})
}

type grpcASR struct {
	rpc    *grpcDuplex
	audio  *protocolPCM
	mu     sync.Mutex
	bytes  atomic.Int64
	once   sync.Once
	itemID string
}

func (s *grpcASR) Send(ctx context.Context, pcm []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(pcm)%2 != 0 || len(pcm) > maxAudioBytes {
		return ProviderError("实时音频须为有效 PCM16")
	}
	converted, err := s.audio.convert(pcm)
	if err != nil {
		return err
	}
	s.bytes.Add(int64(len(pcm)))
	if len(converted) == 0 {
		return nil
	}
	if err := s.rpc.send(ctx, map[string]any{"type": "audio", "audio": map[string]any{"data": base64.StdEncoding.EncodeToString(converted)}}); err != nil {
		s.rpc.failed.Store(true)
		return err
	}
	return nil
}
func (s *grpcASR) Read(ctx context.Context) (ASREvent, error) {
	for {
		out, err := s.rpc.read(ctx)
		if err != nil {
			if err != io.EOF {
				s.rpc.failed.Store(true)
			}
			return ASREvent{}, err
		}
		kind, _ := out["type"].(string)
		if kind == "ready" {
			continue
		}
		if kind == "done" {
			continue
		} // Native trailers must still confirm RPC success.
		if !containsString([]string{"speech", "item", "partial", "final"}, kind) {
			s.rpc.failed.Store(true)
			return ASREvent{}, ProviderError("请将 gRPC 转写事件映射为 speech/item/partial/final")
		}
		id, _ := out["item_id"].(string)
		text, _ := out["text"].(string)
		if id == "" && s.rpc.v.definition().Wire.GRPC.GenerateItemIDs {
			if s.itemID == "" {
				s.itemID = identifier()
			}
			id = s.itemID
			if kind == "final" {
				s.itemID = ""
			}
		}
		if !validLength(text, 0, 12000) || id == "" {
			s.rpc.failed.Store(true)
			return ASREvent{}, ProviderError("gRPC 转写分句标识或正文无效")
		}
		return ASREvent{Type: kind, ItemID: id, Text: text}, nil
	}
}
func (s *grpcASR) Close() {
	s.once.Do(func() { s.rpc.meter.record.Units["audio_seconds"] = float64(s.bytes.Load()) / 32000; s.rpc.close() })
}

type grpcTTS struct{ rpc *grpcDuplex }

func (s *grpcTTS) Run(ctx context.Context, input <-chan string, emit func([]byte) error) (resultErr error) {
	g := s.rpc
	stop := context.AfterFunc(ctx, g.cancel)
	defer stop()
	work, cancel := context.WithCancel(ctx)
	sent, finishing := make(chan struct{}), make(chan struct{})
	characters := 0
	var writeErr error
	go func() {
		defer close(sent)
		for {
			select {
			case <-work.Done():
				writeErr = work.Err()
				return
			case text, open := <-input:
				if !open {
					if characters == 0 {
						writeErr = ProviderError("语音合成文本为空")
						g.cancel()
						return
					}
					close(finishing)
					if g.v.definition().Wire.GRPC.FinishEvent {
						writeErr = g.send(work, map[string]any{"type": "finish"})
					}
					if writeErr == nil {
						writeErr = g.stream.CloseSend()
					}
					if writeErr != nil {
						g.cancel()
					}
					return
				}
				if strings.TrimSpace(text) == "" {
					continue
				}
				characters += utf8.RuneCountInString(text)
				if characters > 20000 {
					writeErr = ProviderError("语音合成文本超过预算")
					g.cancel()
					return
				}
				if writeErr = g.send(work, map[string]any{"type": "text", "text": text, "voice_id": g.v.Voice}); writeErr != nil {
					g.cancel()
					return
				}
			}
		}
	}()
	defer func() {
		cancel()
		g.cancel()
		<-sent
		g.meter.record.Units["characters"] = float64(characters)
		if resultErr != nil {
			g.failed.Store(true)
		}
		g.close()
	}()
	emit, savePCM := meteredPCM(g.meter, emit)
	defer savePCM()
	rate, channels := g.v.providerAudio(24000)
	converter := newProtocolPCM(rate, 24000, channels, 1)
	received := 0
	var carry []byte
	done := false
	for {
		out, err := g.read(work)
		if err != nil {
			select {
			case <-sent:
				if writeErr != nil {
					return requestFailure(ctx, writeErr, "gRPC 合成输入发送失败")
				}
			default:
			}
			if err != io.EOF {
				return err
			}
			select {
			case <-finishing:
			case <-ctx.Done():
				return ctx.Err()
			default:
				return ProviderError("gRPC 合成提前结束，文字尚未提交完成")
			}
			<-sent
			if writeErr != nil {
				return requestFailure(ctx, writeErr, "gRPC 合成输入发送失败")
			}
			if received == 0 || len(carry) != 0 {
				return ProviderError("gRPC 合成没有返回完整 PCM 音频")
			}
			return nil
		}
		if out["type"] == "ready" {
			continue
		}
		if out["type"] == "done" {
			done = true
			continue
		}
		audio, ok := out["audio"].(map[string]any)
		encoded, _ := audio["data"].(string)
		if !ok || encoded == "" || done {
			return ProviderError("请将 gRPC 合成响应映射为 /audio/data 的 Base64 PCM；结束后不能继续返回音频")
		}
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return ProviderError("gRPC PCM 音频编码无效")
		}
		received += len(raw)
		if received > maxAudioBytes {
			return ProviderError("gRPC 合成音频超过大小预算")
		}
		data := append(carry, raw...)
		n := len(data) / (2 * channels) * (2 * channels)
		carry = append([]byte{}, data[n:]...)
		pcm, err := converter.convert(data[:n])
		if err != nil {
			return err
		}
		if len(pcm) > 0 {
			if err := emit(pcm); err != nil {
				return err
			}
		}
	}
}
