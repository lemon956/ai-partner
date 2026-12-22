package companion

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPortraitFormat(t *testing.T) {
	data, err := os.ReadFile("../../../frontend/src/avatar/sprout.glb")
	if err == nil && !portraitFormat(data) {
		t.Fatal("GLB rejected")
	}
	for _, b := range [][]byte{nil, []byte("glTF"), []byte("<html>"), []byte("PK\x03\x04"), make([]byte, portraitLimit+1)} {
		if portraitFormat(b) {
			t.Fatal("invalid asset accepted")
		}
	}
}
func TestPortraitLibraryBindingAndIsolation(t *testing.T) {
	s, c := testServer(t, nil, "owner")
	upload := func(data []byte, status int) []byte {
		r := httptest.NewRequest("POST", "https://admin.example/api/admin/portraits?name=sample.obj", bytes.NewReader(data))
		r.Header.Set("Content-Type", "application/octet-stream")
		r.AddCookie(c.adminCookie)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		return w.Body.Bytes()
	}
	upload([]byte("invalid"), 422)
	b := []byte("v 1 1 0\nv 0 0 0\nv 0 1 0\nf 1 2 3")
	m := decoded[portraitMeta](t, upload(b, 200))
	upload(b, 200)
	if len(decoded[[]portraitMeta](t, c.request("GET", "/api/admin/portraits", nil, 200))) != 1 {
		t.Fatal("duplicate asset")
	}
	const path = "/api/companions/a/portrait"
	settings, err := s.currentSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	settings.Robots = []RobotProfile{{ID: "a", Name: "甲", Enabled: true, PortraitID: strings.Repeat("0", 64)}, {ID: "b", Name: "乙", Enabled: true}}
	c.request("PUT", "/api/settings", settings, 422)
	settings.Robots[0].PortraitID = m.ID
	settings.Robots[0].PortraitFrame = "invalid"
	c.request("PUT", "/api/settings", settings, 422)
	settings.Robots[0].PortraitFrame = "full"
	m.Frame = "full"
	c.request("PUT", "/api/settings", settings, 200)
	if got := decoded[portraitMeta](t, c.request("GET", path, nil, 200)); got != m {
		t.Fatal(got)
	}
	if !bytes.Equal(c.request("GET", path+"/"+m.ID, nil, 200), b) {
		t.Fatal("download differs")
	}
	c.request("GET", "/api/companions/b/portrait/"+m.ID, nil, http.StatusNotFound)
	c.request("DELETE", "/api/admin/portraits/"+m.ID, nil, 409)
	anon := c
	anon.token = ""
	anon.request("GET", path+"/"+m.ID, nil, 401)
	session := decoded[map[string]any](t, c.request("POST", "/api/auth/session", map[string]string{"mode": "device"}, 200))
	device := c
	device.token = session["token"].(string)
	device.request("GET", path+"/"+m.ID, nil, 200)
	device.request("GET", "/api/admin/portraits", nil, 403)
	settings.Robots[0].PortraitID = ""
	c.request("PUT", "/api/settings", settings, 200)
	if got := decoded[portraitMeta](t, c.request("GET", path, nil, 200)); got.ID != "" || got.Size != 0 {
		t.Fatal(got)
	}
	c.request("GET", path+"/"+m.ID, nil, 404)
	c.request("DELETE", "/api/admin/portraits/"+m.ID, nil, 204)
}

func TestPortraitDeviceProfiles(t *testing.T) {
	_, c := testServer(t, nil, "owner")
	device := c
	device.token = decoded[map[string]any](t, c.request("POST", "/api/auth/session", map[string]string{"mode": "device"}, 200))["token"].(string)
	const post = "/api/portrait-devices"
	const list = "/api/admin/portrait-devices"
	d := portraitDevice{"Android", "Test phone", 6144, 8192}
	anon := c
	anon.token = ""
	anon.request("POST", post, d, 401)
	device.request("GET", list, nil, 403)
	device.request("POST", post, portraitDevice{"Android", "", 0, 0}, 422)
	device.request("POST", post, portraitDevice{"HarmonyOS", "sample", 8192, 3475}, 422)
	device.request("POST", post, d, 200)
	d.MaxTexture = 4096
	device.request("POST", post, d, 200)
	if got := decoded[[]portraitDevice](t, c.request("GET", list, nil, 200)); len(got) != 1 || got[0] != d {
		t.Fatal(got)
	}
	for i := 1; i <= 13; i++ {
		d = portraitDevice{"HarmonyOS", strings.Repeat("P", i), 8192, 0}
		device.request("POST", post, d, 200)
	}
	if got := decoded[[]portraitDevice](t, c.request("GET", list, nil, 200)); len(got) != 12 || got[0] != d {
		t.Fatal(got)
	}
}
