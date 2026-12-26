package companion

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const tiandituKey = "PARTNER_TOOL_TIANDITU_KEY"

// MapSettings 为不同地图来源保存接入参数，预览和全屏地图共用同一套来源设置。
type MapSettings struct {
	TiandituEnabled     bool   `json:"tianditu_enabled"`
	TiandituAttribution string `json:"tianditu_attribution"`
	XYZBaseURL          string `json:"xyz_base_url"`
	XYZAttribution      string `json:"xyz_attribution"`
	XYZMaxZoom          int    `json:"xyz_max_zoom"`
}

func (v *MapSettings) validate() error {
	v.XYZBaseURL = strings.TrimRight(strings.TrimSpace(v.XYZBaseURL), "/")
	v.XYZAttribution = strings.TrimSpace(v.XYZAttribution)
	v.TiandituAttribution = strings.TrimSpace(v.TiandituAttribution)
	if v.XYZMaxZoom == 0 {
		v.XYZMaxZoom = 18
	}
	if v.XYZMaxZoom < 2 || v.XYZMaxZoom > 19 {
		return errors.New("自建地图最大缩放级别须为 2–19")
	}
	for _, credit := range []string{v.TiandituAttribution, v.XYZAttribution} {
		if len([]rune(credit)) > 100 || strings.IndexFunc(credit, unicode.IsControl) >= 0 {
			return errors.New("地图署名须为 100 字以内的单行文字")
		}
	}
	if v.XYZBaseURL == "" {
		return nil
	}
	if v.XYZAttribution == "" {
		return errors.New("请填写自建地图的版权署名")
	}
	u, err := url.Parse(v.XYZBaseURL)
	if err != nil || serviceURL(v.XYZBaseURL, true) != nil || len(v.XYZBaseURL) > 1024 ||
		strings.ContainsAny(v.XYZBaseURL, "\\?#{} ") || strings.ContainsAny(u.Path, "\\{}") ||
		strings.IndexFunc(u.Path, unicode.IsControl) >= 0 {
		return errors.New("请填写不含密钥、查询参数或坐标模板的自建地图地址前缀")
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return errors.New("自建地图端口无效")
		}
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && (ip.To4() == nil || !ip.IsPrivate()) {
		return errors.New("自建地图请使用 HTTPS，局域网内可使用 HTTP 加私有 IPv4 地址")
	}
	return nil
}

// Only capabilities needed by the renderer leave the server. The user controls
// the active source locally, independently of the LLM's tool permissions.
func (s *Server) mapCapabilities(v MapSettings) map[string]any {
	return map[string]any{
		"tianditu":             v.TiandituEnabled && strings.TrimSpace(s.toolSecret(tiandituKey)) != "",
		"tianditu_attribution": v.TiandituAttribution,
		"xyz_base_url":         v.XYZBaseURL, "xyz_attribution": v.XYZAttribution, "xyz_max_zoom": v.XYZMaxZoom,
	}
}

func (s *Server) mapKey(ctx context.Context) (string, error) {
	if m := s.Manager; m != nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		if !m.document.Settings.Tools.Maps.TiandituEnabled {
			return "", nil
		}
		return strings.TrimSpace(resolveSecret(m.document, tiandituKey)), nil
	}
	settings, err := s.Store.Settings(ctx)
	if err != nil || !settings.Tools.Maps.TiandituEnabled {
		return "", err
	}
	return strings.TrimSpace(s.toolSecret(tiandituKey)), nil
}

// Fixed WMTS origin, allowlisted layers and numeric coordinates only. Never
// forward client headers or propagate upstream URLs, bodies or errors with tk.
// 服务端代为访问天地图，按图层和瓦片坐标构建请求，避免前端自行拼接服务端密钥。
func (s *Server) tiandituTile(w http.ResponseWriter, r *http.Request) error {
	var layers [2]string
	switch r.PathValue("style") {
	case "street":
		layers = [2]string{"vec", "cva"}
	case "satellite":
		layers = [2]string{"img", "cia"}
	default:
		return httpError{400, "地图样式无效"}
	}
	z, ez := strconv.Atoi(r.PathValue("z"))
	x, ex := strconv.Atoi(r.PathValue("x"))
	y, ey := strconv.Atoi(r.PathValue("y"))
	if ez != nil || ex != nil || ey != nil || z < 2 || z > 18 || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		return httpError{400, "地图坐标超出范围"}
	}
	key, err := s.mapKey(r.Context())
	if err != nil {
		return err
	}
	if key == "" {
		return httpError{503, "请在管理后台的地图服务中启用天地图并设置服务端密钥"}
	}
	select {
	case s.mapSlots <- struct{}{}:
		defer func() { <-s.mapSlots }()
	default:
		return httpError{429, "地图请求过多，请稍后重试"}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	client := &http.Client{Transport: s.mapTransport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	tile := image.NewRGBA(image.Rect(0, 0, 256, 256))
	for _, layer := range layers {
		img, err := tiandituLayer(ctx, client, key, layer, z, x, y)
		if err != nil {
			return err
		}
		draw.Draw(tile, tile.Bounds(), img, img.Bounds().Min, draw.Over)
	}
	w.Header().Set("Content-Type", "image/png")
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	return encoder.Encode(w, tile)
}

func tiandituLayer(ctx context.Context, client *http.Client, key, layer string, z, x, y int) (image.Image, error) {
	query := url.Values{
		"SERVICE": {"WMTS"}, "REQUEST": {"GetTile"}, "VERSION": {"1.0.0"}, "LAYER": {layer},
		"STYLE": {"default"}, "TILEMATRIXSET": {"w"}, "FORMAT": {"tiles"}, "tk": {key},
		"TILEMATRIX": {strconv.Itoa(z)}, "TILEROW": {strconv.Itoa(y)}, "TILECOL": {strconv.Itoa(x)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://t0.tianditu.gov.cn/"+layer+"_w/wmts?"+query.Encode(), nil)
	failure := httpError{502, "天地图未返回有效底图，请检查服务端密钥、权限、配额和网络"}
	if err != nil {
		return nil, failure
	}
	req.Header.Set("User-Agent", "Qiban-Companion/Android-Maps")
	resp, err := client.Do(req)
	if err != nil {
		return nil, failure
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, failure
	}
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return nil, failure
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 256 || cfg.Height != 256 {
		return nil, failure
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, failure
	}
	return img, nil
}
