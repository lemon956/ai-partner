package companion

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// This driver accepts a complete local recording and sends binary audio packets.
// It is a separate operation from URL-based file tasks and JSON-event live ASR.
// 将录音文件通过流式识别协议提交，按音频实际格式切片，并等待最后的转写结果。
func (p *CompatibleProvider) saucTranscribe(ctx context.Context, v Profile, audio []byte, name string) (text string, resultErr error) {
	meter := p.meter(ctx, v)
	meter.measurePCM(audio)
	defer func() { meter.err = resultErr; meter.finish() }()
	if len(audio) == 0 || len(audio) > maxAudioBytes {
		return "", ProviderError("录音为空或超过 20 MiB。")
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	if format == "" {
		format = v.resolvedOperation.Media.Container
	}
	if format == "" {
		return "", ProviderError("请提供录音格式或配置媒体容器。")
	}
	chunkSize, interval, err := saucPacketOptions(v.resolvedOperation.Parameters.Extra)
	if err != nil {
		return "", err
	}
	rate, channels := v.providerAudio(16000)
	bits := 16
	if format == "wav" {
		var err error
		rate, channels, bits, err = saucWAVInfo(audio)
		if err != nil {
			return "", err
		}
	}
	input := map[string]any{"format": format, "rate": rate, "bits": bits, "channel": channels}
	if v.Language != "" {
		input["language"] = v.Language
	}
	raw, _ := json.Marshal(map[string]any{"user": map[string]string{"uid": identifier()}, "audio": input, "request": map[string]any{"model_name": "bigmodel", "enable_itn": true, "enable_punc": true, "result_type": "full"}})
	conn, request, wire, err := p.saucDial(ctx, v)
	if err != nil {
		return "", err
	}
	defer conn.CloseNow()
	bindings := p.protocolBindings(v, request)
	raw, err = transformJSON(raw, wire.Request, bindings)
	if err != nil {
		return "", err
	}
	if err = conn.Write(ctx, websocket.MessageBinary, saucPacket(1, 1, raw, false)); err != nil {
		return "", saucConnectionError(ctx)
	}
	// The protocol acknowledges the initialization before audio packets begin.
	first, err := readSAUC(ctx, conn)
	if err != nil {
		return "", err
	}
	if first.code != 0 {
		return "", saucStatusError(v, first.code, p.modelSecret(v))
	}
	var acknowledgment struct {
		Code int `json:"code"`
	}
	if json.Unmarshal(first.payload, &acknowledgment) != nil {
		return "", ProviderError("录音识别初始化响应无效。")
	}
	if acknowledgment.Code != 0 && acknowledgment.Code != 20000000 {
		return "", saucStatusError(v, acknowledgment.Code, p.modelSecret(v))
	}
	if first.final {
		return "", ProviderError("识别服务在收到音频前结束，未完成录音识别。")
	}
	work, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	var writeErr error
	go func() {
		defer close(done)
		for start, sequence := 0, int32(2); start < len(audio); sequence++ {
			end := min(start+chunkSize, len(audio))
			if writeErr = conn.Write(work, websocket.MessageBinary, saucPacket(2, sequence, audio[start:end], end == len(audio))); writeErr != nil {
				cancel()
				return
			}
			start = end
			if interval > 0 && start < len(audio) {
				timer := time.NewTimer(interval)
				select {
				case <-work.Done():
					timer.Stop()
					writeErr = work.Err()
					return
				case <-timer.C:
				}
			}
		}
	}()
	defer func() { cancel(); conn.CloseNow(); <-done }()
	for {
		frame, err := readSAUC(work, conn)
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", err
		}
		if frame.code != 0 {
			return "", saucStatusError(v, frame.code, p.modelSecret(v))
		}
		payload, err := transformJSON(frame.payload, wire.Response, bindings)
		if err != nil {
			return "", err
		}
		meter.observe(payload)
		var result struct {
			Code   int `json:"code"`
			Result *struct {
				Text *string `json:"text"`
			} `json:"result"`
		}
		if json.Unmarshal(payload, &result) != nil {
			return "", ProviderError("识别服务返回了无效结果。")
		}
		if result.Code != 0 && result.Code != 20000000 {
			return "", saucStatusError(v, result.Code, p.modelSecret(v))
		}
		if !frame.final {
			continue
		}
		<-done
		if writeErr != nil {
			return "", saucConnectionError(ctx)
		}
		if result.Result == nil || result.Result.Text == nil || !validLength(*result.Result.Text, 0, 12000) {
			return "", ProviderError("识别服务结束但未返回有效转写正文。")
		}
		return strings.TrimSpace(*result.Result.Text), nil
	}
}

