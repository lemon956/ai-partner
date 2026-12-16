package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

func grpcTestDescriptor(t *testing.T) json.RawMessage {
	t.Helper()
	field := func(name string, n int32, kind descriptorpb.FieldDescriptorProto_Type, repeated bool) *descriptorpb.FieldDescriptorProto {
		label := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL
		if repeated {
			label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED
		}
		return &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(n), Type: &kind, Label: &label}
	}
	method := func(name string, in, out bool) *descriptorpb.MethodDescriptorProto {
		return &descriptorpb.MethodDescriptorProto{Name: proto.String(name), InputType: proto.String(".test.models.Request"), OutputType: proto.String(".test.models.Response"), ClientStreaming: proto.Bool(in), ServerStreaming: proto.Bool(out)}
	}
	set := &descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{{Name: proto.String("test_models.proto"), Package: proto.String("test.models"), Syntax: proto.String("proto3"), MessageType: []*descriptorpb.DescriptorProto{
		{Name: proto.String("Request"), Field: []*descriptorpb.FieldDescriptorProto{field("kind", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("model", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("text", 3, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("audio", 4, descriptorpb.FieldDescriptorProto_TYPE_BYTES, false), field("inputs", 5, descriptorpb.FieldDescriptorProto_TYPE_STRING, true), field("query", 6, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("documents", 7, descriptorpb.FieldDescriptorProto_TYPE_STRING, true)}},
		{Name: proto.String("Response"), Field: []*descriptorpb.FieldDescriptorProto{field("kind", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("text", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("item_id", 3, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("audio", 4, descriptorpb.FieldDescriptorProto_TYPE_BYTES, false), field("mime", 5, descriptorpb.FieldDescriptorProto_TYPE_STRING, false), field("scores", 6, descriptorpb.FieldDescriptorProto_TYPE_FLOAT, true)}},
	}, Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("Inference"), Method: []*descriptorpb.MethodDescriptorProto{method("Unary", false, false), method("Stream", false, true), method("Upload", true, false), method("Recognize", true, true), method("Speak", true, true)}}}}}}
	raw, err := protojson.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func startGRPCUpstream(t *testing.T, unary func(context.Context, *dynamicpb.Message) (*dynamicpb.Message, error), stream func(string, grpc.ServerStream) error) (string, json.RawMessage) {
	return startGRPCDescriptorUpstream(t, grpcTestDescriptor(t), unary, stream)
}
func startGRPCDescriptorUpstream(t *testing.T, raw json.RawMessage, unary func(context.Context, *dynamicpb.Message) (*dynamicpb.Message, error), stream func(string, grpc.ServerStream) error) (string, json.RawMessage) {
	t.Helper()
	files, err := grpcDescriptors(raw)
	if err != nil {
		t.Fatal(err)
	}
	desc, err := files.FindDescriptorByName("test.models.Inference")
	if err != nil {
		t.Fatal(err)
	}
	service := desc.(protoreflect.ServiceDescriptor)
	definition := &grpc.ServiceDesc{ServiceName: "test.models.Inference", HandlerType: (*interface{})(nil)}
	for i := 0; i < service.Methods().Len(); i++ {
		method := service.Methods().Get(i)
		if method.IsStreamingClient() || method.IsStreamingServer() {
			name := string(method.Name())
			definition.Streams = append(definition.Streams, grpc.StreamDesc{StreamName: name, ClientStreams: method.IsStreamingClient(), ServerStreams: method.IsStreamingServer(), Handler: func(_ any, s grpc.ServerStream) error { return stream(name, s) }})
			continue
		}
		definition.Methods = append(definition.Methods, grpc.MethodDesc{MethodName: string(method.Name()), Handler: func(_ any, ctx context.Context, decode func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
			message := dynamicpb.NewMessage(method.Input())
			if err := decode(message); err != nil {
				return nil, err
			}
			return unary(ctx, message)
		}})
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	server.RegisterService(definition, struct{}{})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); listener.Close() })
	return "http://" + listener.Addr().String(), raw
}
func grpcTestMessage(t *testing.T, raw json.RawMessage, name string, values map[string]any) *dynamicpb.Message {
	t.Helper()
	files, err := grpcDescriptors(raw)
	if err != nil {
		t.Fatal(err)
	}
	d, err := files.FindDescriptorByName(protoreflect.FullName("test.models." + name))
	if err != nil {
		t.Fatal(err)
	}
	m := dynamicpb.NewMessage(d.(protoreflect.MessageDescriptor))
	if values == nil {
		values = map[string]any{}
	}
	value, _ := json.Marshal(values)
	if err := protojson.Unmarshal(value, m); err != nil {
		t.Fatal(err)
	}
	return m
}
func grpcString(m *dynamicpb.Message, field string) string {
	return m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(field))).String()
}
func grpcFixture(t *testing.T, address string, raw json.RawMessage, method, capability, mode string) Profile {
	t.Helper()
	w := WireCompatibility{GRPC: &GRPCCompatibility{DescriptorSet: raw}, Path: "/test.models.Inference/" + method, Request: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/model": "/model_id"}}, Response: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/text": "/text"}}}
	p := compatibleFixture(t, ProtocolCompatibility{ID: "test.grpc", Name: "typed RPC", Driver: "generic.grpc", Version: 1, Wire: w}, capability, mode, address)
	e := p.connections[p.EndpointID]
	e.Query = nil
	p.connections[p.EndpointID] = e
	return p
}

