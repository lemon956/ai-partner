package companion

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

var volcResourceLabel = regexp.MustCompile(`^volc\.[a-z0-9_.-]{1,100}$`)
var volcRequestLabel = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var volcStatusLabel = regexp.MustCompile(`^[0-9]{1,12}$`)

// Do not echo arbitrary provider messages, response bodies, URLs or credentials.
// 结合 HTTP 状态和语音业务错误码生成提示，帮助区分凭据问题、资源未开通和录音格式问题。
func volcASRError(profile Profile, response *http.Response, secret string) error {
	code := strings.TrimSpace(response.Header.Get("X-Api-Status-Code"))
	if !volcStatusLabel.MatchString(code) || (secret != "" && strings.Contains(code, secret)) {
		code = "未提供"
	}
	resource := "已配置的录音识别资源（请在后台查看）"
	if volcResourceLabel.MatchString(profile.Model) && (secret == "" || !strings.Contains(profile.Model, secret)) {
		resource = profile.Model
	}
	prefix := fmt.Sprintf("火山录音识别失败（HTTP %d / %s）。", response.StatusCode, code)
	detail := "请在管理后台的模型库检查该识别模型的接口与资源配置，并运行对应模型调用测试。"
	definition := profile.definition()
	if definition.ID == "" {
		definition = protocolRegistry["volc.asr.flash"].Definition
	}
	for _, rule := range definition.Errors {
		if rule.Code != "" && rule.Code != code {
			continue
		}
		if rule.HTTPStatus != 0 && rule.HTTPStatus != response.StatusCode {
			continue
		}
		detail = strings.ReplaceAll(rule.Message, "{resource_id}", resource)
		detail = strings.ReplaceAll(detail, "{model_id}", resource)
		break
	}
	if len(definition.Errors) == 0 {
		detail = "运营商拒绝请求，请核对所选连接、兼容配置与输入。"
	}

	logID := strings.TrimSpace(response.Header.Get("X-Tt-Logid"))
	if volcRequestLabel.MatchString(logID) && (secret == "" || !strings.Contains(logID, secret)) {
		detail += " 日志 ID：" + logID + "。"
	}
	return ProviderError(prefix + detail)
}
