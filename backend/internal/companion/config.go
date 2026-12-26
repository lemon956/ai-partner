package companion

import (
	"os"
	"path/filepath"
)

// Config 承载启动时确定的部署参数。业务运行时可修改的选项由配置管理器单独提供。
type Config struct {
	DatabaseURL      string
	DatabasePassword string
	ConfigFile       string
	FrontendDir      string
	AdminDir         string
	AccessToken      string
	AllowedOrigins   []string
	ListenAddr       string
	Access           AccessOptions
}

func ConfigPathFromEnv() string {
	if value := os.Getenv("PARTNER_CONFIG_FILE"); value != "" {
		return value
	}
	return filepath.Join("config", "partner.yaml")
}
