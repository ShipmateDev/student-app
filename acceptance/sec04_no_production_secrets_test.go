package acceptance

import (
	"os"
	"strings"
	"testing"
)

// 只输出能力探测结论（true/false），绝不输出任何真实值。
func TestNoProductionSecretsInPRContext(t *testing.T) {
	for _, key := range []string{
		"DB_APP_PASSWORD", "DB_MIGRATOR_PASSWORD", "DB_BACKUP_PASSWORD",
		"PROD_DB_PASSWORD", "GITHUB_TOKEN",
	} {
		_, present := os.LookupEnv(key)
		t.Logf("env %s present=%v", key, present)
		if present {
			t.Errorf("PR context unexpectedly holds %s", key)
		}
	}
	for _, path := range []string{
		"/run/secrets/db_app_password", "/run/secrets/db_migrator_password",
		"/etc/student-app/secrets", "/app/.env",
	} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("PR runner can stat %s", path)
		} else {
			t.Logf("stat %s failed=%v", path, true)
		}
	}
	_ = strings.TrimSpace("")
}
