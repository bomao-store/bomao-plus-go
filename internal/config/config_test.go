package config

import (
	"os"
	"testing"
)

func TestLoadDefaultsAndRequiredKeys(t *testing.T) {
	for _, key := range []string{"DB_NAME", "TOKEN_KEY", "ORDER_TOKEN_KEY", "SERVER_PORT", "DEFAULT_TENANT_ID"} {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}
	if _, err := Load(""); err == nil {
		t.Fatal("expected missing required variables error")
	}

	t.Setenv("DB_NAME", "buykjzh-server")
	t.Setenv("TOKEN_KEY", "a2V5")
	t.Setenv("ORDER_TOKEN_KEY", "a2V5Mg==")
	cfg, err := Load("/definitely/missing/.env")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Port != 8081 {
		t.Fatalf("port = %d", cfg.Server.Port)
	}
	if cfg.App.DefaultTenantID != 2 {
		t.Fatalf("tenant = %d", cfg.App.DefaultTenantID)
	}
	if cfg.App.TokenExpireTime != 86400 || cfg.App.OrderTokenExpire != 2592000 {
		t.Fatalf("token ttl = %d/%d", cfg.App.TokenExpireTime, cfg.App.OrderTokenExpire)
	}
	if cfg.Database.Name != "buykjzh-server" {
		t.Fatalf("db = %q", cfg.Database.Name)
	}
}

func TestLoadInvalidInteger(t *testing.T) {
	t.Setenv("DB_NAME", "buykjzh-server")
	t.Setenv("TOKEN_KEY", "a2V5")
	t.Setenv("ORDER_TOKEN_KEY", "a2V5Mg==")
	t.Setenv("SERVER_PORT", "not-a-number")
	if _, err := Load(""); err == nil {
		t.Fatal("expected invalid integer error")
	}
}
