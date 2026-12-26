package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

type protocolContextKey struct{}
type protocolCallContext struct{ Profile Profile }

func pointerParts(path string) []string {
	if path == "" {
		return nil
	}
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for i := range parts {
		parts[i] = strings.ReplaceAll(strings.ReplaceAll(parts[i], "~1", "/"), "~0", "~")
	}
	return parts
}
func jsonPointer(doc any, path string) (any, bool) { return pointerGet(doc, pointerParts(path)) }

// 以 JSON 指针定位嵌套字段，支持在统一请求和供应商结构之间映射值。
func pointerGet(doc any, parts []string) (any, bool) {
	if len(parts) == 0 {
		return doc, true
	}
	key := parts[0]
	switch v := doc.(type) {
	case map[string]any:
		value, ok := v[key]
		if !ok {
			return nil, false
		}
		return pointerGet(value, parts[1:])
	case []any:
		if key == "*" {
			out := []any{}
			for _, item := range v {
				value, ok := pointerGet(item, parts[1:])
				if !ok {
					return nil, false
				}
				out = append(out, value)
			}
			return out, true
		}
		index, err := strconv.Atoi(key)
		if err != nil || index < 0 || index >= len(v) {
			return nil, false
		}
		return pointerGet(v[index], parts[1:])
	}
	return nil, false
}
func pointerSet(doc any, parts []string, value any, remove bool) any {
	if len(parts) == 0 {
		if remove {
			return nil
		}
		return value
	}
	key := parts[0]
	if values, ok := doc.([]any); ok {
		index, err := strconv.Atoi(key)
		if err != nil || index < 0 || index > 10000 {
			return doc
		}
		for len(values) <= index {
			values = append(values, nil)
		}
		values[index] = pointerSet(values[index], parts[1:], value, remove)
		return values
	}
	values, ok := doc.(map[string]any)
	if !ok {
		if _, err := strconv.Atoi(key); err == nil {
			return pointerSet([]any{}, parts, value, remove)
		}
		values = map[string]any{}
	}
	if remove && len(parts) == 1 {
		delete(values, key)
	} else {
		values[key] = pointerSet(values[key], parts[1:], value, remove)
	}
	return values
}
func validJSONPointer(path string) bool {
	return (path == "" || strings.HasPrefix(path, "/")) && len(path) < 1024 && len(pointerParts(path)) < 40 && !strings.ContainsAny(path, "\r\n\x00")
}
func transformEmpty(t JSONTransform) bool {
	return !t.OnlyMapped && len(t.Copy)+len(t.Move)+len(t.Set)+len(t.Remove)+len(t.Values) == 0
}

// 按配置执行字段转换，区分缺失字段、空值和有效的零值，避免错误覆盖默认参数。
func transformJSON(raw []byte, t JSONTransform, bindings map[string]any) ([]byte, error) {
	if transformEmpty(t) {
		return raw, nil
	}
	var source any
	if json.Unmarshal(raw, &source) != nil {
		return nil, ProviderError("兼容映射需要有效 JSON")
	}
	var result any
	if t.OnlyMapped {
		result = map[string]any{}
	} else {
		_ = json.Unmarshal(raw, &result)
	}
	// Every source read uses the original document, independent of map iteration order.
	for _, dest := range sortedKeys(t.Copy) {
		path := t.Copy[dest]
		if value, ok := jsonPointer(source, path); ok {
			result = pointerSet(result, pointerParts(dest), cloneJSONValue(value), false)
		}
	}
	for _, path := range sortedKeys(t.Move) {
		result = pointerSet(result, pointerParts(path), nil, true)
	}
	for _, path := range sortedKeys(t.Move) {
		if value, ok := jsonPointer(source, path); ok {
			result = pointerSet(result, pointerParts(t.Move[path]), cloneJSONValue(value), false)
		}
	}
	for _, path := range sortedKeys(t.Set) {
		value := t.Set[path]
		resolved, err := resolveTemplate(value, bindings)
		if err != nil {
			return nil, err
		}
		result = pointerSet(result, pointerParts(path), resolved, false)
	}
	for _, path := range t.Remove {
		result = pointerSet(result, pointerParts(path), nil, true)
	}
	for _, path := range sortedKeys(t.Values) {
		mapping := t.Values[path]
		if value, ok := jsonPointer(result, path); ok {
			key := fmt.Sprint(value)
			if replacement, exists := mapping[key]; exists {
				result = pointerSet(result, pointerParts(path), replacement, false)
			}
		}
	}
	return json.Marshal(result)
}