func TestGRPCUnaryServerStreamAndClientHalfClose(t *testing.T) {
	for _, method := range []string{"Unary", "Stream", "Upload"} {
		t.Run(method, func(t *testing.T) {
			raw := grpcTestDescriptor(t)
			check := func(ctx context.Context, m *dynamicpb.Message) {
				if grpcString(m, "model") != "explicit-model" {
					t.Error("mapped typed model lost")
				}
				md, _ := metadata.FromIncomingContext(ctx)
				if len(md.Get("x-model-key")) != 1 || md.Get("x-model-key")[0] != "synthetic-grpc-key" {
					t.Error("Metadata auth lost")
				}
			}
			response := func(text string) *dynamicpb.Message {
				return grpcTestMessage(t, raw, "Response", map[string]any{"text": text})
			}
			address, _ := startGRPCUpstream(t, func(ctx context.Context, m *dynamicpb.Message) (*dynamicpb.Message, error) {
				check(ctx, m)
				return response("完整结果"), nil
			}, func(name string, s grpc.ServerStream) error {
				input := grpcTestMessage(t, raw, "Request", nil)
				if err := s.RecvMsg(input); err != nil {
					return err
				}
				check(s.Context(), input)
				if err := s.RecvMsg(grpcTestMessage(t, raw, "Request", nil)); err != io.EOF {
					t.Error("client failed to half close")
				}
				if name == "Upload" {
					return s.SendMsg(response("完整结果"))
				}
				if err := s.SendMsg(response("完整")); err != nil {
					return err
				}
				return s.SendMsg(response("结果"))
			})
			mode := "request_response"
			if method == "Stream" {
				mode = "server_stream"
			}
			profile := grpcFixture(t, address, raw, method, "chat", mode)
			provider := NewCompatibleProvider()
			provider.ResolveSecret = func(string) string { return "synthetic-grpc-key" }
			var result strings.Builder
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			err := provider.Stream(ctx, profile, []ModelMessage{{Role: "user", Content: "test"}}, func(text string) error { result.WriteString(text); return nil })
			if err != nil || result.String() != "完整结果" {
				t.Fatal(result.String(), err)
			}
		})
	}
}

