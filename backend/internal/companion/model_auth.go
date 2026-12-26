package companion

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsv4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

type cachedCredential struct {
	token     string
	refreshAt time.Time
}

// 记录同一凭据正在进行的刷新，多个并发请求可等待同一份结果。
type credentialRefresh struct {
	done  chan struct{}
	token string
	err   error
}

var signingComponent = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)

func requestFailure(ctx context.Context, err error, fallback string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var known ProviderError
	if errors.As(err, &known) {
		return err
	}
	return ProviderError(fallback)
}

func validateDynamicAuth(a EndpointAuth) error {
	for _, ref := range []string{a.AccessKeyRef, a.SessionTokenRef, a.ClientIDRef} {
		if ref != "" && !keyReferencePattern.MatchString(ref) {
			return errors.New("鉴权凭据引用须以 PARTNER_MODEL_ 开头")
		}
	}
	switch a.Type {
	case "oauth2_client_credentials":
		u, err := url.Parse(a.TokenURL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(a.TokenURL) > 2048 {
			return errors.New("OAuth 令牌地址须为无凭据与查询参数的 HTTP(S) 地址")
		}
		if a.ClientIDRef == "" || a.SecretRef == "" || !containsString([]string{"", "basic", "body"}, a.ClientAuth) {
			return errors.New("OAuth 需要客户端 ID、Secret 引用及 basic/body 客户端鉴权方式")
		}
		if len(a.Scopes) > 32 {
			return errors.New("OAuth scope 数量过多")
		}
		for _, scope := range a.Scopes {
			if len(scope) > 512 || strings.ContainsAny(scope, "\r\n\x00") {
				return errors.New("OAuth scope 无效")
			}
		}
		if a.Header != "" && !validHTTPHeaderName(a.Header) {
			return errors.New("令牌 Header 名称无效")
		}
	case "aws_sigv4":
		if a.AccessKeyRef == "" || a.SecretRef == "" || !signingComponent.MatchString(a.Region) || !signingComponent.MatchString(a.Service) {
			return errors.New("SigV4 需要 Access Key、Secret 引用、区域及服务名称")
		}
	case "hmac":
		h := a.HMAC
		if a.SecretRef == "" || h == nil || h.Canonical == "" || len(h.Canonical) > 8192 || len(h.Value) > 8192 {
			return errors.New("HMAC 需要密钥引用及有效的待签名模板")
		}
		if !containsString([]string{"", "sha256", "sha1", "sha512"}, h.Algorithm) || !containsString([]string{"", "base64", "hex"}, h.Encoding) || !containsString([]string{"", "none", "base64"}, h.ValueEncoding) || !containsString([]string{"", "header", "query"}, h.Target) {
			return errors.New("HMAC 算法、编码或输出位置无效")
		}
		if h.Target == "query" {
			if a.Name == "" || len(a.Name) > 128 || strings.ContainsAny(a.Name, "\r\n\x00") {
				return errors.New("HMAC 查询参数名称无效")
			}
		} else if !validHTTPHeaderName(a.Header) {
			return errors.New("HMAC Header 名称无效")
		}
		if h.DateHeader != "" && !validHTTPHeaderName(h.DateHeader) {
			return errors.New("HMAC 日期 Header 无效")
		}
		if len(h.DateQuery) > 128 || len(h.DateFormat) > 256 || strings.ContainsAny(h.DateQuery+h.DateFormat, "\r\n\x00") {
			return errors.New("HMAC 日期字段无效")
		}
	}
	return nil
}

func (p *CompatibleProvider) resolveCredential(ref string) string {
	if ref == "" {
		return ""
	}
	if p.ResolveSecret != nil {
		return p.ResolveSecret(ref)
	}
	return os.Getenv(ref)
}

// 先核对认证所需的各项引用是否可用，供模型候选过滤和配置诊断共用。
func (p *CompatibleProvider) credentialsReady(v Profile) bool {
	if v.route != nil {
		for _, m := range v.route.members {
			if p.credentialsReady(m.profile) {
				return true
			}
		}
		return false
	}
	if v.auth == nil {
		return !requiresModelSecret(v) || p.modelSecret(v) != ""
	}
	if v.auth.Type == "none" {
		return true
	}
	refs := v.auth.SecretReferences()
	if len(refs) == 0 {
		return !requiresModelSecret(v)
	}
	for _, ref := range refs {
		if p.resolveCredential(ref) == "" {
			return false
		}
	}
	return true
}

func (p *CompatibleProvider) modelKeyConfigured(v Profile) bool {
	if v.auth == nil {
		return v.APIKeyEnv != "" && p.modelSecret(v) != ""
	}
	return v.auth.Type != "none" && p.credentialsReady(v)
}

func endpointCredentialReferences(e ModelEndpoint) []string {
	refs := inferenceReferences(e)
	if b := e.Billing; b != nil {
		for _, name := range []string{b.AccessRef, b.KeyRef} {
			if name != "" {
				refs = append(refs, name)
			}
		}
	}
	return refs
}

func inferenceReferences(e ModelEndpoint) []string {
	if e.Auth != nil {
		return e.Auth.SecretReferences()
	}
	if e.APIKeyEnv != "" {
		return []string{e.APIKeyEnv}
	}
	return nil
}

// Include all referenced credential values in identity-sensitive cache keys,
// without adding those values to configuration, task snapshots or diagnostics.
func (p *CompatibleProvider) credentialIdentity(v Profile) string {
	if v.auth == nil || !containsString([]string{"oauth2_client_credentials", "aws_sigv4", "hmac"}, v.auth.Type) {
		return p.modelSecret(v)
	}
	values := []string{}
	for _, ref := range v.auth.SecretReferences() {
		values = append(values, ref, p.resolveCredential(ref))
	}
	raw, _ := json.Marshal(values)
	return digest(raw)
}

// 按端点的认证类型补充实际请求头。请求方法、地址和请求体都应在签名前确定。
func (p *CompatibleProvider) authorizeDynamic(r *http.Request, v Profile) error {
	a := v.auth
	if a == nil || !containsString([]string{"oauth2_client_credentials", "aws_sigv4", "hmac"}, a.Type) {
		return nil
	}
	if err := validateDynamicAuth(*a); err != nil {
		return ProviderError(err.Error())
	}
	if !p.credentialsReady(v) {
		return ProviderError("动态鉴权的凭据尚未配置，请核对连接中的密钥引用。")
	}
	switch a.Type {
	case "oauth2_client_credentials":
		token, err := p.clientCredentialToken(r.Context(), *a)
		if err != nil {
			return err
		}
		name, prefix := a.Header, a.Prefix
		if name == "" {
			name = "Authorization"
		}
		if prefix == "" {
			prefix = "Bearer "
		}
		r.Header.Set(name, prefix+token)
	case "aws_sigv4":
		body, err := signingBody(r)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		credentials := aws.Credentials{AccessKeyID: p.resolveCredential(a.AccessKeyRef), SecretAccessKey: p.resolveCredential(a.SecretRef), SessionToken: p.resolveCredential(a.SessionTokenRef)}
		if err := awsv4.NewSigner().SignHTTP(r.Context(), credentials, r, hex.EncodeToString(sum[:]), a.Service, a.Region, time.Now().UTC()); err != nil {
			return ProviderError("请求签名失败，请检查签名配置。")
		}
	case "hmac":
		return p.signHMAC(r, *a, time.Now().UTC())
	}
	return nil
}

func signingBody(r *http.Request) ([]byte, error) {
	if r.Body == nil || r.Body == http.NoBody {
		return nil, nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, (32<<20)+1))
	r.Body.Close()
	if err != nil || len(raw) > 32<<20 {
		return nil, ProviderError("待签名请求中断或超过 32 MiB。")
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	r.ContentLength = int64(len(raw))
	r.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(raw)), nil }
	return raw, nil
}

