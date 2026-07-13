package config

import "testing"

func TestLoadRejectsWeakProductionSecrets(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("JWT_SECRET", "please-change-me")
	t.Setenv("INIT_ADMIN_PASSWORD", "admin123")
	t.Setenv("PUBLIC_AUTH_DEBUG", "false")

	if _, err := Load(); err == nil {
		t.Fatalf("expected production config validation error")
	}
}

func TestLoadDevAllowsLocalDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("JWT_SECRET", "please-change-me")
	t.Setenv("INIT_ADMIN_PASSWORD", "admin123")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load dev config: %v", err)
	}
	if !cfg.DBAutoMigrate {
		t.Fatalf("dev should enable auto migrate by default")
	}
	if !cfg.AllowSQLiteFallback {
		t.Fatalf("dev should allow sqlite fallback by default")
	}
	if !cfg.PublicAuthDebug {
		t.Fatalf("dev should enable public auth debug by default")
	}
}
