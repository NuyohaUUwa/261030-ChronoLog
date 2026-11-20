package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadConfig_AllowedWebhookHosts(t *testing.T) {
	cfgFile := filepath.Join(t.TempDir(), "config.yaml")
	yamlContent := `
notifications:
  mode: "mock"
  channel: "ntfy"
  allowed_webhook_hosts:
    - "10.0.0.0/8"
    - "hooks.internal:8080"
`
	if err := os.WriteFile(cfgFile, []byte(yamlContent), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("CHRONOLOG_CONFIG", cfgFile)
	t.Setenv("JWT_SECRET", "test-jwt-secret-value-for-config")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	wantYAML := []string{"10.0.0.0/8", "hooks.internal:8080"}
	if !reflect.DeepEqual(cfg.Notifications.AllowedWebhookHosts, wantYAML) {
		t.Fatalf("YAML allowed_webhook_hosts mismatch: got %v want %v", cfg.Notifications.AllowedWebhookHosts, wantYAML)
	}

	// Empty env var (as in docker-compose) should preserve YAML config
	t.Setenv("ALLOWED_WEBHOOK_HOSTS", "")
	cfgEmptyEnv, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig with empty ALLOWED_WEBHOOK_HOSTS failed: %v", err)
	}
	if !reflect.DeepEqual(cfgEmptyEnv.Notifications.AllowedWebhookHosts, wantYAML) {
		t.Fatalf("empty ALLOWED_WEBHOOK_HOSTS should not wipe YAML hosts: got %v", cfgEmptyEnv.Notifications.AllowedWebhookHosts)
	}

	// Non-empty env var overrides YAML config
	t.Setenv("ALLOWED_WEBHOOK_HOSTS", "127.0.0.1, [::1]:9000, webhook.local")
	cfgEnv, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig with ALLOWED_WEBHOOK_HOSTS failed: %v", err)
	}
	wantEnv := []string{"127.0.0.1", "[::1]:9000", "webhook.local"}
	if !reflect.DeepEqual(cfgEnv.Notifications.AllowedWebhookHosts, wantEnv) {
		t.Fatalf("env ALLOWED_WEBHOOK_HOSTS mismatch: got %v want %v", cfgEnv.Notifications.AllowedWebhookHosts, wantEnv)
	}
}
