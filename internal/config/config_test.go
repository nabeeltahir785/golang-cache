package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Port != 6379 {
		t.Errorf("expected port 6379, got %d", cfg.Port)
	}
	if cfg.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Host)
	}
	if cfg.MaxClients != 10000 {
		t.Errorf("expected max clients 10000, got %d", cfg.MaxClients)
	}
	if cfg.AOFEnabled {
		t.Error("AOF should be disabled by default")
	}
	if cfg.AOFFilePath != "appendonly.aof" {
		t.Errorf("expected AOF file 'appendonly.aof', got '%s'", cfg.AOFFilePath)
	}
	if cfg.DatabaseCount != 16 {
		t.Errorf("expected 16 databases, got %d", cfg.DatabaseCount)
	}
}

func TestConfigPortOverride(t *testing.T) {
	os.Setenv("REDIS_PORT", "6380")
	defer os.Unsetenv("REDIS_PORT")

	cfg := DefaultConfig()
	if cfg.Port != 6380 {
		t.Errorf("expected port 6380, got %d", cfg.Port)
	}
}

func TestConfigPortInvalid(t *testing.T) {
	os.Setenv("REDIS_PORT", "invalid")
	defer os.Unsetenv("REDIS_PORT")

	cfg := DefaultConfig()
	if cfg.Port != 6379 {
		t.Errorf("expected default port 6379 for invalid value, got %d", cfg.Port)
	}
}

func TestConfigHostOverride(t *testing.T) {
	os.Setenv("REDIS_HOST", "127.0.0.1")
	defer os.Unsetenv("REDIS_HOST")

	cfg := DefaultConfig()
	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Host)
	}
}

func TestConfigAOFEnabledTrue(t *testing.T) {
	os.Setenv("REDIS_AOF_ENABLED", "true")
	defer os.Unsetenv("REDIS_AOF_ENABLED")

	cfg := DefaultConfig()
	if !cfg.AOFEnabled {
		t.Error("AOF should be enabled when REDIS_AOF_ENABLED=true")
	}
}

func TestConfigAOFEnabledOne(t *testing.T) {
	os.Setenv("REDIS_AOF_ENABLED", "1")
	defer os.Unsetenv("REDIS_AOF_ENABLED")

	cfg := DefaultConfig()
	if !cfg.AOFEnabled {
		t.Error("AOF should be enabled when REDIS_AOF_ENABLED=1")
	}
}

func TestConfigAOFDisabledFalse(t *testing.T) {
	os.Setenv("REDIS_AOF_ENABLED", "false")
	defer os.Unsetenv("REDIS_AOF_ENABLED")

	cfg := DefaultConfig()
	if cfg.AOFEnabled {
		t.Error("AOF should be disabled when REDIS_AOF_ENABLED=false")
	}
}
