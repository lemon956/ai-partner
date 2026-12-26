package companion

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func uploadASRFixture(address string) Profile {
	p := operationFixture("volc.asr.upload", "stt", "request_response", address)
	op := p.Operations["selected"]
	op.Parameters = OperationParameters{ResourceID: "custom-stream-resource", Transcription: &TranscriptionOptions{}, Extra: map[string]any{"chunk_bytes": 512, "packet_interval_ms": 0}}
	op.Media = MediaOptions{InputSource: "upload", Container: "wav"}
	p.Operations["selected"] = op
	return p
}

// Fixture responses deliberately use a different framing path from client packets.
func uploadASRResponse(payload string, final bool) []byte {
	flags := byte(0)
	if final {
		flags = 2
	}
	frame := make([]byte, 8+len(payload))
	copy(frame, []byte{0x11, 0x90 | flags, 0x10, 0})
	binary.BigEndian.PutUint32(frame[4:8], uint32(len(payload)))
	copy(frame[8:], payload)
	return frame
}

func uploadASRServer(t *testing.T, final string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/sauc/bigmodel_nostream" || r.Header.Get("X-Api-Resource-Id") != "custom-stream-resource" || r.Header.Get("X-Model-Key") != "fixture-secret" || r.Header.Get("X-Api-Request-Id") == "" {
			t.Error("configured path, resource or auth not honored")
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		_, header, err := conn.Read(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		if len(header) < 12 || !bytes.Equal(header[:4], []byte{0x11, 0x11, 0x11, 0}) || binary.BigEndian.Uint32(header[4:8]) != 1 {
			t.Error("incorrect initialization frame")
			return
		}
		reader, err := gzip.NewReader(bytes.NewReader(header[12:]))
		if err != nil {
			t.Error(err)
			return
		}
		var init struct{ Audio map[string]any }
		err = json.NewDecoder(reader).Decode(&init)
		reader.Close()
		if err != nil || init.Audio["url"] != nil || init.Audio["format"] != "wav" || init.Audio["rate"] != float64(16000) || init.Audio["bits"] != float64(16) || init.Audio["channel"] != float64(1) {
			t.Error("recording metadata or input source incorrect", init)
		}
		_ = conn.Write(ctx, websocket.MessageBinary, uploadASRResponse(`{}`, false))
		var audio []byte
		for seq := int32(2); ; seq++ {
			typ, packet, err := conn.Read(ctx)
			if err != nil {
				t.Error(err)
				return
			}
			if typ != websocket.MessageBinary || len(packet) < 12 || packet[1]>>4 != 2 || int(binary.BigEndian.Uint32(packet[8:12])) != len(packet)-12 {
				t.Error("bad audio packet")
				return
			}
			last := packet[1]&2 != 0
			want := seq
			if last {
				want = -seq
			}
			if int32(binary.BigEndian.Uint32(packet[4:8])) != want {
				t.Error("incorrect audio sequence")
			}
			reader, err := gzip.NewReader(bytes.NewReader(packet[12:]))
			if err != nil {
				t.Error(err)
				return
			}
			part, err := io.ReadAll(reader)
			reader.Close()
			if err != nil {
				t.Error(err)
				return
			}
			audio = append(audio, part...)
			if last {
				break
			}
		}
		if !bytes.Equal(audio, silentWAV()) {
			t.Error("recording changed in transit")
		}
		_ = conn.Write(ctx, websocket.MessageBinary, uploadASRResponse(`{"result":{"text":"临时文本"}}`, false))
		if final != "" {
			_ = conn.Write(ctx, websocket.MessageBinary, uploadASRResponse(final, true))
		}
	}))
}

func TestUploadASRTransmitsLocalRecordingAndRequiresFinalResult(t *testing.T) {
	for _, c := range []struct {
		name, final, want string
		failed            bool
	}{
		{"complete", `{"result":{"text":" 已识别录音 "}}`, "已识别录音", false},
		{"incomplete", "", "", true},
		{"missing_text", `{"result":{}}`, "", true},
		{"bad_json_shape", `{"result":[]}`, "", true},
		{"silence", `{"result":{"text":""}}`, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			remote := uploadASRServer(t, c.final)
			defer remote.Close()
			provider := NewCompatibleProvider()
			provider.ResolveSecret = func(string) string { return "fixture-secret" }
			text, err := provider.Transcribe(context.Background(), uploadASRFixture(remote.URL), silentWAV(), "local.wav")
			if (err != nil) != c.failed || text != c.want {
				t.Fatal(text, err)
			}
		})
	}
}