func TestGRPCTypedAudioUploadSpeechAndRerank(t *testing.T) {
	for _, capability := range []string{"stt", "tts", "rerank"} {
		t.Run(capability, func(t *testing.T) {
			raw := grpcTestDescriptor(t)
			audio := []byte{0, 1, 2, 3}
			address, _ := startGRPCUpstream(t, func(ctx context.Context, m *dynamicpb.Message) (*dynamicpb.Message, error) {
				values := map[string]any{}
				switch capability {
				case "stt":
					if !bytes.Equal(m.Get(m.Descriptor().Fields().ByName("audio")).Bytes(), audio) {
						t.Error("protobuf bytes input changed")
					}
					values["text"] = "音频转写"
				case "tts":
					if grpcString(m, "text") != "文字合成" {
						t.Error("text input changed")
					}
					values["audio"] = base64.StdEncoding.EncodeToString(audio)
					values["mime"] = "audio/pcm"
				case "rerank":
					if m.Get(m.Descriptor().Fields().ByName("documents")).List().Len() != 2 || grpcString(m, "query") != "查询" {
						t.Error("document inputs changed")
					}
					values["scores"] = []float64{.1, .9}
				}
				return grpcTestMessage(t, raw, "Response", values), nil
			}, nil)
			profile := grpcFixture(t, address, raw, "Unary", capability, "request_response")
			adapter := profile.adapters["test.grpc"]
			w := adapter.Definition.Wire
			if capability == "stt" {
				w.Request.Copy["/audio"] = "/audio/data"
			} else if capability == "tts" {
				w.Request.Copy["/text"] = "/text"
				w.Response.Copy = map[string]string{"/audio/data": "/audio", "/audio/content_type": "/mime"}
			} else {
				w.Request.Copy["/query"] = "/query"
				w.Request.Copy["/documents"] = "/documents"
				w.Response.Copy = map[string]string{"/scores": "/scores"}
			}
			adapter.Definition.Wire = w
			profile.adapters["test.grpc"] = adapter
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			p := NewCompatibleProvider()
			switch capability {
			case "stt":
				text, err := p.Transcribe(ctx, profile, audio, "test.pcm")
				if err != nil || text != "音频转写" {
					t.Fatal(text, err)
				}
			case "tts":
				data, mime, err := p.Synthesize(ctx, profile, "文字合成")
				if err != nil || !bytes.Equal(data, audio) || mime != "audio/pcm" {
					t.Fatal(mime, err)
				}
			case "rerank":
				scores, err := p.Rerank(ctx, profile, "查询", []string{"一", "二"})
				if err != nil || len(scores) != 2 || scores[0] < .09 || scores[1] < .89 {
					t.Fatal(scores, err)
				}
			}
		})
	}
}

