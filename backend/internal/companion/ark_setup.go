package companion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// 快速接入只针对官方方舟地址。用户刚输入的密钥不能发送给自建兼容服务或目录中改过地址的连接。
func (s *Server) planArkEndpoint(c *ModelCatalog, key string, provider *CompatibleProvider) (ModelEndpoint, bool, error) {
	if key == "" || len(key) > 8192 || strings.IndexFunc(key, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return ModelEndpoint{}, false, httpError{422, "请只填写方舟 API Key，不要带 Bearer 前缀或空格"}
	}
	names := map[string]bool{}
	for _, e := range c.Endpoints {
		names[e.Name] = true
		if strings.TrimRight(e.BaseURL, "/") != arkOfficialBaseURL || len(e.Headers)+len(e.Query)+len(e.Paths) > 0 {
			continue
		}
		if e.Auth != nil && e.Auth.Prefix != "" && strings.TrimSpace(e.Auth.Prefix) != "Bearer" {
			continue
		}
		if old, err := arkCredential(e, provider); err == nil && old == key {
			if !e.Enabled {
				return ModelEndpoint{}, false, httpError{409, "同一密钥的方舟连接已停用，请在「服务与密钥」中启用后再探测"}
			}
			return e, false, nil
		}
	}
	if s.Manager == nil {
		return ModelEndpoint{}, false, httpError{503, "未启用文件配置管理，无法保存新密钥"}
	}
	if len(c.Endpoints) >= 40 {
		return ModelEndpoint{}, false, httpError{422, "已达到 40 个服务连接上限，请先整理服务列表"}
	}
	// 每个新账号有独立引用，不复用其他预设的公共环境变量，名称和 ID 都不含密钥片段。
	name := "火山方舟"
	for n := 2; names[name]; n++ {
		name = fmt.Sprintf("火山方舟 %d", n)
	}
	suffix := identifier()[:16]
	e := ModelEndpoint{ID: "ark-" + suffix, Name: name, Adapter: "volcengine_ark", BaseURL: arkOfficialBaseURL,
		APIKeyEnv: "PARTNER_MODEL_ARK_" + strings.ToUpper(suffix), Enabled: true}
	migrateEndpointAuth(&e)
	return e, true, nil
}

// 配置文件和 PostgreSQL 不能共用一个事务。先完成目录校验和事务内写入，再保存密钥，最后提交目录。
// 在配置管理器的写锁内校验磁盘版本，避免覆盖其他管理员或文件编辑器的修改。目录事务提交失败时恢复原文件。
func (s *Server) saveArkSetup(ctx context.Context, c ModelCatalog, endpoint ModelEndpoint, key, revision string) error {
	m := s.Manager
	if m == nil || revision == "" {
		return ConfigConflictError{}
	}
	if err := c.validate(); err != nil {
		return err
	}
	tx, err := s.Store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = saveCatalogTx(ctx, tx, c); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ref := endpoint.APIKeyEnv
	if _, exists := m.document.Secrets[ref]; exists || secretEnvironmentOverride(m.document, ref) != "" || m.revision != revision {
		return ConfigConflictError{}
	}
	original, err := os.ReadFile(m.path)
	if err != nil || digest(original) != revision {
		return ConfigConflictError{}
	}
	previous := m.document
	next := cloneDocument(previous)
	next.Secrets[ref] = key
	if err = m.saveLocked(next, revision); err != nil {
		return err
	}
	if err = tx.Commit(); err == nil {
		return nil
	}

	// 连接中断也可能发生在数据库已提交之后。只在确认新端点未生效时回滚，避免删除在用密钥。
	check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	var committed bool
	if checkErr := s.Store.db.QueryRowContext(check, "SELECT EXISTS(SELECT FROM model_endpoints WHERE id=$1)", endpoint.ID).Scan(&committed); checkErr != nil {
		return errors.New("未能确认方舟连接的提交结果，请刷新服务与模型列表后再试")
	}
	if committed {
		return nil
	}
	current, readErr := os.ReadFile(m.path)
	if readErr != nil || digest(current) != m.revision || atomicConfigWrite(m.path, original) != nil {
		return errors.New("模型未保存且密钥配置未能自动还原，请检查配置文件")
	}
	m.document, m.revision = previous, revision
	return errors.New("模型未保存，已还原密钥配置，请重试")
}
