package companion

import (
	"os"
	"path/filepath"
)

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