func TestGRPCImageVisionAndEmbeddingUseTypedProtobuf(t *testing.T) {
	for _, capability := range []string{"image", "vision", "embedding"} {
		t.Run(capability, func(t *testing.T) {
			var set descriptorpb.FileDescriptorSet
			if protojson.Unmarshal(grpcTestDescriptor(t), &set) != nil {
				t.Fatal("fixture descriptor invalid")
			}
			str := descriptorpb.FieldDescriptorProto_TYPE_STRING
			message := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
			floating := descriptorpb.FieldDescriptorProto_TYPE_FLOAT
			repeated := descriptorpb.FieldDescriptorProto_LABEL_REPEATED
			set.File[0].MessageType[0].Field = append(set.File[0].MessageType[0].Field, &descriptorpb.FieldDescriptorProto{Name: proto.String("image_url"), Number: proto.Int32(8), Type: &str})
			set.File[0].MessageType = append(set.File[0].MessageType, &descriptorpb.DescriptorProto{Name: proto.String("Vector"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("values"), Number: proto.Int32(1), Type: &floating, Label: &repeated}}}, &descriptorpb.DescriptorProto{Name: proto.String("Picture"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("name"), Number: proto.Int32(1), Type: &str}, {Name: proto.String("content_type"), Number: proto.Int32(2), Type: &str}, {Name: proto.String("data"), Number: proto.Int32(3), Type: &str}}})
			set.File[0].MessageType[1].Field = append(set.File[0].MessageType[1].Field, &descriptorpb.FieldDescriptorProto{Name: proto.String("vectors"), Number: proto.Int32(7), Type: &message, TypeName: proto.String(".test.models.Vector"), Label: &repeated}, &descriptorpb.FieldDescriptorProto{Name: proto.String("pictures"), Number: proto.Int32(8), Type: &message, TypeName: proto.String(".test.models.Picture"), Label: &repeated})
			raw, err := protojson.Marshal(&set)
			if err != nil {
				t.Fatal(err)
			}
			// The service method names are unchanged; request/response descriptors are
			// supplied independently by the model compatibility configuration.
			address, _ := startGRPCDescriptorUpstream(t, raw, func(_ context.Context, input *dynamicpb.Message) (*dynamicpb.Message, error) {
				values := map[string]any{}
				switch capability {
				case "vision":
					if !strings.HasPrefix(grpcString(input, "image_url"), "data:image/png;base64,") {
						t.Error("vision image URL lost")
					}
					values["text"] = "图片理解"
				case "image":
					values["pictures"] = []map[string]any{{"name": "test.png", "contentType": "image/png", "data": testPixel}}
				case "embedding":
					if input.Get(input.Descriptor().Fields().ByName("inputs")).List().Len() != 2 {
						t.Error("embedding input order lost")
					}
					values["vectors"] = []map[string]any{{"values": []float64{.1, .2}}, {"values": []float64{.3, .4}}}
				}
				return grpcTestMessage(t, raw, "Response", values), nil
			}, nil)
			profile := grpcFixture(t, address, raw, "Unary", capability, "request_response")
			a := profile.adapters["test.grpc"]
			w := a.Definition.Wire
			switch capability {
			case "vision":
				w.Request.Copy["/imageUrl"] = "/messages/0/content/1/image_url/url"
			case "image":
				w.Request.Copy["/text"] = "/text"
				w.Response.Copy = map[string]string{"/images/0/name": "/pictures/0/name", "/images/0/content_type": "/pictures/0/contentType", "/images/0/data": "/pictures/0/data"}
			case "embedding":
				w.Request.Copy["/inputs"] = "/inputs"
				w.Response.Copy = map[string]string{"/vectors": "/vectors/*/values"}
			}
			a.Definition.Wire = w
			profile.adapters["test.grpc"] = a
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			p := NewCompatibleProvider()
			switch capability {
			case "vision":
				var text strings.Builder
				err := p.StreamMultimodal(ctx, profile, []ModelMessage{{Role: "user", Content: "看图", Images: []ImageInput{{ContentType: "image/png", Data: testPixel}}}}, func(d ProviderDelta) error { text.WriteString(d.Text); return nil })
				if err != nil || text.String() != "图片理解" {
					t.Fatal(text.String(), err)
				}
			case "image":
				images, err := p.GenerateImages(ctx, profile, "生成图片", nil)
				if err != nil || len(images) != 1 || images[0].Data != testPixel {
					t.Fatal(images, err)
				}
			case "embedding":
				batch, err := p.Embed(ctx, profile, []string{"一", "二"})
				if err != nil || len(batch.Vectors) != 2 || batch.Dimensions != 2 || batch.Vectors[1][0] < .29 || batch.Vectors[1][0] > .31 {
					t.Fatal(batch, err)
				}
			}
		})
	}
}

func TestGRPCStatusTrailersNotJSONMarkersDetermineSuccess(t *testing.T) {
	raw := grpcTestDescriptor(t)
	address, _ := startGRPCUpstream(t, func(context.Context, *dynamicpb.Message) (*dynamicpb.Message, error) {
		return nil, status.Error(codes.PermissionDenied, "private-upstream-secret")
	}, func(name string, s grpc.ServerStream) error {
		if err := s.RecvMsg(grpcTestMessage(t, raw, "Request", nil)); err != nil {
			return err
		}
		if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"text": "partial"})); err != nil {
			return err
		}
		return status.Error(codes.ResourceExhausted, "private-upstream-secret")
	})
	for _, method := range []string{"Unary", "Stream"} {
		mode := "request_response"
		if method == "Stream" {
			mode = "server_stream"
		}
		var text strings.Builder
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := NewCompatibleProvider().Stream(ctx, grpcFixture(t, address, raw, method, "chat", mode), nil, func(v string) error { text.WriteString(v); return nil })
		cancel()
		code := "PermissionDenied"
		if method == "Stream" {
			code = "ResourceExhausted"
			if text.String() != "partial" {
				t.Error("stream result was never received")
			}
		}
		if err == nil || !strings.Contains(err.Error(), code) || strings.Contains(err.Error(), "private-upstream-secret") {
			t.Fatal("accepted failed trailers or leaked upstream error", err)
		}
	}
}

