package companion

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 以客户端最长查询窗口为边界，核对过期数据清理与报表展示的保留范围一致。
func TestUsageRollingRetention(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Date(2030, 4, 2, 1, 0, 0, 0, time.UTC)
	clock := &scenarioClock{at: now}
	s.Clock = clock
	cutoff := now.Add(-90 * 24 * time.Hour)
	_, err := s.db.ExecContext(ctx, `INSERT INTO model_usage(id,purpose,model_id,model,provider,started_at,duration_ms,status,units,price_snapshot)
 SELECT n::text,'chat','m','m','test',$1::timestamptz+n*interval '1 second',123,'completed','{"requests":1}','{"currency":"CNY"}'
 FROM generate_series(-1003,1) n`, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(s, NewCompatibleProvider(), Config{})
	w := httptest.NewRecorder()
	if err := app.usageReport(w, httptest.NewRequest("GET", "/api/usage?group=day&from=2028-01-01T00:00:00Z", nil)); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Days  int `json:"retention_days"`
		Calls []UsageRecord
	}
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil || report.Days != 90 || len(report.Calls) != 2 {
		t.Fatal("expired rows visible", err, len(report.Calls))
	}
	for _, want := range []int{2, 1, 1} {
		if e := s.pruneUsage(ctx); e != nil {
			t.Fatal(e)
		}
		var count int
		if e := s.db.QueryRow("SELECT count(*) FROM model_usage").Scan(&count); e != nil || count != want {
			t.Fatalf("rows %d want %d: %v", count, want, e)
		}
		clock.at = now.Add(time.Second)
	}
}

// 用实际媒体测量检查计量记录，避免将附件个数、音频时长与文本用量混用。
func TestUsageActualMedia(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "images") {
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
		} else if strings.Contains(r.URL.Path, "transcriptions") {
			writeJSON(w, 200, map[string]string{"text": "test"})
		} else {
			w.Header().Set("Content-Type", "audio/wav")
			_, _ = w.Write(silentWAV())
		}
	}))
	defer s.Close()
	p := NewCompatibleProvider()
	var records []UsageRecord
	p.RecordUsage = func(_ context.Context, r UsageRecord) { records = append(records, r) }
	ctx := context.Background()
	profile := Profile{BaseURL: s.URL, Model: "demo", ImageSize: "1024x1024"}
	if _, err := p.GenerateImages(ctx, profile, "hello", []ImageInput{{ContentType: "image/png", Data: testPixel}}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Transcribe(ctx, profile, silentWAV(), "demo.wav"); err != nil {
		t.Fatal(err)
	}
	profile.ResponseFormat = "wav"
	profile.Voice = "alloy"
	if _, _, err := p.Synthesize(ctx, profile, "测试ab"); err != nil {
		t.Fatal(err)
	}
	cfg := soundFixtureSettings(s.URL, false, true)
	if _, err := p.GenerateAudio(ctx, cfg.Profile("audio_generation"), "test"); err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 {
		t.Fatalf("unexpected repeated charges: %d", len(records))
	}
	for i, want := range []map[string]float64{
		{"images": 1, "input_images": 1, "input_image_1_width": 1, "image_1_height": 1, "image_pixels": 1},
		{"audio_seconds": 1, "audio_input_seconds": 1, "audio_input_bytes": 32044},
		{"characters": 4, "audio_output_seconds": 1},
		{"input_characters": 4, "audio_output_seconds": 1},
	} {
		for k, n := range want {
			if records[i].Units[k] != n {
				t.Fatalf("%d expected %s=%v, got %v", i, k, n, records[i].Units)
			}
		}
		if bytes.Contains(mustJSON(records[i]), []byte(testPixel)) {
			t.Fatal("image persisted in meter")
		}
	}
}