// 将模板中的引用替换为上下文内的实际值，处理对象、数组和单个字段的不同结构。
func resolveTemplate(value any, bindings map[string]any) (any, error) {
	switch v := value.(type) {
	case string:
		if strings.HasPrefix(v, "{{") && strings.HasSuffix(v, "}}") && strings.Count(v, "{{") == 1 {
			key := strings.TrimSpace(v[2 : len(v)-2])
			data, ok := jsonPointer(bindings, "/"+strings.ReplaceAll(key, ".", "/"))
			if !ok {
				return nil, fmt.Errorf("兼容模板引用不存在：%s", key)
			}
			return data, nil
		}
		return resolveStringTemplate(v, bindings, func(v any) string { return fmt.Sprint(v) })

	case map[string]any:
		out := map[string]any{}
		for k, item := range v {
			converted, err := resolveTemplate(item, bindings)
			if err != nil {
				return nil, err
			}
			out[k] = converted
		}
		return out, nil
	case []any:
		out := []any{}
		for _, item := range v {
			converted, err := resolveTemplate(item, bindings)
			if err != nil {
				return nil, err
			}
			out = append(out, converted)
		}
		return out, nil
	default:
		return value, nil
	}
}
func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
func cloneJSONValue(value any) any {
	raw, _ := json.Marshal(value)
	var clone any
	_ = json.Unmarshal(raw, &clone)
	return clone
}