func grpcVoiceFixture(t *testing.T, address string, raw json.RawMessage, method, capability string) Profile {
	p := grpcFixture(t, address, raw, method, capability, "duplex_stream")
	a := p.adapters["test.grpc"]
	w := a.Definition.Wire
	w.GRPC.WaitReady = true
	w.OutgoingEvents = JSONTransform{OnlyMapped: true, Copy: map[string]string{"/kind": "/type"}, Set: map[string]any{"/model": "{{model_id}}"}}
	w.IncomingEvents = JSONTransform{OnlyMapped: true, Copy: map[string]string{"/type": "/kind", "/item_id": "/itemId", "/text": "/text", "/audio/data": "/audio"}}
	// Copy requires source fields; set text/audio defaults in each normalized event.
	w.OutgoingEvents.Set["/text"] = "{{parameters.extra.input_text}}"
	w.OutgoingEvents.Set["/audio"] = ""
	a.Definition.Wire = w
	p.adapters["test.grpc"] = a
	op := p.Operations["selected"]
	op.Media = MediaOptions{SampleRate: 24000, Channels: 1, Encoding: "pcm_s16le"}
	op.Parameters.Extra = map[string]any{"input_text": ""}
	p.Operations["selected"] = op
	return p
}

func TestGRPCDuplexRecognitionAndSynthesis(t *testing.T) {
	raw := grpcTestDescriptor(t)
	var sentAudio atomic.Int64
	address, _ := startGRPCUpstream(t, nil, func(method string, s grpc.ServerStream) error {
		request := func() *dynamicpb.Message { return grpcTestMessage(t, raw, "Request", nil) }
		initial := request()
		if err := s.RecvMsg(initial); err != nil {
			return err
		}
		if grpcString(initial, "kind") != "session.create" {
			t.Error("missing initialization")
		}
		if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"kind": "ready"})); err != nil {
			return err
		}
		if method == "Recognize" {
			audio := request()
			if err := s.RecvMsg(audio); err != nil {
				return err
			}
			sentAudio.Store(int64(len(audio.Get(audio.Descriptor().Fields().ByName("audio")).Bytes())))
			for _, v := range []map[string]any{{"kind": "partial", "itemId": "one", "text": "临时"}, {"kind": "final", "itemId": "one", "text": "定稿"}} {
				if err := s.SendMsg(grpcTestMessage(t, raw, "Response", v)); err != nil {
					return err
				}
			}
			<-s.Context().Done()
			return s.Context().Err()
		}
		var text strings.Builder
		for {
			m := request()
			err := s.RecvMsg(m)
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if grpcString(m, "kind") != "text" {
				t.Error("unexpected text event")
			}
			text.WriteString(grpcString(m, "text"))
		}
		if text.String() != "第一句第二句" {
			t.Error("incremental text lost")
		}
		for _, data := range [][]byte{{1, 0, 2}, {0, 3, 0}} {
			if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"kind": "audio", "audio": base64.StdEncoding.EncodeToString(data)})); err != nil {
				return err
			}
		}
		return nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	p := NewCompatibleProvider()
	profile := grpcVoiceFixture(t, address, raw, "Recognize", "stt_stream")
	// Optional text/audio fields are present in every normalized voice event.
	a := profile.adapters["test.grpc"]
	a.Definition.Wire.OutgoingEvents.Copy["/audio"] = "/audio/data"
	delete(a.Definition.Wire.OutgoingEvents.Set, "/audio")
	profile.adapters["test.grpc"] = a
	asr, err := p.OpenASR(ctx, profile, DefaultVoiceSettings())
	if err != nil {
		t.Fatal(err)
	}
	if err := asr.Send(ctx, make([]byte, 1280)); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"partial", "final"} {
		event, err := asr.Read(ctx)
		if err != nil || event.Type != kind || event.ItemID != "one" {
			t.Fatal(event, err)
		}
	}
	asr.Close()
	asr.Close()
	if sentAudio.Load() <= 1280 {
		t.Fatal("PCM was not converted to configured rate")
	}
	profile = grpcVoiceFixture(t, address, raw, "Speak", "tts_stream")
	a = profile.adapters["test.grpc"]
	a.Definition.Wire.OutgoingEvents.Copy["/text"] = "/text"
	delete(a.Definition.Wire.OutgoingEvents.Set, "/text")
	profile.adapters["test.grpc"] = a
	tts, err := p.OpenTTS(ctx, profile)
	if err != nil {
		t.Fatal(err)
	}
	texts := make(chan string, 2)
	texts <- "第一句"
	texts <- "第二句"
	close(texts)
	var audio []byte
	err = tts.Run(ctx, texts, func(raw []byte) error {
		if len(raw)%2 != 0 {
			t.Error("unaligned PCM")
		}
		audio = append(audio, raw...)
		return nil
	})
	if err != nil || !bytes.Equal(audio, []byte{1, 0, 2, 0, 3, 0}) {
		t.Fatal(audio, err)
	}
}

