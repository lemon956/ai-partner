package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"unicode"
)

// Keep user media separate from prompts, robot portraits and configuration files.
type personalProfile struct {
	Name   string `json:"user_name"`
	Avatar string `json:"user_avatar"`
}

func (s *Server) readPersonalProfile(ctx context.Context) (personalProfile, error) {
	var name string
	var avatar []byte
	if s.Manager != nil {
		s.Manager.mu.RLock()
		name = s.Manager.document.Settings.UserName
		s.Manager.mu.RUnlock()
	}
	var fallback string
	err := s.Store.db.QueryRowContext(ctx, "SELECT COALESCE(value->>'user_name',''),user_avatar FROM settings WHERE id=1").Scan(&fallback, &avatar)
	if s.Manager == nil {
		name = fallback
	}
	return personalProfile{name, base64.StdEncoding.EncodeToString(avatar)}, err
}
func (s *Server) personalProfile(w http.ResponseWriter, r *http.Request) error {
	p, err := s.readPersonalProfile(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, p)
	return nil
}

func validUserName(name string) bool {
	return validLength(name, 1, 48) && strings.IndexFunc(name, unicode.IsControl) < 0 && !strings.ContainsAny(name, "\u2028\u2029")
}

// 用户名称既用于个人资料展示，也可能作为机器人的默认称呼，修改时需兼顾已有的单独设置。
func (s *Server) renameUser(ctx context.Context, name string, previous *string) error {
	if !validUserName(name) {
		return httpError{422, "名称需要 1 到 48 个字符，不能包含换行或控制字符。"}
	}
	conflict := httpError{409, "名称已在其他设备修改，请刷新后重试。"}
	if m := s.Manager; m != nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		if previous != nil && *previous != m.document.Settings.UserName {
			return conflict
		}
		// Only modify the name on a fresh copy, never accept client-supplied settings.
		doc := cloneDocument(m.document)
		doc.Settings.UserName = name
		if err := m.saveLocked(doc, m.revision); err != nil {
			return configError(err)
		}
		return nil
	}
	result, err := s.Store.db.ExecContext(ctx, `UPDATE settings SET value=jsonb_set(value,'{user_name}',to_jsonb($1::text))
        WHERE id=1 AND ($2::text IS NULL OR COALESCE(value->>'user_name','')=$2)`, name, previous)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return conflict
	}
	return nil
}

// Each action updates one field. An empty avatar restores the generated initials.
func (s *Server) updatePersonalProfile(w http.ResponseWriter, r *http.Request) error {
	var patch struct {
		Name     *string `json:"user_name"`
		Previous *string `json:"previous_name"`
		Avatar   *string `json:"user_avatar"`
	}
	if err := readInput(w, r, &patch); err != nil {
		return err
	}
	if (patch.Name == nil) == (patch.Avatar == nil) || (patch.Avatar != nil && patch.Previous != nil) {
		return httpError{422, "请单独更新名称或头像。"}
	}
	if patch.Name != nil {
		if err := s.renameUser(r.Context(), strings.TrimSpace(*patch.Name), patch.Previous); err != nil {
			return err
		}
	} else {
		data, err := avatarJPEG(*patch.Avatar)
		if err != nil {
			return err
		}
		if _, err = s.Store.db.ExecContext(r.Context(), "UPDATE settings SET user_avatar=$1 WHERE id=1", data); err != nil {
			return err
		}
	}
	return s.personalProfile(w, r)
}

// 统一处理上传头像的解码与 JPEG 输出，使不同客户端读取一致的图片格式。
func avatarJPEG(encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, nil
	}
	invalid := httpError{422, "请使用 2 MiB 以内的 JPEG 或 PNG 图片。"}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) > 2<<20 {
		return nil, invalid
	}
	info, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") {
		return nil, invalid
	}
	if info.Width < 1 || info.Height < 1 || info.Width > 4096 || info.Height > 4096 || info.Width*info.Height > 8_000_000 {
		return nil, httpError{422, "图片像素过大，请先缩小后再试。"}
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, invalid
	}
	// Area average over the center square, compositing transparency onto white.
	// JPEG re-encoding also strips EXIF, GPS data and original file metadata.
	side := min(info.Width, info.Height)
	size := min(256, side)
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	origin := image.Pt((info.Width-side)/2, (info.Height-side)/2)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var red, green, blue, count uint32
			for sy := y * side / size; sy < (y+1)*side/size; sy++ {
				for sx := x * side / size; sx < (x+1)*side/size; sx++ {
					r, g, b, a := src.At(origin.X+sx, origin.Y+sy).RGBA()
					red += r + 65535 - a
					green += g + 65535 - a
					blue += b + 65535 - a
					count++
				}
			}
			dst.SetRGBA(x, y, color.RGBA{uint8(red / count >> 8), uint8(green / count >> 8), uint8(blue / count >> 8), 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 88}); err != nil {
		return nil, invalid
	}
	return out.Bytes(), nil
}