func saucConnectionError(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return ProviderError("录音识别连接中断，未收到完整结果，请重试。")
}

func (p *CompatibleProvider) saucDial(ctx context.Context, v Profile) (*websocket.Conn, *http.Request, WireCompatibility, error) {
	u, err := url.Parse(v.requestURL(v.apiPath("stt")))
	if err != nil {
		return nil, nil, WireCompatibility{}, ProviderError("录音识别地址无效。")
	}
	req := (&http.Request{Method: http.MethodGet, URL: u, Header: http.Header{}}).WithContext(protocolContext(ctx, v))
	p.authorize(req, v)
	wire, err := p.prepareProtocolRequest(req)
	if err != nil {
		return nil, nil, wire, err
	}
	switch req.URL.Scheme {
	case "https":
		req.URL.Scheme = "wss"
	case "http":
		req.URL.Scheme = "ws"
	default:
		return nil, nil, wire, ProviderError("服务连接根地址须使用 HTTP(S)。")
	}
	client := *p.Client
	client.Timeout = 0
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, response, err := websocket.Dial(dialCtx, req.URL.String(), &websocket.DialOptions{HTTPClient: &client, HTTPHeader: req.Header})
	if err != nil {
		if ctx.Err() != nil {
			return nil, nil, wire, ctx.Err()
		}
		if response != nil {
			return nil, nil, wire, volcASRError(v, response, p.modelSecret(v))
		}
		return nil, nil, wire, ProviderError("无法连接录音识别服务。")
	}
	conn.SetReadLimit(2 << 20)
	return conn, req, wire, nil
}

// 编码识别请求帧，协议头中的类型和标志决定后续负载如何解释。
func saucPacket(kind byte, sequence int32, payload []byte, final bool) []byte {
	var packed bytes.Buffer
	compress := gzip.NewWriter(&packed)
	_, _ = compress.Write(payload)
	_ = compress.Close()
	flags := byte(1)
	if final {
		flags = 3
		sequence = -sequence
	}
	frame := make([]byte, 12+packed.Len())
	copy(frame, []byte{0x11, kind<<4 | flags, 0x11, 0})
	binary.BigEndian.PutUint32(frame[4:8], uint32(sequence))
	binary.BigEndian.PutUint32(frame[8:12], uint32(packed.Len()))
	copy(frame[12:], packed.Bytes())
	return frame
}

type saucFrame struct {
	payload []byte
	code    int
	final   bool
}

func readSAUC(ctx context.Context, conn *websocket.Conn) (saucFrame, error) {
	kind, data, err := conn.Read(ctx)
	if err != nil {
		return saucFrame{}, saucConnectionError(ctx)
	}
	if kind != websocket.MessageBinary {
		return saucFrame{}, ProviderError("识别服务返回了非二进制协议消息。")
	}
	return parseSAUC(data)
}