// Only the template itself is parsed; values containing braces remain literal data.
func resolveStringTemplate(template string, bindings map[string]any, format func(any) string) (string, error) {
	var out strings.Builder
	for {
		start := strings.Index(template, "{{")
		if start < 0 {
			out.WriteString(template)
			return out.String(), nil
		}
		out.WriteString(template[:start])
		rest := template[start+2:]
		end := strings.Index(rest, "}}")
		if end < 0 {
			return "", errors.New("兼容模板未闭合")
		}
		key := strings.TrimSpace(rest[:end])
		value, ok := jsonPointer(bindings, "/"+strings.ReplaceAll(key, ".", "/"))
		if !ok {
			return "", fmt.Errorf("兼容模板引用不存在：%s", key)
		}
		out.WriteString(format(value))
		template = rest[end+2:]
	}
}
func resolvePathTemplate(template string, bindings map[string]any) (string, error) {
	return resolveStringTemplate(template, bindings, func(value any) string {
		part := fmt.Sprint(value)
		if part == "." || part == ".." {
			return strings.ReplaceAll(part, ".", "%2E")
		}
		return url.PathEscape(part)
	})
}
func validateWireCompatibility(w WireCompatibility) error {
	if w.GRPC != nil {
		if _, err := grpcDescriptors(w.GRPC.DescriptorSet); err != nil {
			return err
		}
		if w.Method != "" && w.Method != "POST" || len(w.Query) > 0 || len(w.MultipartFields) > 0 {
			return errors.New("gRPC 使用 POST RPC 方法与 Metadata，不使用 URL Query 或 multipart")
		}
		if !validJSONPointer(w.GRPC.IncomingItems) || len(w.GRPC.OutgoingByType) > 32 {
			return errors.New("gRPC 分项结果路径或事件映射数量无效")
		}
		for name, transform := range w.GRPC.OutgoingByType {
			if len(name) == 0 || len(name) > 128 || strings.ContainsAny(name, "\r\n\x00") {
				return errors.New("gRPC 事件名无效")
			}
			if err := validateWireCompatibility(WireCompatibility{Request: transform}); err != nil {
				return err
			}
		}
	}
	if w.Method != "" && !containsString([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, w.Method) {
		return errors.New("HTTP 方法无效")
	}
	if w.Path != "" && (!strings.HasPrefix(w.Path, "/") || strings.HasPrefix(w.Path, "//") || strings.ContainsAny(w.Path, "?#\r\n\x00")) {
		return errors.New("兼容请求路径须以 / 开头")
	}
	for _, t := range []JSONTransform{w.Request, w.Response, w.OutgoingEvents, w.IncomingEvents} {
		for dest, src := range t.Copy {
			if !validJSONPointer(dest) || !validJSONPointer(src) {
				return errors.New("字段映射须使用 JSON Pointer")
			}
		}
		for src, dest := range t.Move {
			if !validJSONPointer(src) || !validJSONPointer(dest) {
				return errors.New("字段映射路径无效")
			}
		}
		for path := range t.Set {
			if !validJSONPointer(path) {
				return errors.New("模板字段路径无效")
			}
		}
		for _, path := range t.Remove {
			if !validJSONPointer(path) {
				return errors.New("删除字段路径无效")
			}
		}
		for path := range t.Values {
			if !validJSONPointer(path) {
				return errors.New("枚举映射路径无效")
			}
		}
	}
	for name, value := range w.Headers {
		if !validHTTPHeaderName(name) || strings.ContainsAny(value, "\r\n\x00") || containsString([]string{"host", "connection", "content-length", "transfer-encoding"}, strings.ToLower(name)) {
			return errors.New("兼容 Header 无效")
		}
	}
	if w.StreamFormat != "" && !containsString([]string{"sse", "ndjson"}, w.StreamFormat) {
		return errors.New("尚未实现此事件封装")
	}
	return nil
}
func (p *CompatibleProvider) protocolBindings(v Profile, request *http.Request) map[string]any {
	parameters := map[string]any{}
	media := map[string]any{}
	if v.resolvedOperation != nil {
		raw, _ := json.Marshal(v.resolvedOperation.Parameters)
		_ = json.Unmarshal(raw, &parameters)
		raw, _ = json.Marshal(v.resolvedOperation.Media)
		_ = json.Unmarshal(raw, &media)
	}
	id := request.Header.Get("X-Api-Request-Id")
	if id == "" {
		id = identifier()
	}
	return map[string]any{"model_id": parameters["model_id"], "resource_id": parameters["resource_id"], "voice_id": v.Voice, "language": v.Language, "parameters": parameters, "media": media, "request_id": id, "secret": p.modelSecret(v)}
}

// 在发送前应用路径、头部和请求体映射，协议内部仍使用统一字段。
func (p *CompatibleProvider) prepareProtocolRequest(r *http.Request) (WireCompatibility, error) {
	call, ok := r.Context().Value(protocolContextKey{}).(protocolCallContext)
	if !ok {
		return WireCompatibility{}, nil
	}
	w := call.Profile.definition().Wire
	b := p.protocolBindings(call.Profile, r)
	if w.Method != "" {
		r.Method = w.Method
	}
	if w.Path != "" {
		path, err := resolvePathTemplate(w.Path, b)
		if err != nil {
			return w, err
		}
		base, err := url.Parse(call.Profile.BaseURL)
		if err != nil {
			return w, err
		}
		u, err := url.Parse(fmt.Sprint(path))
		if err != nil || u.Host != "" || u.Scheme != "" {
			return w, errors.New("兼容路径不能改变请求主机")
		}
		escapedPrefix := strings.TrimRight(base.EscapedPath(), "/")
		base.Path = strings.TrimRight(base.Path, "/") + u.Path
		base.RawPath = escapedPrefix + u.EscapedPath()
		base.RawQuery = r.URL.RawQuery
		r.URL = base
	}
	for name, template := range w.Headers {
		value, err := resolveTemplate(template, b)
		if err != nil {
			return w, err
		}
		text := fmt.Sprint(value)
		if strings.ContainsAny(text, "\r\n\x00") {
			return w, errors.New("兼容 Header 内容无效")
		}
		r.Header.Set(name, text)
	}
	query := r.URL.Query()
	for key, template := range w.Query {
		value, err := resolveTemplate(template, b)
		if err != nil {
			return w, err
		}
		query.Set(key, fmt.Sprint(value))
	}
	r.URL.RawQuery = query.Encode()
	kind, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if a := call.Profile.auth; a != nil && a.Type == "body_api_key" {
		if kind != "application/json" {
			return w, ProviderError("正文鉴权目前适用于 JSON 请求")
		}
		w.Request.Set = mergeJSONObject(w.Request.Set, map[string]any{a.Name: a.Prefix + p.modelSecret(call.Profile)})
	}
	if r.Body != nil && r.Body != http.NoBody && (!transformEmpty(w.Request) && kind == "application/json" || len(w.MultipartFields) > 0 && kind == "multipart/form-data") {
		raw, err := io.ReadAll(io.LimitReader(r.Body, (32<<20)+1))
		r.Body.Close()
		if err != nil {
			return w, err
		}
		if len(raw) > 32<<20 {
			return w, ProviderError("兼容请求超过大小上限")
		}
		if kind == "application/json" {
			raw, err = transformJSON(raw, w.Request, b)
		} else {
			var buf bytes.Buffer
			writer := multipart.NewWriter(&buf)
			reader := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
			for {
				part, e := reader.NextPart()
				if e == io.EOF {
					break
				}
				if e != nil {
					return w, e
				}
				name := part.FormName()
				if next, exists := w.MultipartFields[name]; exists {
					name = next
				}
				header := textproto.MIMEHeader(http.Header(part.Header).Clone())
				disposition := map[string]string{"name": name}
				if part.FileName() != "" {
					disposition["filename"] = part.FileName()
				}
				header.Set("Content-Disposition", mime.FormatMediaType("form-data", disposition))
				target, e := writer.CreatePart(header)
				if e != nil {
					return w, e
				}
				if _, e = io.Copy(target, part); e != nil {
					return w, e
				}
			}
			writer.Close()
			raw = buf.Bytes()
			r.Header.Set("Content-Type", writer.FormDataContentType())
		}
		if err != nil {
			return w, err
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		r.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(raw)), nil }
	}
	if err := p.authorizeDynamic(r, call.Profile); err != nil {
		return w, err
	}
	return w, nil
}

// 将供应商响应还原成适配器预期的结构，使后续解析和用量采集能够复用。
func normalizeProtocolResponse(r *http.Response, w WireCompatibility) (*http.Response, error) {
	for dest, src := range w.ResponseHeaders {
		r.Header.Set(dest, r.Header.Get(src))
	}
	if transformEmpty(w.Response) || r.StatusCode < 200 || r.StatusCode >= 300 {
		return r, nil
	}
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if kind != "application/json" && !strings.HasSuffix(kind, "+json") {
		return r, nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, (32<<20)+1))
	r.Body.Close()
	if err != nil || len(raw) > 32<<20 {
		return nil, ProviderError("兼容响应超过大小上限")
	}
	raw, err = transformJSON(raw, w.Response, nil)
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	r.ContentLength = int64(len(raw))
	r.Header.Del("Content-Length")
	return r, nil
}
func protocolContext(ctx context.Context, p Profile) context.Context {
	return context.WithValue(ctx, protocolContextKey{}, protocolCallContext{p})
}
