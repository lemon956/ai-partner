package companion

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type mapRoundTrip func(*http.Request) (*http.Response, error)

func (f mapRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

const mapTestKey = "private-test-token+&"

func testMapServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv(tiandituKey, "")
	s := NewServer(nil, nil, Config{AccessToken: "owner"})
	s.Manager = testManager(t)
	old := s.Manager.Snapshot()
	old.Settings.Tools.Maps = MapSettings{TiandituEnabled: true, XYZBaseURL: " http://192.168.1.5:7070/styles/basic/256/ ", XYZAttribution: "© Data"}
	key := mapTestKey
	if err := s.Manager.Update(AdminUpdate{Revision: old.Revision, Settings: old.Settings, Runtime: old.Runtime, Secrets: map[string]*string{tiandituKey: &key}}); err != nil {
		t.Fatal(err)
	}
	return s
}

func mapGet(s *Server, path, token string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/maps/tianditu/"+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	s.ServeHTTP(w, req)
	return w
}

func TestMapConfigAndCapabilities(t *testing.T) {
	s := testMapServer(t)
	snap := s.Manager.Snapshot()
	maps := snap.Settings.Tools.Maps
	caps := s.mapCapabilities(maps)
	if caps["tianditu"] != true || caps["xyz_base_url"] != "http://192.168.1.5:7070/styles/basic/256" || caps["xyz_max_zoom"] != 18 {
		t.Fatal(caps)
	}
	raw, _ := json.Marshal([]any{snap, caps})
	if bytes.Contains(raw, []byte("private-test-token")) {
		t.Fatal("exposed secret")
	}
	if s.Manager.ResolveSecret(tiandituKey) != mapTestKey {
		t.Fatal("key not saved")
	}
	if err := s.Manager.Update(AdminUpdate{Revision: snap.Revision, Settings: snap.Settings, Runtime: snap.Runtime, Secrets: map[string]*string{tiandituKey: nil}}); err != nil {
		t.Fatal(err)
	}
	if s.mapCapabilities(maps)["tianditu"] != false || mapGet(s, "street/3/2/1", "owner").Code != 503 {
		t.Fatal("missing key")
	}
	t.Setenv(tiandituKey, mapTestKey)
	if s.mapCapabilities(maps)["tianditu"] != true {
		t.Fatal("environment override")
	}
	snap = s.Manager.Snapshot()
	snap.Settings.Tools.Maps.TiandituEnabled = false
	if err := s.Manager.UpdateSettings(snap.Settings, snap.Revision); err != nil {
		t.Fatal(err)
	}
	if mapGet(s, "street/3/2/1", "owner").Code != 503 {
		t.Fatal("disabled")
	}
}

func TestMapURLAndAttributionValidation(t *testing.T) {
	for _, val := range []string{"https://user:pass@maps.example", "https://maps.example?token=private", "https://maps.example#fragment", "https://maps.example/{z}/{y}", "https://maps.example/%7Bz%7D", "http://maps.example", "http://172.32.1.1", "http://127.0.0.1", "http://169.254.169.254", "https://maps.example:67000"} {
		m := MapSettings{XYZBaseURL: val, XYZAttribution: "© Example"}
		if m.validate() == nil {
			t.Errorf("invalid URL accepted %s", val)
		}
	}
	for _, val := range []string{"http://10.1.2.3:8001", "http://172.31.0.5/x", "https://maps.example/style/256"} {
		m := MapSettings{XYZBaseURL: val}
		if m.validate() == nil {
			t.Error("missing credit")
		}
		m.XYZAttribution = "© Example"
		if err := m.validate(); err != nil {
			t.Error(err)
		}
		m.XYZMaxZoom = 20
		if m.validate() == nil {
			t.Error("bad zoom")
		}
	}
}

func TestTiandituLayersAndAuthorization(t *testing.T) {
	s := testMapServer(t)
	var layers []string
	s.mapTransport = mapRoundTrip(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		layer := q.Get("LAYER")
		layers = append(layers, layer)
		if r.URL.Scheme != "https" || r.URL.Host != "t0.tianditu.gov.cn" || r.URL.Path != "/"+layer+"_w/wmts" || q.Get("tk") != mapTestKey || q.Get("TILEMATRIXSET") != "w" || q.Get("TILEMATRIX") != "14" || q.Get("TILECOL") != "8695" || q.Get("TILEROW") != "5583" || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected map request")
		}
		var out bytes.Buffer
		tile := image.NewRGBA(image.Rect(0, 0, 256, 256))
		if layer == "img" || layer == "vec" {
			if err := jpeg.Encode(&out, tile, nil); err != nil {
				t.Fatal(err)
			}
		} else {
			tile.Set(3, 2, color.RGBA{R: 255, A: 255})
			if err := png.Encode(&out, tile); err != nil {
				t.Fatal(err)
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(&out)}, nil
	})
	if mapGet(s, "street/14/8695/5583", "").Code != 401 {
		t.Fatal("requires authentication")
	}
	for _, path := range []string{"x/14/8695/5583", "street/1/0/0", "street/19/2/1", "street/3/8/1", "street/3/0/8", "street/3/-1/0", "street/a/0/0"} {
		if mapGet(s, path, "owner").Code != 400 {
			t.Error(path)
		}
	}
	if len(layers) != 0 {
		t.Fatal("invalid request reached provider")
	}
	for _, style := range []string{"street", "satellite"} {
		w := mapGet(s, style+"/14/8695/5583", "owner")
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "image/png" {
			t.Fatal(w.Code)
		}
		img, err := png.Decode(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		if img.At(3, 2) != (color.RGBA{R: 255, A: 255}) || img.At(0, 0) != (color.RGBA{A: 255}) {
			t.Fatal("bad label composition")
		}
	}
	if strings.Join(layers, ",") != "vec,cva,img,cia" {
		t.Fatal(layers)
	}
}

func TestTiandituRejectsRedirectsAndInvalidImages(t *testing.T) {
	s := testMapServer(t)
	for _, mode := range []string{"redirect", "oversize", "dimensions", "denied", "network", "invalid"} {
		calls := 0
		s.mapTransport = mapRoundTrip(func(r *http.Request) (*http.Response, error) {
			calls++
			resp := &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(r.URL.String()))}
			switch mode {
			case "redirect":
				resp.StatusCode = 302
				resp.Header = http.Header{"Location": {"https://other.example/tile"}}
			case "denied":
				resp.StatusCode = 403
			case "oversize":
				resp.Body = io.NopCloser(strings.NewReader(strings.Repeat("x", 1<<20+1)))
			case "dimensions":
				var out bytes.Buffer
				_ = png.Encode(&out, image.NewRGBA(image.Rect(0, 0, 257, 256)))
				resp.Body = io.NopCloser(&out)
			case "network":
				return nil, errors.New(r.URL.String())
			}
			return resp, nil
		})
		w := mapGet(s, "street/14/8695/5583", "owner")
		if w.Code != 502 || calls != 1 || strings.Contains(w.Body.String(), "private-test-token") {
			t.Fatal(mode, w.Code, calls)
		}
	}
}

func TestMapCapabilitiesThroughNativeAPI(t *testing.T) {
	s := testMapServer(t)
	s.Store = testStore(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/capabilities?platform=native", nil)
	req.Header.Set("Authorization", "Bearer owner")
	s.ServeHTTP(w, req)
	var data struct {
		Maps map[string]any `json:"maps"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || data.Maps["tianditu"] != true || strings.Contains(w.Body.String(), "private-test-token") {
		t.Fatal(w.Code, data.Maps)
	}
}