func TestUsageMediaContainerMetadata(t *testing.T) {
	mp3 := make([]byte, 417)
	copy(mp3, []byte{0xff, 0xfb, 0x90, 0})
	flac := make([]byte, 42)
	copy(flac, []byte("fLaC"))
	flac[7] = 34
	binary.BigEndian.PutUint64(flac[18:], uint64(16000)<<44|24000)
	ogg := make([]byte, 47)
	copy(ogg, []byte("OggS"))
	ogg[5] = 6
	ogg[26] = 1
	ogg[27] = 19
	copy(ogg[28:], []byte("OpusHead"))
	binary.LittleEndian.PutUint16(ogg[38:], 312)
	binary.LittleEndian.PutUint64(ogg[6:], 48312)
	webm := []byte{0x1a, 0x45, 0xdf, 0xa3, 0x80, 0x18, 0x53, 0x80, 0x67, 0xff, 0x15, 0x49, 0xa9, 0x66, 0x87, 0x44, 0x89, 0x84, 0x44, 0x7a, 0, 0}
	for _, tc := range []struct {
		data    []byte
		seconds float64
	}{{mp3, 1152.0 / 44100}, {flac, 1.5}, {ogg, 1}, {webm, 1}, {silentWAV(), 1}} {
		if got := probeMedia(tc.data).seconds; math.Abs(got-tc.seconds) > 1e-9 {
			t.Fatal("invalid header time", got, tc.seconds)
		}
		for n := 0; n < min(120, len(tc.data)); n++ {
			probeMedia(tc.data[:n])
		}
	}
	for _, bad := range [][]byte{{}, []byte("ID3bad data"), []byte("no metadata"), {0, 0, 0, 1, 'f', 't', 'y', 'p', 255, 255, 255, 255, 255, 255, 255, 255}} {
		if _, ok := audioMeasurement(bad, true)["audio_seconds"]; ok {
			t.Fatal("invented audio duration")
		}
	}
}
func TestUsageVideoTrackMetadata(t *testing.T) {
	box := func(name string, items ...[]byte) []byte {
		data := bytes.Join(items, nil)
		h := make([]byte, 8)
		copy(h[4:], name)
		binary.BigEndian.PutUint32(h, uint32(8+len(data)))
		return append(h, data...)
	}
	timebase := make([]byte, 20)
	binary.BigEndian.PutUint32(timebase[12:], 1000)
	binary.BigEndian.PutUint32(timebase[16:], 2000)
	tk := make([]byte, 84)
	binary.BigEndian.PutUint16(tk[76:], 1920)
	binary.BigEndian.PutUint16(tk[80:], 1080)
	sz := make([]byte, 12)
	binary.BigEndian.PutUint32(sz[8:], 60)
	handler := func(name string) []byte { return box("hdlr", make([]byte, 8), []byte(name)) }
	vid := box("trak", box("tkhd", tk), box("mdia", handler("vide"), box("mdhd", timebase), box("minf", box("stbl", box("stsz", sz)))))
	sound := box("trak", box("mdia", handler("soun"), box("mdhd", timebase)))
	data := append(box("ftyp", []byte("isom")), box("moov", box("mvhd", timebase), vid, sound)...)
	units := map[string]float64{}
	measureVideo(units, "video_", data)
	for k, v := range map[string]float64{"video_width": 1920, "video_height": 1080, "video_seconds": 2, "video_fps": 30, "video_has_audio": 1} {
		if units[k] != v {
			t.Fatal(k, units)
		}
	}
	if probeMedia(data[:len(data)-1]).seconds != 0 {
		t.Fatal("truncated mp4 accepted")
	}
}
func TestUsageMediaPricing(t *testing.T) {
	p := NewCompatibleProvider()
	for _, tc := range []struct {
		model string
		units map[string]float64
		want  float64
	}{
		{"doubao-seedream-5-5-261028", map[string]float64{"input_images": 2, "images": 2, "image_1_width": 1024, "image_1_height": 1024, "image_2_width": 1920, "image_2_height": 1920}, .46},
		{"doubao-seedream-5-5-261028", map[string]float64{"images": 1}, -1},
		{"doubao-seed-audio-1-5-261128", map[string]float64{"audio_output_seconds": 1}, 1.5},
	} {
		var record UsageRecord
		p.RecordUsage = func(_ context.Context, r UsageRecord) { record = r }
		meter := p.meter(usageUnits(context.Background(), tc.units), Profile{Model: tc.model})
		meter.policy = UsagePolicy{quotes: []quote{{Model: tc.model, Rates: builtinRates("ark", tc.model, "")}}}
		meter.observe([]byte(`{"usage":{"duration_ms":90000}}`))
		meter.finish()
		if tc.want < 0 {
			if record.Cost != nil {
				t.Fatal("guessed missing image tier")
			}
		} else if record.Cost == nil || math.Abs(*record.Cost-tc.want) > 1e-8 {
			t.Fatal(tc.model, record.Price)
		}
	}
}
func TestUsagePCMOutput(t *testing.T) {
	meter := NewCompatibleProvider().meter(context.Background(), Profile{})
	emit, save := meteredPCM(meter, func(b []byte) error { return nil })
	_ = emit(make([]byte, 12000))
	_ = emit(make([]byte, 24000))
	save()
	if meter.record.Units["audio_output_seconds"] != .75 {
		t.Fatal(meter.record.Units)
	}
}

