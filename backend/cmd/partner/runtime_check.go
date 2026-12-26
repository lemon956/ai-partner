package main

import (
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"time"
)

// This command validates the actual application runtime without loading .env,
// connecting to PostgreSQL, or invoking model services.
// checkRuntime 独立检查镜像中的运行用户、信任根、时区及临时目录，无需连接数据库或访问模型服务。
func checkRuntime() error {
	if os.Geteuid() == 0 {
		return fmt.Errorf("application must run as a non-root user")
	}
	if _, err := user.LookupId(strconv.Itoa(os.Getuid())); err != nil {
		return fmt.Errorf("runtime user lookup failed")
	}
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil || len(roots.Subjects()) == 0 {
		return fmt.Errorf("runtime has no trusted CA certificates")
	}
	for _, zone := range []string{"Asia/Shanghai", "America/New_York"} {
		if _, err := time.LoadLocation(zone); err != nil {
			return fmt.Errorf("timezone unavailable: %s", zone)
		}
	}
	file, err := os.CreateTemp("", ".partner-runtime-*")
	if err != nil {
		return fmt.Errorf("runtime temporary directory is not writable")
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString("runtime check")
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return fmt.Errorf("runtime temporary file write failed")
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"status": "ok", "uid": os.Geteuid(), "trusted_ca_count": len(roots.Subjects()),
		"timezones": "ok", "temporary_directory": "ok",
	})
}