// 资源未开通时保留真实权限错误，不自动改用其他计费路径掩盖问题。
func TestUploadASRPermissionErrorDoesNotFallbackOrLeak(t *testing.T) {
	calls := 0
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("X-Api-Status-Code", "45000030")
		w.Header().Set("X-Tt-Logid", "SYNTHETIC-ASR-ID")
		w.WriteHeader(403)
		_, _ = w.Write([]byte("fixture-secret private response"))
	}))
	defer remote.Close()
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "fixture-secret" }
	_, err := provider.Transcribe(context.Background(), uploadASRFixture(remote.URL), silentWAV(), "file.wav")
	if err == nil || calls != 1 || !strings.Contains(err.Error(), "45000030") || strings.Contains(err.Error(), "fixture-secret") || strings.Contains(err.Error(), "private response") {
		t.Fatal(calls, err)
	}
}

func TestUploadASRFrameBoundsAndCompression(t *testing.T) {
	good := uploadASRResponse(`{"result":{"text":"完整"}}`, true)
	for _, bad := range [][]byte{nil, {0x11}, good[:7], append(append([]byte{}, good...), 0), {0x11, 0x92, 0x11, 0, 0, 0, 0, 4, 1, 2, 3, 4}, {0x11, 0x92, 0x12, 0, 0, 0, 0, 2, '{', '}'}} {
		if _, err := parseSAUC(bad); err == nil {
			t.Fatalf("accepted malformed frame %x", bad)
		}
	}
	var zipped bytes.Buffer
	zipper := gzip.NewWriter(&zipped)
	_, _ = zipper.Write([]byte(`{"result":{"text":"正确"}}`))
	zipper.Close()
	frame := make([]byte, 16+zipped.Len())
	copy(frame, []byte{0x12, 0x97, 0x11, 0, 0, 0, 0, 0})
	binary.BigEndian.PutUint32(frame[8:12], uint32(42))
	binary.BigEndian.PutUint32(frame[12:16], uint32(7))
	frame = append(frame[:16], make([]byte, 4)...)
	binary.BigEndian.PutUint32(frame[16:20], uint32(zipped.Len()))
	frame = append(frame, zipped.Bytes()...)
	parsed, err := parseSAUC(frame)
	if err != nil || !parsed.final || !strings.Contains(string(parsed.payload), "正确") {
		t.Fatal(parsed, err)
	}
	zipper.Reset(&zipped)
	zipped.Reset()
	_, _ = zipper.Write(bytes.Repeat([]byte("x"), (2<<20)+1))
	zipper.Close()
	frame = make([]byte, 8+zipped.Len())
	copy(frame, []byte{0x11, 0x92, 0x11, 0})
	binary.BigEndian.PutUint32(frame[4:8], uint32(zipped.Len()))
	copy(frame[8:], zipped.Bytes())
	if _, err := parseSAUC(frame); err == nil {
		t.Fatal("accepted oversized decompressed response")
	}
	for _, extra := range []map[string]any{{"chunk_bytes": 0}, {"chunk_bytes": 1.5}, {"packet_interval_ms": -1}, {"packet_interval_ms": 10001}} {
		if _, _, err := saucPacketOptions(extra); err == nil {
			t.Fatal("accepted invalid packet options", extra)
		}
	}
	if size, _, err := saucPacketOptions(map[string]any{"chunk_bytes": float64(1 << 20)}); err != nil || size != 1<<20 {
		t.Fatal("valid JSON numeric limit was rejected", size, err)
	}
}

// 取消后应能结束阻塞中的读取，避免用户再次录音时还留有上一轮连接。
func TestUploadASRCancellationClosesPendingRead(t *testing.T) {
	connected := make(chan struct{})
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		close(connected)
		for {
			if _, _, err := conn.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	defer remote.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := NewCompatibleProvider().Transcribe(ctx, uploadASRFixture(remote.URL), silentWAV(), "file.wav")
		done <- err
	}()
	<-connected
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancellation succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation leaked reader")
	}
}

