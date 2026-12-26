package companion

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Compatibility is data. A driver implements wire mechanics; a profile declares a provider's dialect.
// ProtocolCompatibility 在已有执行驱动上描述供应商的字段、路径和错误差异。
type ProtocolCompatibility struct {
	ID                    string               `json:"id"`
	Name                  string               `json:"name"`
	Driver                string               `json:"driver"`
	Version               int                  `json:"version"`
	Capabilities          []string             `json:"capabilities,omitempty"`
	Invocations           []string             `json:"invocations,omitempty"`
	CapabilityInvocations map[string][]string  `json:"capability_invocations,omitempty"`
	Paths                 map[string]string    `json:"paths,omitempty"`
	ModelField            *string              `json:"model_field,omitempty"`
	Fields                *[]ProtocolField     `json:"fields,omitempty"`
	Defaults              map[string]any       `json:"defaults,omitempty"`
	Wire                  WireCompatibility    `json:"wire,omitempty"`
	Description           string               `json:"description,omitempty"`
	Errors                *[]ProtocolErrorRule `json:"errors,omitempty"`
	Task                  *TaskCompatibility   `json:"task,omitempty"`
}
type TaskCompatibility struct {
	Callback *ModelCallbackSpec `json:"callback,omitempty"`
	Cancel   *WireCompatibility `json:"cancel,omitempty"`
	IDSource string             `json:"id_source,omitempty"`
	Submit   WireCompatibility  `json:"submit,omitempty"`
	Query    WireCompatibility  `json:"query,omitempty"`
}
type ProtocolErrorRule struct {
	HTTPStatus int    `json:"http_status,omitempty"`
	Code       string `json:"code,omitempty"`
	Message    string `json:"message"`
}
type JSONTransform struct {
	OnlyMapped bool                      `json:"only_mapped,omitempty"`
	Copy       map[string]string         `json:"copy,omitempty"` // destination JSON pointer -> source JSON pointer
	Move       map[string]string         `json:"move,omitempty"` // source -> destination
	Set        map[string]any            `json:"set,omitempty"`
	Remove     []string                  `json:"remove,omitempty"`
	Values     map[string]map[string]any `json:"values,omitempty"`
}
type WireCompatibility struct {
	GRPC            *GRPCCompatibility `json:"grpc,omitempty"`
	Path            string             `json:"path,omitempty"`
	Method          string             `json:"method,omitempty"`
	Request         JSONTransform      `json:"request,omitempty"`
	Response        JSONTransform      `json:"response,omitempty"`
	OutgoingEvents  JSONTransform      `json:"outgoing_events,omitempty"`
	IncomingEvents  JSONTransform      `json:"incoming_events,omitempty"`
	Headers         map[string]string  `json:"headers,omitempty"` // literal or {{model_id}}, {{resource_id}}, {{request_id}}
	Query           map[string]string  `json:"query,omitempty"`
	ResponseHeaders map[string]string  `json:"response_headers,omitempty"` // destination -> source
	MultipartFields map[string]string  `json:"multipart_fields,omitempty"`
	StreamFormat    string             `json:"stream_format,omitempty"` // sse or ndjson
	DoneMarkers     []string           `json:"done_markers,omitempty"`
}

type GRPCCompatibility struct {
	DescriptorSet   json.RawMessage          `json:"descriptor_set"`
	WaitReady       bool                     `json:"wait_ready,omitempty"`
	FinishEvent     bool                     `json:"finish_event,omitempty"`
	OutgoingByType  map[string]JSONTransform `json:"outgoing_by_type,omitempty"`
	IncomingItems   string                   `json:"incoming_items,omitempty"`
	GenerateItemIDs bool                     `json:"generate_item_ids,omitempty"`
}

