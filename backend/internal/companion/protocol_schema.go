package companion

// Field descriptors drive the admin form; typed Go decoding and validation use the same paths.
// ProtocolField 描述协议配置项的展示与取值约束，供管理端根据协议动态呈现输入控件。
type ProtocolField struct {
	Path         string   `json:"path"`
	Label        string   `json:"label"`
	Type         string   `json:"type"`
	Options      []string `json:"options,omitempty"`
	Required     bool     `json:"required,omitempty"`
	Min          *float64 `json:"min,omitempty"`
	Max          *float64 `json:"max,omitempty"`
	Step         float64  `json:"step,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

func protocolFields(d ProtocolDefinition) []ProtocolField { return d.Fields }
