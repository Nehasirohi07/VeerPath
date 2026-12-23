package config

import "testing"

func TestLoadUsesDefaultPort(t *testing.T) {
	t.Setenv("PORT", "")

	cfg := Load()

	if cfg.Port != "1107" {
		t.Fatalf("expecetd port 1107, got %s", cfg.Port)

	}
}

func TestLoadUsesCustomPort(t *testing.T) {
	t.Setenv("PORT", "8080")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Fatalf("expected port 8080, got %s", cfg.Port)
	}
}