func TestGRPCConfigurationRejectsDescriptorModeAndTypedFieldErrors(t *testing.T) {
	raw := grpcTestDescriptor(t)
	if _, err := grpcDescriptors([]byte(`{"file":[{"name":"bad.proto","dependency":["absent.proto"]}]}`)); err == nil {
		t.Fatal("missing imports accepted")
	}
	if _, err := grpcDescriptors([]byte(`"not a descriptor"`)); err == nil {
		t.Fatal("invalid descriptor accepted")
	}
	profile := grpcFixture(t, "http://127.0.0.1:1", raw, "Unary", "chat", "server_stream")
	if validateOperation("selected", profile.Operations["selected"], profile) == nil {
		t.Fatal("invalid RPC streaming type accepted on save")
	}
	if _, _, err := grpcMethod(mustGRPCOperation(t, profile, "chat")); err == nil {
		t.Fatal("unary advertised as server stream")
	}
	profile = grpcFixture(t, "http://127.0.0.1:1", raw, "Unary", "chat", "request_response")
	resolved := mustGRPCOperation(t, profile, "chat")
	method, _, _ := grpcMethod(resolved)
	if _, err := grpcInput(resolved, nil, map[string]any{"text": 123}, JSONTransform{OnlyMapped: true, Copy: map[string]string{"/text": "/text"}}, method.Input()); err == nil {
		t.Fatal("wrong protobuf field type accepted")
	}
	resolved.auth = &EndpointAuth{Type: "body_api_key", SecretRef: "PARTNER_MODEL_UNUSED", Name: "/key"}
	if _, _, err := NewCompatibleProvider().grpcConnection(context.Background(), resolved, "/test.models.Inference/Unary"); err == nil {
		t.Fatal("body auth advertised as native Metadata")
	}
}

func TestGRPCDuplexCancellationReleasesUpstream(t *testing.T) {
	for _, capability := range []string{"stt_stream", "tts_stream"} {
		t.Run(capability, func(t *testing.T) {
			raw := grpcTestDescriptor(t)
			closed := make(chan struct{})
			address, _ := startGRPCUpstream(t, nil, func(_ string, s grpc.ServerStream) error {
				defer close(closed)
				if err := s.RecvMsg(grpcTestMessage(t, raw, "Request", nil)); err != nil {
					return err
				}
				if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"kind": "ready"})); err != nil {
					return err
				}
				<-s.Context().Done()
				return s.Context().Err()
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p := NewCompatibleProvider()
			method := "Recognize"
			if capability == "tts_stream" {
				method = "Speak"
			}
			profile := grpcVoiceFixture(t, address, raw, method, capability)
			if capability == "stt_stream" {
				stream, err := p.OpenASR(ctx, profile, DefaultVoiceSettings())
				if err != nil {
					t.Fatal(err)
				}
				cancel()
				_, err = stream.Read(context.Background())
				stream.Close()
				if err == nil {
					t.Fatal("canceled ASR succeeded")
				}
			} else {
				stream, err := p.OpenTTS(ctx, profile)
				if err != nil {
					t.Fatal(err)
				}
				cancel()
				if err := stream.Run(ctx, make(chan string), func([]byte) error { return nil }); err == nil {
					t.Fatal("canceled TTS succeeded")
				}
			}
			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("cancel left the RPC open")
			}
		})
	}
}