func TestUsageAsyncPriceAtSubmission(t *testing.T) {
	store := testStore(t)
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/query") {
			writeJSON(w, 200, JobUpdate{ID: "price", State: "succeeded", Output: ModelJobOutput{Images: []ImageInput{{Data: testPixel, ContentType: "image/png"}}}})
			return
		}
		writeJSON(w, 202, JobUpdate{ID: "price", State: "running"})
	}))
	defer remote.Close()
	v := jobFixture(remote.URL, "image", "async_poll", nil)
	p := NewCompatibleProvider()
	p.TaskStore = store
	p.RecordUsage = store.recordUsage(nil)
	p.UsagePolicy = func(context.Context) UsagePolicy {
		return UsagePolicy{quotes: []quote{{ModelID: v.ID, Model: v.Model, Endpoint: v.EndpointID, Operation: v.operationID, Rates: []UsagePrice{{Currency: "CNY", Unit: "images", UnitPrice: .23, RateDetails: RateDetails{Version: "before"}}}}}}
	}
	ctx := context.Background()
	first, err := p.createModelJob(ctx, v, ModelJobInput{Text: "sample"})
	if err != nil || first.State != "submitted" {
		t.Fatal(first, err)
	}
	var pending bool
	if err = store.db.QueryRow("SELECT estimated_cost IS NULL AND status='submitted' FROM model_usage WHERE id=$1", first.ID).Scan(&pending); err != nil || !pending {
		t.Fatal(pending, err)
	}
	forceTaskPoll(t, store, first.ID)
	recovered := NewCompatibleProvider()
	recovered.TaskStore = store
	final, err := recovered.advanceModelTask(ctx, first.ID)
	if err != nil || final.State != "succeeded" {
		t.Fatal(err, final)
	}
	var amount float64
	if err = store.db.QueryRow("SELECT estimated_cost FROM model_usage WHERE id=$1 AND price_snapshot->>'version'='before' AND status='completed'", first.ID).Scan(&amount); err != nil || amount != .23 {
		t.Fatal("failed to lock tariff", amount, err)
	}
}

func TestUsageMediaReceiptUnits(t *testing.T) {
	receipt := JobUpdate{Usage: json.RawMessage(`{"type":"duration","seconds":2.5}`)}
	rec := jobOutputUsage(Profile{resolvedOperation: &ModelOperation{Capability: "stt"}}, receipt)
	if rec.Units["provider_audio_seconds"] != 2.5 || rec.Units["audio_seconds"] != 2.5 || rec.Units["audio_input_seconds"] != 0 {
		t.Fatal("remote transcript receipt", rec.Units)
	}
	if got := jobOutputUsage(Profile{}, receipt).Units["audio_seconds"]; got != 0 {
		t.Fatal("unrelated receipt treated as speech", got)
	}
	audio := Profile{Model: "doubao-seed-audio-1-5-261128"}
	update := JobUpdate{Output: ModelJobOutput{Audio: silentWAV()}}
	fromFile := jobOutputUsage(audio, update)
	if fromFile.Units["duration_from_file"] != 1 || fromFile.Units["generated_audio_seconds"] != 1 {
		t.Fatal("missing duration estimate", fromFile.Units)
	}
	update.Usage = json.RawMessage(`{"duration_ms":960}`)
	provider := jobOutputUsage(audio, update)
	if provider.Units["duration_from_file"] != 0 || provider.Units["generated_audio_seconds"] != .96 || provider.Units["audio_output_seconds"] != 1 {
		t.Fatal("expected separate file and provider durations", provider.Units)
	}
}
