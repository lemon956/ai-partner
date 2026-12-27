package companion

import (
	"context"
	"errors"
	"fmt"
)

// 仅实验库记录诊断。允许返回固定校验提示和已脱敏的供应商错误，禁止写入原始响应、SQL 或密钥。
func (w *MemoryWorker) jobFailure(stage string, err error, fallback string) string {
	if !w.labDiagnostics {
		return fallback
	}
	switch stage {
	case "提取校验", "意图校验", "摘要校验":
		return stage + " · " + err.Error()
	}
	return examFailure(stage, err, nil).Error()
}

func examFailure(stage string, err error, usage []UsageRecord) ProviderError {
	reason := "内部处理失败"
	var safe ProviderError
	var state interface{ SQLState() string }
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		reason = "请求超时"
	case errors.As(err, &safe):
		reason = safe.Error()
	case errors.As(err, &state):
		reason = "数据库错误 " + state.SQLState()
	default:
		switch err.Error() {
		case "记忆输入超出整理模型上下文预算，请增加模型上下文上限", "请求内容必须是 JSON 对象", "JSON 字段或格式无效", "只允许一个 JSON 对象":
			reason = err.Error()
		}
	}
	if len(usage) > 0 {
		last := usage[len(usage)-1]
		reason += fmt.Sprintf("（本阶段最后调用 %s · %s）", last.ModelID, last.Model)
	}
	return ProviderError(stage + " · " + reason)
}