func TestGRPCStartupCancellationClosesUnreadyTransport(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = io.Copy(io.Discard, conn)
	}()
	profile := grpcVoiceFixture(t, "http://"+listener.Addr().String(), grpcTestDescriptor(t), "Recognize", "stt_stream")
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	stream, err := NewCompatibleProvider().OpenASR(ctx, profile, DefaultVoiceSettings())
	if stream != nil {
		stream.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("unready transport did not honor caller deadline", err)
	}
	listener.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("canceled startup left the transport open")
	}
}

func TestGRPCOAuthMetadataUsesCachedBearer(t *testing.T) {
	var issued atomic.Int32
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		issued.Add(1)
		writeJSON(w, 200, map[string]any{"access_token": "grpc-test-access-token", "token_type": "Bearer", "expires_in": 120})
	}))
	defer issuer.Close()
	raw := grpcTestDescriptor(t)
	address, _ := startGRPCUpstream(t, func(ctx context.Context, _ *dynamicpb.Message) (*dynamicpb.Message, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		if len(md.Get("authorization")) != 1 || md.Get("authorization")[0] != "Bearer grpc-test-access-token" {
			t.Error("OAuth access token missing from Metadata")
		}
		return grpcTestMessage(t, raw, "Response", map[string]any{"text": "ok"}), nil
	}, nil)
	profile := grpcFixture(t, address, raw, "Unary", "chat", "request_response")
	e := profile.connections[profile.EndpointID]
	e.Auth = &EndpointAuth{Type: "oauth2_client_credentials", TokenURL: issuer.URL, ClientIDRef: "PARTNER_MODEL_GRPC_CLIENT", SecretRef: "PARTNER_MODEL_GRPC_SECRET"}
	profile.connections[profile.EndpointID] = e
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "synthetic-client-credential" }
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for i := 0; i < 2; i++ {
		if err := p.Stream(ctx, profile, nil, func(string) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if issued.Load() != 1 {
		t.Fatal("RPC calls did not share OAuth cache", issued.Load())
	}
}

func TestGRPCOneofSetupAudioAndBatchedTranscriptionResults(t *testing.T) {
	var set descriptorpb.FileDescriptorSet
	if err := protojson.Unmarshal(grpcTestDescriptor(t), &set); err != nil {
		t.Fatal(err)
	}
	request := set.File[0].MessageType[0]
	request.OneofDecl = []*descriptorpb.OneofDescriptorProto{{Name: proto.String("payload")}}
	for _, field := range request.Field {
		if field.GetName() == "model" || field.GetName() == "text" || field.GetName() == "audio" {
			field.OneofIndex = proto.Int32(0)
		}
	}
	str := descriptorpb.FieldDescriptorProto_TYPE_STRING
	boolean := descriptorpb.FieldDescriptorProto_TYPE_BOOL
	message := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
	repeated := descriptorpb.FieldDescriptorProto_LABEL_REPEATED
	set.File[0].MessageType = append(set.File[0].MessageType, &descriptorpb.DescriptorProto{Name: proto.String("Result"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("text"), Number: proto.Int32(1), Type: &str}, {Name: proto.String("is_final"), Number: proto.Int32(2), Type: &boolean}}})
	set.File[0].MessageType[1].Field = append(set.File[0].MessageType[1].Field, &descriptorpb.FieldDescriptorProto{Name: proto.String("results"), Number: proto.Int32(7), Type: &message, TypeName: proto.String(".test.models.Result"), Label: &repeated})
	raw, err := protojson.Marshal(&set)
	if err != nil {
		t.Fatal(err)
	}
	address, _ := startGRPCDescriptorUpstream(t, raw, nil, func(_ string, s grpc.ServerStream) error {
		for _, want := range []protoreflect.Name{"model", "audio"} {
			input := grpcTestMessage(t, raw, "Request", nil)
			if err := s.RecvMsg(input); err != nil {
				return err
			}
			oneof := input.Descriptor().Oneofs().Get(0)
			selected := input.WhichOneof(oneof)
			if selected == nil || selected.Name() != want {
				t.Error("initial/audio oneof mapping incorrect")
			}
		}
		if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"results": []map[string]any{{"text": "片段", "isFinal": false}, {"text": "完整", "isFinal": true}, {"text": "第二句", "isFinal": true}}})); err != nil {
			return err
		}
		<-s.Context().Done()
		return s.Context().Err()
	})
	profile := grpcVoiceFixture(t, address, raw, "Recognize", "stt_stream")
	a := profile.adapters["test.grpc"]
	w := a.Definition.Wire
	w.GRPC = &GRPCCompatibility{DescriptorSet: raw, IncomingItems: "/results", GenerateItemIDs: true, OutgoingByType: map[string]JSONTransform{
		"session.create": {OnlyMapped: true, Set: map[string]any{"/model": "{{model_id}}"}},
		"audio":          {OnlyMapped: true, Copy: map[string]string{"/audio": "/audio/data"}},
	}}
	w.IncomingEvents = JSONTransform{OnlyMapped: true, Copy: map[string]string{"/type": "/isFinal", "/text": "/text"}, Values: map[string]map[string]any{"/type": {"true": "final", "false": "partial"}}}
	a.Definition.Wire = w
	profile.adapters["test.grpc"] = a
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	stream, err := NewCompatibleProvider().OpenASR(ctx, profile, DefaultVoiceSettings())
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if err := stream.Send(ctx, make([]byte, 1280)); err != nil {
		t.Fatal(err)
	}
	var events []ASREvent
	for i := 0; i < 3; i++ {
		event, err := stream.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
	if events[0].Type != "partial" || events[1].Type != "final" || events[2].Type != "final" || events[0].ItemID == "" || events[0].ItemID != events[1].ItemID || events[1].ItemID == events[2].ItemID || events[1].Text != "完整" || events[2].Text != "第二句" {
		t.Fatal("batch items, finality or generated utterance IDs lost", events)
	}
}

