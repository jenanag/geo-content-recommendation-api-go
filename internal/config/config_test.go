package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("READ_TIMEOUT", "")
	t.Setenv("WRITE_TIMEOUT", "")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Port != "8080" || cfg.LogLevel != slog.LevelInfo || cfg.ProviderCallTimeout != 30*time.Second || cfg.MaxRequestBodyBytes != 32768 {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
}

func TestLoadInvalidMaxRequestBodyBytes(t *testing.T) {
	t.Setenv("MAX_REQUEST_BODY_BYTES", "0")
	_, err := Load()
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestLoadCustomValues(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("APP_ENV", "test")
	t.Setenv("READ_TIMEOUT", "1s")
	t.Setenv("WRITE_TIMEOUT", "2s")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "3s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "1024")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Port != "9090" || cfg.LogLevel != slog.LevelDebug || cfg.AppEnv != "test" || cfg.ReadTimeout != time.Second || cfg.WriteTimeout != 2*time.Second || cfg.ProviderCallTimeout != 3*time.Second || cfg.MaxRequestBodyBytes != 1024 {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		key  string
		val  string
	}{
		{"bad log", "LOG_LEVEL", "verbose"},
		{"bad read timeout", "READ_TIMEOUT", "nope"},
		{"zero write timeout", "WRITE_TIMEOUT", "0s"},
		{"bad provider timeout", "PROVIDER_CALL_TIMEOUT", "nope"},
		{"bad max body", "MAX_REQUEST_BODY_BYTES", "abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.key, tc.val)
			_, err := Load()
			if err == nil {
				t.Fatalf("expected error")
			}
		})
	}
}