// 按响应类型检查长度、序号和压缩格式，解析异常时不继续读取无效的负载。
func parseSAUC(data []byte) (saucFrame, error) {
	bad := func() (saucFrame, error) {
		return saucFrame{}, ProviderError("识别服务返回了无效二进制数据包。")
	}
	if len(data) < 8 || data[0]>>4 != 1 {
		return bad()
	}
	offset, kind, flags := int(data[0]&15)*4, data[1]>>4, data[1]&15
	if offset < 4 || offset > len(data) || flags&8 != 0 || (kind != 9 && kind != 15) {
		return bad()
	}
	if flags&1 != 0 {
		offset += 4
	}
	if flags&4 != 0 {
		offset += 4
	}
	f := saucFrame{final: flags&2 != 0}
	if kind == 15 {
		if offset+4 > len(data) {
			return bad()
		}
		f.code = int(binary.BigEndian.Uint32(data[offset : offset+4]))
		offset += 4
		if f.code == 0 {
			return bad()
		}
	}
	if offset+4 > len(data) {
		return bad()
	}
	size := uint64(binary.BigEndian.Uint32(data[offset : offset+4]))
	offset += 4
	if size != uint64(len(data)-offset) {
		return bad()
	}
	f.payload = data[offset:]
	switch data[2] & 15 {
	case 0:
	case 1:
		reader, err := gzip.NewReader(bytes.NewReader(f.payload))
		if err != nil {
			return bad()
		}
		payload, err := io.ReadAll(io.LimitReader(reader, (2<<20)+1))
		reader.Close()
		if err != nil || len(payload) > 2<<20 {
			return bad()
		}
		f.payload = payload
	default:
		return bad()
	}
	// Error payloads are deliberately not echoed; only the status is diagnostic.
	if kind == 9 && (data[2]>>4 != 1 || !json.Valid(f.payload)) {
		return bad()
	}
	return f, nil
}

func saucStatusError(v Profile, code int, secret string) error {
	response := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}}
	response.Header.Set("X-Api-Status-Code", strconv.Itoa(code))
	return volcASRError(v, response, secret)
}

func saucPacketOptions(extra map[string]any) (int, time.Duration, error) {
	values := map[string]int{"chunk_bytes": 6400, "packet_interval_ms": 0}
	for key := range values {
		if raw, ok := extra[key]; ok {
			n, err := strconv.ParseFloat(fmt.Sprint(raw), 64)
			if err != nil || n < 0 || n > 1<<20 || n != float64(int(n)) {
				return 0, 0, ProviderError("音频分片参数须为有效整数。")
			}
			values[key] = int(n)
		}
	}
	if values["chunk_bytes"] == 0 || values["packet_interval_ms"] > 10000 {
		return 0, 0, ProviderError("音频分片参数超出范围。")
	}
	return values["chunk_bytes"], time.Duration(values["packet_interval_ms"]) * time.Millisecond, nil
}

func saucWAVInfo(data []byte) (rate, channels, bits int, err error) {
	return readPCMInfo(data, nil)
}

func (m *usageMeter) measurePCM(data []byte) {
	var size int64
	rate, channels, bits, err := readPCMInfo(data, &size)
	if err == nil && size > 0 {
		m.record.Units["audio_seconds"] = float64(size*8) / float64(rate*channels*bits)
	}
}

// 逐块定位 WAV 格式与数据区，兼容带附加元数据的文件，不能假设音频总从固定偏移开始。
func readPCMInfo(data []byte, payloadSize *int64) (rate, channels, bits int, err error) {
	bad := ProviderError("WAV 录音头无效或不受支持，请使用 PCM WAV 录音。")
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" || uint64(binary.LittleEndian.Uint32(data[4:8]))+8 > uint64(len(data)) {
		return 0, 0, 0, bad
	}
	limit := uint64(binary.LittleEndian.Uint32(data[4:8])) + 8
	validData := false
	for offset := uint64(12); offset+8 <= limit; {
		size := uint64(binary.LittleEndian.Uint32(data[offset+4 : offset+8]))
		start, end := offset+8, offset+8+size
		if end > limit {
			return 0, 0, 0, bad
		}
		if string(data[offset:offset+4]) == "fmt " {
			if size < 16 || binary.LittleEndian.Uint16(data[start:start+2]) != 1 {
				return 0, 0, 0, bad
			}
			channels = int(binary.LittleEndian.Uint16(data[start+2 : start+4]))
			rate = int(binary.LittleEndian.Uint32(data[start+4 : start+8]))
			bits = int(binary.LittleEndian.Uint16(data[start+14 : start+16]))
			if channels < 1 || channels > 8 || rate < 8000 || rate > 192000 || bits < 8 || bits > 32 || bits%8 != 0 {
				return 0, 0, 0, bad
			}
		}
		if string(data[offset:offset+4]) == "data" && size > 0 {
			validData = true
			if payloadSize != nil {
				*payloadSize += int64(size)
			}
		}
		offset = end + size%2
	}
	if rate == 0 || !validData {
		return 0, 0, 0, bad
	}
	return rate, channels, bits, nil
}