// 获取可复用的客户端凭据令牌，缓存按凭据身份隔离，失效后重新申请。
func (p *CompatibleProvider) clientCredentialToken(ctx context.Context, a EndpointAuth) (string, error) {
	config, _ := json.Marshal(a)
	key := digest(append(config, []byte("\x00"+p.resolveCredential(a.ClientIDRef)+"\x00"+p.resolveCredential(a.SecretRef))...))
	p.authMu.Lock()
	if entry, ok := p.tokens[key]; ok && time.Now().Before(entry.refreshAt) {
		p.authMu.Unlock()
		return entry.token, nil
	}
	if running, ok := p.refreshes[key]; ok {
		p.authMu.Unlock()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-running.done:
			return running.token, running.err
		}
	}
	if p.refreshes == nil {
		p.refreshes = map[string]*credentialRefresh{}
	}
	running := &credentialRefresh{done: make(chan struct{})}
	p.refreshes[key] = running
	p.authMu.Unlock()
	token, expiry, err := p.fetchClientCredentialToken(ctx, a)
	p.authMu.Lock()
	if err == nil && !expiry.IsZero() {
		if p.tokens == nil {
			p.tokens = map[string]cachedCredential{}
		}
		if len(p.tokens) >= 128 {
			for old := range p.tokens {
				delete(p.tokens, old)
				break
			}
		}
		p.tokens[key] = cachedCredential{token: token, refreshAt: expiry}
	}
	running.token, running.err = token, err
	delete(p.refreshes, key)
	close(running.done)
	p.authMu.Unlock()
	return token, err
}

