package companion

import (
	"context"
	"net/http"
	"time"
)

type mcpToolSummary struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Discovery is an explicit admin action on a saved connection. It neither
// enables the connection nor calls tools, including when the allowlist is empty.
// 读取服务实际声明的工具列表供管理员选择，发现工具本身不会执行这些工具。
func (s *Server) discoverMCPAPI(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		ID        string `json:"id"`
		URL       string `json:"url"`
		APIKeyEnv string `json:"api_key_env"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	var connection *MCPConnection
	for _, c := range settings.Tools.MCP {
		if c.ID == input.ID {
			copy := c
			connection = &copy
			break
		}
	}
	if connection == nil || connection.URL != input.URL || connection.APIKeyEnv != input.APIKeyEnv {
		return httpError{409, "请先保存此连接的服务地址和密钥，再读取工具列表。"}
	}
	if err := validateMCP(*connection, true); err != nil {
		return httpError{422, "请先填写并保存有效的 MCP 服务地址。"}
	}
	if connection.APIKeyEnv != "" && s.toolSecret(connection.APIKeyEnv) == "" {
		return httpError{422, "此连接需要 Bearer 令牌，请在外部工具配置中填写并保存。"}
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(min(settings.Tools.TimeoutSeconds, 30))*time.Second)
	defer cancel()
	session, err := s.mcpSession(ctx, *connection)
	if err != nil {
		if _, local := localMCPTools[connection.URL]; local {
			return localMCPError(*connection)
		}
		return httpError{502, "无法连接 MCP 服务。请核对地址、Bearer 令牌和网络；服务需要支持 Streamable HTTP。"}
	}
	defer session.Close()
	tools := []mcpToolSummary{}
	seen := map[string]bool{}
	truncated := false
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			return httpError{502, "读取 MCP 工具列表失败，请检查服务状态后重试。"}
		}
		if allow, local := localMCPTools[connection.URL]; local && !containsString(allow, tool.Name) {
			continue
		}
		if len(tools) >= 200 {
			truncated = true
			break
		}
		if !validLength(tool.Name, 1, 128) || seen[tool.Name] {
			continue
		}
		seen[tool.Name] = true
		tools = append(tools, mcpToolSummary{Name: tool.Name, Description: boundedText(tool.Description, 500)})
	}
	writeJSON(w, 200, map[string]any{"tools": tools, "truncated": truncated})
	return nil
}
