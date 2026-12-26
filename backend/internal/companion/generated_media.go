package companion

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Fetch signed output URLs without API credentials, proxies or redirects. Do not
// include the signed URL in errors or return it to the client.
// 拉取模型返回的远程媒体时检查访问目标和内容规模，避免把任意外部地址当作可信附件。
func downloadGeneratedMedia(ctx context.Context, value, kind string, limit int64) ([]byte, error) {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, ProviderError(kind + "下载地址须为公网 HTTPS")
	}
	client := &http.Client{
		Timeout:       45 * time.Second,
		Transport:     &http.Transport{DialContext: publicDialContext, TLSHandshakeTimeout: 8 * time.Second, ResponseHeaderTimeout: 15 * time.Second},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, value, nil)
	if err != nil {
		return nil, ProviderError(kind + "下载地址无效")
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, ProviderError(kind + "结果暂时无法安全下载")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, ProviderError(kind + "结果下载失败")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ProviderError(kind + "结果读取失败或超过大小限制")
	}
	return data, nil
}