//go:embed protocols/builtin.json
var builtinProtocolData []byte
var compatibilityID = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{0,95}$`)

func builtinDefinitions() map[string]ProtocolDefinition {
	var list []ProtocolDefinition
	if err := json.Unmarshal(builtinProtocolData, &list); err != nil {
		panic("invalid builtin protocol definitions")
	}
	out := map[string]ProtocolDefinition{}
	for _, d := range list {
		out[d.ID] = d
	}
	return out
}

// 将自定义协议与内置定义合并，解析后统一交给协议注册与操作校验逻辑。
func resolveCompatibilities(profiles []ProtocolCompatibility) (map[string]ProtocolAdapter, error) {
	out := make(map[string]ProtocolAdapter, len(protocolRegistry)+len(profiles))
	for id, a := range protocolRegistry {
		out[id] = a
	}
	if len(profiles) > 128 {
		return nil, errors.New("兼容配置超过 128 项")
	}
	seen := map[string]bool{}
	for _, c := range profiles {
		if !compatibilityID.MatchString(c.ID) || seen[c.ID] || !validLength(c.Name, 1, 100) || c.Version < 1 {
			return nil, errors.New("兼容配置 ID、名称或版本无效")
		}
		seen[c.ID] = true
		a, ok := protocolRegistry[c.Driver]
		if !ok {
			return nil, fmt.Errorf("兼容配置 %s 引用了尚未安装的驱动 %s", c.ID, c.Driver)
		}
		d := a.Definition
		d.ID = c.ID
		d.Name = c.Name
		d.Version = c.Version
		d.Driver = c.Driver
		d.Description = c.Description
		if c.Capabilities != nil {
			for _, cap := range c.Capabilities {
				if !containsString(a.Definition.Capabilities, cap) {
					return nil, fmt.Errorf("驱动 %s 未实现 %s 处理器", c.Driver, cap)
				}
			}
			d.Capabilities = c.Capabilities
		}
		if c.Invocations != nil {
			for _, mode := range c.Invocations {
				if !containsString(a.Definition.Invocations, mode) {
					return nil, fmt.Errorf("驱动 %s 未实现 %s 调用流程", c.Driver, mode)
				}
			}
			d.Invocations = c.Invocations
		}
		if len(d.Capabilities) == 0 || len(d.Invocations) == 0 {
			return nil, errors.New("兼容配置需声明能力与调用流程")
		}
		if c.CapabilityInvocations != nil {
			for capability, modes := range c.CapabilityInvocations {
				if !containsString(d.Capabilities, capability) {
					return nil, errors.New("调用流程引用了未声明的能力")
				}
				for _, mode := range modes {
					if !containsString(d.Invocations, mode) || !supportsInvocation(a.Definition, capability, mode) {
						return nil, errors.New("基础驱动未实现该能力的调用流程")
					}
				}
			}
			d.CapabilityInvocations = c.CapabilityInvocations
		}
		d.Paths = cloneStringMap(d.Paths)
		for key, path := range c.Paths {
			if err := validateAPIPaths(map[string]string{"chat": path}); err != nil {
				return nil, err
			}
			d.Paths[key] = path
		}
		if c.ModelField != nil {
			d.ModelField = *c.ModelField
		}
		if c.Fields != nil {
			d.Fields = append([]ProtocolField{}, (*c.Fields)...)
		}
		d.Defaults = mergeJSONObject(d.Defaults, c.Defaults)
		d.Wire = c.Wire
		if d.Wire.GRPC != nil && d.Transport != "grpc" {
			return nil, errors.New("grpc 描述符只能用于 gRPC 传输驱动")
		}
		if c.Errors != nil {
			d.Errors = append([]ProtocolErrorRule{}, (*c.Errors)...)
		}
		if c.Task != nil {
			if err := validateModelCallback(c.Task.Callback); err != nil {
				return nil, err
			}
			if c.Task.Cancel != nil {
				if err := validateWireCompatibility(*c.Task.Cancel); err != nil {
					return nil, err
				}
			}
			if c.Task.IDSource != "" && c.Task.IDSource != "caller" && c.Task.IDSource != "server" {
				return nil, errors.New("任务 ID 来源须为 caller 或 server")
			}
			d.Task = c.Task
			if err := validateWireCompatibility(c.Task.Submit); err != nil {
				return nil, err
			}
			if err := validateWireCompatibility(c.Task.Query); err != nil {
				return nil, err
			}
		}
		if err := validateWireCompatibility(d.Wire); err != nil {
			return nil, fmt.Errorf("兼容配置 %s：%w", c.ID, err)
		}
		for _, f := range d.Fields {
			if f.Path == "" || !containsString([]string{"text", "number", "select", "boolean", "json"}, f.Type) {
				return nil, errors.New("兼容字段声明无效")
			}
		}
		a.Definition = d
		out[c.ID] = a
	}
	return out, nil
}
func cloneStringMap(m map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// 合并嵌套字段时保留未被覆盖的默认内容，避免一项自定义参数替换整组请求设置。
func mergeJSONObject(base, overlay map[string]any) map[string]any {
	raw, _ := json.Marshal(base)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range overlay {
		if child, ok := v.(map[string]any); ok {
			old, _ := out[k].(map[string]any)
			out[k] = mergeJSONObject(old, child)
		} else {
			out[k] = v
		}
	}
	return out
}
func (p Profile) adapter(id string) (ProtocolAdapter, bool) {
	if p.adapters != nil {
		a, ok := p.adapters[id]
		return a, ok
	}
	a, ok := protocolRegistry[id]
	return a, ok
}
func (p Profile) definition() ProtocolDefinition {
	if p.resolvedOperation == nil {
		return ProtocolDefinition{}
	}
	a, _ := p.adapter(p.resolvedOperation.Protocol)
	return a.Definition
}
func (p Profile) driverID() string {
	d := p.definition()
	if d.Driver != "" {
		return d.Driver
	}
	return d.ID
}
func (s Settings) protocolDefinitions() ([]ProtocolDefinition, error) {
	adapters, err := resolveCompatibilities(s.ProtocolCompatibilities)
	if err != nil {
		return nil, err
	}
	out := []ProtocolDefinition{}
	for _, a := range adapters {
		out = append(out, a.Definition)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func defaultOperation(op ModelOperation, d ProtocolDefinition) ModelOperation {
	raw, _ := json.Marshal(op)
	var values map[string]any
	_ = json.Unmarshal(raw, &values)
	// Zero-valued optional structs should not erase declared defaults.
	for _, key := range []string{"media", "execution", "parameters"} {
		if child, ok := values[key].(map[string]any); ok && len(child) == 0 {
			delete(values, key)
		}
	}
	raw, _ = json.Marshal(mergeJSONObject(d.Defaults, values))
	var result ModelOperation
	_ = json.Unmarshal(raw, &result)
	return result
}

// 按声明检查允许配置的字段，保证管理端显示能力和运行时接受能力一致。
func validateDeclaredFields(op ModelOperation, d ProtocolDefinition) error {
	raw, _ := json.Marshal(op)
	var doc any
	_ = json.Unmarshal(raw, &doc)
	for _, f := range d.Fields {
		if len(f.Capabilities) > 0 && !containsString(f.Capabilities, op.Capability) {
			continue
		}
		value, ok := jsonPointer(doc, "/"+strings.ReplaceAll(f.Path, ".", "/"))
		if !ok || value == nil || value == "" {
			if f.Required {
				return fmt.Errorf("%s 为兼容配置要求的必填字段", f.Label)
			}
			continue
		}
		switch f.Type {
		case "number":
			if _, ok := value.(float64); !ok {
				return fmt.Errorf("%s 须为数值", f.Label)
			}
		case "text", "select":
			if _, ok := value.(string); !ok {
				return fmt.Errorf("%s 须为文本", f.Label)
			}
		case "boolean":
			if _, ok := value.(bool); !ok {
				return fmt.Errorf("%s 须为布尔值", f.Label)
			}
		}
		if number, yes := value.(float64); yes {
			if !finite(number) || f.Min != nil && number < *f.Min || f.Max != nil && number > *f.Max {
				return fmt.Errorf("%s 超出兼容配置声明的范围", f.Label)
			}
		}
		if f.Type == "select" && len(f.Options) > 0 {
			str, yes := value.(string)
			if !yes || !containsString(f.Options, str) {
				return fmt.Errorf("%s 不在兼容配置的可选值中", f.Label)
			}
		}
	}
	return nil
}