func (p *CompatibleProvider) fetchClientCredentialToken(ctx context.Context, a EndpointAuth) (string, time.Time, error) {
	client := *p.Client
	client.Timeout = 15 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &client)
	style := oauth2.AuthStyleInHeader
	if a.ClientAuth == "body" {
		style = oauth2.AuthStyleInParams
	}
	config := clientcredentials.Config{ClientID: p.resolveCredential(a.ClientIDRef), ClientSecret: p.resolveCredential(a.SecretRef), TokenURL: a.TokenURL, Scopes: a.Scopes, AuthStyle: style}
	token, err := config.Token(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return "", time.Time{}, ctx.Err()
		}
		return "", time.Time{}, ProviderError("OAuth 令牌获取失败，请核对令牌地址、客户端凭据与 scope。")
	}
	if token.AccessToken == "" || len(token.AccessToken) > 16384 || strings.ContainsAny(token.AccessToken, "\r\n\x00") || (token.TokenType != "" && !strings.EqualFold(token.TokenType, "bearer")) {
		return "", time.Time{}, ProviderError("令牌服务没有返回有效的 Bearer 令牌。")
	}
	expiry := token.Expiry
	if !expiry.IsZero() {
		ttl := time.Until(expiry)
		if ttl <= 0 {
			return "", time.Time{}, ProviderError("令牌服务返回的令牌已经过期。")
		}
		margin := min(30*time.Second, ttl/10)
		expiry = expiry.Add(-margin)
	}
	return token.AccessToken, expiry, nil
}

// 根据最终发出的请求生成签名，参与计算的字段需与传输内容保持一致。
func (p *CompatibleProvider) signHMAC(r *http.Request, a EndpointAuth, now time.Time) error {
	h := a.HMAC
	if h.Target == "query" {
		q := r.URL.Query()
		q.Del(a.Name)
		r.URL.RawQuery = q.Encode()
	} else {
		r.Header.Del(a.Header)
	}
	body, err := signingBody(r)
	if err != nil {
		return err
	}
	date := now.Format(http.TimeFormat)
	switch h.DateFormat {
	case "", "http":
	case "unix":
		date = strconv.FormatInt(now.Unix(), 10)
	case "rfc3339":
		date = now.Format(time.RFC3339)
	default:
		date = now.Format(h.DateFormat)
	}
	if h.DateHeader != "" {
		r.Header.Set(h.DateHeader, date)
	}
	if h.DateQuery != "" {
		q := r.URL.Query()
		q.Set(h.DateQuery, date)
		r.URL.RawQuery = q.Encode()
	}
	path := r.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	sum := sha256.Sum256(body)
	headers := map[string]any{}
	for name, values := range r.Header {
		headers[strings.ToLower(name)] = strings.Join(values, ",")
	}
	bindings := map[string]any{"method": r.Method, "host": r.URL.Host, "path": path, "query": strings.ReplaceAll(r.URL.Query().Encode(), "+", "%20"), "date": date, "unix": now.Unix(), "body_sha256": hex.EncodeToString(sum[:]), "key_id": p.resolveCredential(a.AccessKeyRef), "headers": headers}
	canonical, err := resolveTemplate(h.Canonical, bindings)
	if err != nil {
		return ProviderError("HMAC 待签名模板引用无效。")
	}
	var algorithm func() hash.Hash = sha256.New
	if h.Algorithm == "sha1" {
		algorithm = sha1.New
	}
	if h.Algorithm == "sha512" {
		algorithm = sha512.New
	}
	canonicalText, ok := canonical.(string)
	if !ok {
		return ProviderError("HMAC 待签名模板须产生文本。")
	}
	mac := hmac.New(algorithm, []byte(p.resolveCredential(a.SecretRef)))
	_, _ = mac.Write([]byte(canonicalText))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if h.Encoding == "hex" {
		signature = hex.EncodeToString(mac.Sum(nil))
	}
	bindings["signature"] = signature
	value := any(signature)
	if h.Value != "" {
		value, err = resolveTemplate(h.Value, bindings)
		if err != nil {
			return ProviderError("HMAC 输出模板引用无效。")
		}
	}
	text, ok := value.(string)
	if !ok {
		return ProviderError("HMAC 输出模板须产生文本。")
	}
	if h.ValueEncoding == "base64" {
		text = base64.StdEncoding.EncodeToString([]byte(text))
	}
	text = a.Prefix + text
	if strings.ContainsAny(text, "\r\n\x00") {
		return ProviderError("HMAC 签名输出包含无效字符。")
	}
	if h.Target == "query" {
		q := r.URL.Query()
		q.Set(a.Name, text)
		r.URL.RawQuery = q.Encode()
	} else {
		r.Header.Set(a.Header, text)
	}
	return nil
}
