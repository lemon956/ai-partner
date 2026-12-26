package companion

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// This is also consumed by the admin UI. It describes application workflows,
// independently of a provider's protocol and a model's declared availability.
//
//go:embed protocols/purpose_invocations.json
var purposeInvocationJSON []byte

func purposeInvocations() map[string][]string {
	var out map[string][]string
	if err := json.Unmarshal(purposeInvocationJSON, &out); err != nil {
		panic("invalid purpose invocation declarations")
	}
	return out
}

// 检查模型声明的调用方式能否支持指定用途，同一能力还可能要求流式、异步等不同执行方式。
func purposeInvocationIssue(role, mode string) error {
	modes, exists := purposeInvocations()[role]
	if !exists || containsString(modes, mode) {
		return nil
	}
	name := role
	for _, r := range modelRequirements {
		if r.Role == role {
			name = r.Name
			break
		}
	}
	display := mode
	for _, v := range invocationDefinitions {
		if v.ID == mode {
			display = v.Name
			break
		}
	}
	return fmt.Errorf("%s用途不支持%s调用方式", name, display)
}
func declaredInvocations(op ModelOperation) []string {
	if op.Invocations != nil {
		return op.Invocations
	}
	return []string{op.Invocation}
}

// 从模型声明和业务用途解析最终调用方式，供协议分派前统一使用。
func resolveInvocation(op ModelOperation, selected string) (ModelOperation, error) {
	if selected == "" {
		selected = op.Invocation
	}
	if !containsString(declaredInvocations(op), selected) {
		return op, fmt.Errorf("模型未勾选调用方式 %s，请先在模型配置中启用或重新选择用途调用方式", selected)
	}
	op.Invocation = selected
	return op, nil
}