func TestUploadASRChatMultipartAndDiagnosticUseSameDriver(t *testing.T) {
	store := testStore(t)
	remote := uploadASRServer(t, `{"result":{"text":"来自上传"}}`)
	defer remote.Close()
	profile := uploadASRFixture(remote.URL)
	settings := DefaultSettings()
	settings.Profiles = append(settings.Profiles, profile)
	settings.Endpoints = append(settings.Endpoints, profile.connections[profile.EndpointID])
	settings.STTProfileID = profile.ID
	if err := store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "fixture-secret" }
	app := httptest.NewServer(NewServer(store, provider, Config{AccessToken: "test-token"}))
	defer app.Close()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="file"; filename="voice.wav"`}, "Content-Type": {"audio/wav"}})
	_, _ = part.Write(silentWAV())
	writer.Close()
	req, _ := http.NewRequest("POST", app.URL+"/api/voice/transcriptions", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Prefer", "respond-async")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || !strings.Contains(string(raw), "来自上传") {
		t.Fatal(response.StatusCode, string(raw))
	}
	client := testClient{t: t, url: app.URL, token: "test-token"}.withAdmin(store)
	client.request("POST", "/api/admin/models/"+profile.ID+"/test?capability=stt&operation=selected", modelTestInput{Audio: &diagnosticAudio{Name: "local.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(silentWAV())}}, 200)
}

func TestRecordingRoleDoesNotTreatURLDiagnosticAsUploadReadiness(t *testing.T) {
	store := testStore(t)
	p := standardTaskFixture("https://speech.example")
	op := p.Operations["selected"]
	op.Media.PublicBaseURL = ""
	p.Operations["selected"] = op
	p.resolvedOperation = nil
	settings := DefaultSettings()
	settings.Profiles = append(settings.Profiles, p)
	settings.Endpoints = append(settings.Endpoints, p.connections[p.EndpointID])
	settings.STTProfileID = p.ID
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "fixture-secret" }
	server := NewServer(store, provider, Config{})
	resolved := settings.Profile("stt")
	_, err := store.db.Exec(`INSERT INTO model_checks(fingerprint,capability,success,scope,checked_at) VALUES($1,'stt',true,'sample',now())`, server.modelFingerprint(resolved))
	if err != nil {
		t.Fatal(err)
	}
	statuses, err := server.capabilityStatuses(context.Background(), settings, "pc_web")
	if err != nil || statuses["stt"].Configured || statuses["stt"].State == "available" || !strings.Contains(statuses["stt"].Reason, "URL") {
		t.Fatal(statuses["stt"], err)
	}
	op.Media.PublicBaseURL = "https://media.example"
	p.Operations["selected"] = op
	settings.Profiles[len(settings.Profiles)-1] = p
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	statuses, err = server.capabilityStatuses(context.Background(), settings, "pc_web")
	if err != nil || !statuses["stt"].Configured {
		t.Fatal(statuses["stt"], err)
	}
}

func TestRecordingPresetDefaultsToDirectUploadWithoutChangingExistingBinding(t *testing.T) {
	catalog, err := VolcengineStrongCatalog(catalogFromSettings(DefaultSettings()))
	if err != nil {
		t.Fatal(err)
	}
	settings := catalog.apply(DefaultSettings())
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	profile := settings.Profile("stt")
	if profile.resolvedOperation.Protocol != "volc.asr.upload" || profile.resolvedOperation.Media.InputSource != "upload" || profile.Model != "volc.seedasr.sauc.duration" || recordingUploadIssue(profile) != "" {
		t.Fatal(profile.resolvedOperation)
	}
	catalog.Bindings["stt"] = ModelBinding{ModelID: "volc-asr-task", Operation: "stt"}
	catalog, err = VolcengineStreamingCatalog(catalog)
	if err != nil || catalog.Bindings["stt"].ModelID != "volc-asr-task" {
		t.Fatal("existing manual binding was overwritten", err)
	}
}
