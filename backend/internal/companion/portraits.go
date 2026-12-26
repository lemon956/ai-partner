package companion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const portraitLimit = 100 << 20

var portraitID = regexp.MustCompile("^[a-f0-9]{64}$")

type portraitMeta struct {
	Frame string `json:"frame,omitempty"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Size  int    `json:"size"`
}

// The editor packs JSON glTF and archives into a self-contained binary before
// upload. Never unpack archives or resolve resource URLs on the server.
// 先检查模型容器和格式信息，再交给客户端渲染器解析骨骼、表情及动作支持情况。
func portraitFormat(b []byte) bool {
	if len(b) > portraitLimit || len(b) == 0 {
		return false
	}
	if bytes.HasPrefix(b, []byte("glTF")) {
		if len(b) < 28 {
			return false
		}
		u := func(i int) int { return int(binary.LittleEndian.Uint32(b[i:])) }
		n := u(12)
		if u(4) != 2 || u(8) != len(b) || n > 8<<20 || n+28 > len(b) || u(16) != 0x4e4f534a || u(n+24) != 0x004e4942 || u(n+20) != len(b)-n-28 {
			return false
		}
		var doc struct {
			Asset   struct{ Version string }
			Buffers []struct {
				URI        string
				ByteLength int
			}
			BufferViews []struct{ Buffer, ByteOffset, ByteLength int }
			Images      []struct {
				URI, MimeType string
				BufferView    *int
			}
			Nodes, Meshes, Scenes []json.RawMessage
			ExtensionsUsed        []string
		}
		if json.Unmarshal(b[20:20+n], &doc) != nil || doc.Asset.Version != "2.0" || len(doc.Buffers) != 1 || doc.Buffers[0].URI != "" || doc.Buffers[0].ByteLength <= 0 || doc.Buffers[0].ByteLength > u(n+20) || len(doc.Scenes) == 0 || len(doc.Meshes) == 0 || len(doc.Meshes) > 4096 || len(doc.Nodes) == 0 || len(doc.Nodes) > 8192 {
			return false
		}
		for _, v := range doc.BufferViews {
			if v.Buffer != 0 || v.ByteOffset < 0 || v.ByteLength < 1 || v.ByteLength > doc.Buffers[0].ByteLength-v.ByteOffset {
				return false
			}
		}
		for _, img := range doc.Images {
			if img.URI != "" || img.BufferView == nil || *img.BufferView < 0 || *img.BufferView >= len(doc.BufferViews) || (img.MimeType != "image/png" && img.MimeType != "image/jpeg") {
				return false
			}
		}
		for _, ext := range doc.ExtensionsUsed {
			switch ext {
			case "KHR_draco_mesh_compression", "EXT_meshopt_compression", "KHR_texture_basisu", "EXT_mesh_gpu_instancing":
				return false
			}
		}
		return true
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return false
	}
	vertices, triangles := 0, 0
	for line := range strings.Lines(strings.TrimPrefix(string(b), "\ufeff")) {
		line, _, _ = strings.Cut(line, "#")
		if len(line) > 65536 {
			return false
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "v":
			if len(fields) < 4 {
				return false
			}
			vertices++
		case "f":
			if len(fields) < 4 {
				return false
			}
			triangles += len(fields) - 3
		case "o", "g", "vt", "vn", "mtllib", "usemtl", "s":
		default:
			return false
		}
	}
	return vertices >= 3 && triangles > 0 && triangles <= 2000000
}

// 自定义形象由后台保存，移动端通过绑定标识按需获取，避免把所有模型打进安装包。
func (s *Server) uploadPortrait(w http.ResponseWriter, r *http.Request) error {
	if r.Header.Get("Content-Type") != "application/octet-stream" {
		return httpError{415, "请提交模型文件"}
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if !validLength(name, 1, 120) || strings.ContainsAny(name, "/\\\r\n\x00") {
		return httpError{422, "请检查形象文件名"}
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, portraitLimit))
	if err != nil {
		return httpError{413, "模型文件超过 100 MiB 或上传中断"}
	}
	if !portraitFormat(data) {
		return httpError{422, "请检查模型结构及内嵌资源，或重新导出 GLB"}
	}
	id := fmt.Sprintf("%x", sha256.Sum256(data))
	var saved string
	err = s.Store.db.QueryRowContext(r.Context(), `INSERT INTO call_portraits(id,name,content) VALUES($1,$2,$3)
 ON CONFLICT(id) DO UPDATE SET name=call_portraits.name RETURNING name`, id, name, data).Scan(&saved)
	if err != nil {
		return err
	}
	writeJSON(w, 200, portraitMeta{ID: id, Name: saved, Size: len(data)})
	return nil
}
func (s *Server) portraitLibrary(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Store.db.QueryContext(r.Context(), "SELECT id,name,octet_length(content) FROM call_portraits ORDER BY created_at DESC")
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []portraitMeta{}
	for rows.Next() {
		var m portraitMeta
		if err = rows.Scan(&m.ID, &m.Name, &m.Size); err != nil {
			return err
		}
		list = append(list, m)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}
func (s *Server) boundPortrait(r *http.Request) (RobotProfile, error) {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return RobotProfile{}, err
	}
	for _, bot := range settings.robotProfiles() {
		if bot.Enabled && bot.ID == r.PathValue("bot") {
			return bot, nil
		}
	}
	return RobotProfile{}, httpError{404, "机器人未启用或不存在"}
}
func (s *Server) portraitInfo(w http.ResponseWriter, r *http.Request) error {
	bot, err := s.boundPortrait(r)
	if err != nil {
		return err
	}
	id := bot.PortraitID
	m := portraitMeta{ID: id, Name: "小芽", Frame: bot.PortraitFrame}
	if id != "" {
		err = s.Store.db.QueryRowContext(r.Context(), "SELECT name,octet_length(content) FROM call_portraits WHERE id=$1", id).Scan(&m.Name, &m.Size)
		if errors.Is(err, sql.ErrNoRows) {
			return httpError{404, "后台形象文件不存在，请重新上传"}
		}
		if err != nil {
			return err
		}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, m)
	return nil
}
func (s *Server) portraitData(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("asset")
	if r.PathValue("bot") != "" {
		current, err := s.boundPortrait(r)
		if err != nil {
			return err
		}
		if current.PortraitID == "" || id != current.PortraitID {
			return httpError{404, "形象已更换，请重新同步"}
		}
	}
	var data []byte
	err := s.Store.db.QueryRowContext(r.Context(), "SELECT content FROM call_portraits WHERE id=$1", id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{404, "形象不存在"}
	}
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	_, err = w.Write(data)
	return err
}
func (s *Server) checkPortraits(ctx context.Context, bots []RobotProfile) error {
	for _, bot := range bots {
		if bot.PortraitID != "" {
			var exists bool
			if err := s.Store.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM call_portraits WHERE id=$1)", bot.PortraitID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return httpError{422, "请为「" + bot.Name + "」重新选择有效的通话形象"}
			}
		}
	}
	return nil
}

// 删除操作需要核对形象引用，防止机器人配置继续指向不存在的资源。
func (s *Server) deletePortrait(w http.ResponseWriter, r *http.Request) error {
	s.portraitMu.Lock()
	defer s.portraitMu.Unlock()
	id := r.PathValue("asset")
	if !portraitID.MatchString(id) {
		return httpError{404, "形象不存在"}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	for _, bot := range settings.robotProfiles() {
		if bot.PortraitID == id {
			return httpError{409, "请先解除「" + bot.Name + "」的形象绑定并保存配置"}
		}
	}
	if _, err = s.Store.db.ExecContext(r.Context(), "DELETE FROM call_portraits WHERE id=$1", id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

// A user can share a hardware preset from the mobile preview. A zero texture
// limit means WebGL was unavailable, so the editor should only estimate by RAM.
type portraitDevice struct {
	Platform   string `json:"platform"`
	Model      string `json:"model"`
	RAM        int    `json:"ram_mib"`
	MaxTexture int    `json:"max_texture"`
}

// 记录设备信息供后台评估模型在不同手机上的展示开销。
func (s *Server) savePortraitDevice(w http.ResponseWriter, r *http.Request) error {
	var d portraitDevice
	if err := readInput(w, r, &d); err != nil {
		return err
	}
	d.Model = strings.Join(strings.Fields(d.Model), " ")
	if (d.Platform != "Android" && d.Platform != "HarmonyOS") || d.Model == "" || utf8.RuneCountInString(d.Model) > 96 ||
		strings.IndexFunc(d.Model, unicode.IsControl) >= 0 || d.RAM < 512 || d.RAM > 131072 ||
		d.MaxTexture < 0 || d.MaxTexture > 65536 || (d.MaxTexture != 0 && (d.MaxTexture < 512 || d.MaxTexture&(d.MaxTexture-1) != 0)) {
		return httpError{422, "请检查手机型号、系统内存和贴图尺寸上限"}
	}
	s.portraitMu.Lock()
	defer s.portraitMu.Unlock()
	ctx := r.Context()
	tx, err := s.Store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO portrait_devices(platform,model,ram_mib,max_texture)
 VALUES ($1,$2,$3,$4) ON CONFLICT (platform,model,ram_mib) DO UPDATE
 SET max_texture=excluded.max_texture, updated_at=now()`, d.Platform, d.Model, d.RAM, d.MaxTexture)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM portrait_devices WHERE (platform,model,ram_mib) IN
 (SELECT platform,model,ram_mib FROM portrait_devices ORDER BY updated_at DESC,platform,model,ram_mib OFFSET 12)`); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, 200, d)
	return nil
}

func (s *Server) portraitDevices(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Store.db.QueryContext(r.Context(), `SELECT platform,model,ram_mib,max_texture FROM portrait_devices
 ORDER BY updated_at DESC,platform,model,ram_mib LIMIT 12`)
	if err != nil {
		return err
	}
	defer rows.Close()
	devices := []portraitDevice{}
	for rows.Next() {
		var d portraitDevice
		if err = rows.Scan(&d.Platform, &d.Model, &d.RAM, &d.MaxTexture); err != nil {
			return err
		}
		devices = append(devices, d)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, devices)
	return nil
}