func TestGRPCTTSRejectsPrematureEmptyTruncatedAndFailedAudio(t *testing.T) {
	for _, kind := range []string{"premature", "empty", "partial-sample", "failed"} {
		t.Run(kind, func(t *testing.T) {
			raw := grpcTestDescriptor(t)
			address, _ := startGRPCUpstream(t, nil, func(_ string, s grpc.ServerStream) error {
				if err := s.RecvMsg(grpcTestMessage(t, raw, "Request", nil)); err != nil {
					return err
				}
				if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"kind": "ready"})); err != nil {
					return err
				}
				if kind == "premature" {
					return nil
				}
				for {
					err := s.RecvMsg(grpcTestMessage(t, raw, "Request", nil))
					if err == io.EOF {
						break
					}
					if err != nil {
						return err
					}
				}
				if kind != "empty" {
					data := []byte{1}
					if kind == "failed" {
						data = []byte{1, 0}
					}
					if err := s.SendMsg(grpcTestMessage(t, raw, "Response", map[string]any{"kind": "audio", "audio": base64.StdEncoding.EncodeToString(data)})); err != nil {
						return err
					}
				}
				if kind == "failed" {
					return status.Error(codes.PermissionDenied, "private-audio-secret")
				}
				return nil
			})
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			stream, err := NewCompatibleProvider().OpenTTS(ctx, grpcVoiceFixture(t, address, raw, "Speak", "tts_stream"))
			if err != nil {
				t.Fatal(err)
			}
			input := make(chan string, 1)
			if kind != "premature" {
				input <- "测试"
				close(input)
			}
			err = stream.Run(ctx, input, func([]byte) error { return nil })
			if err == nil || errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "private-audio-secret") {
				t.Fatal("invalid audio accepted, hung, or leaked provider error", err)
			}
		})
	}
}

func mustGRPCOperation(t *testing.T, p Profile, capability string) Profile {
	t.Helper()
	v, _, err := NewCompatibleProvider().operation(p, capability)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
