package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port          int
	Host          string
	MaxClients    int
	IdleTimeout   time.Duration
	AOFEnabled    bool
	AOFFilePath   string
	DatabaseCount int
}

func DefaultConfig() *Config {
	cfg := &Config{
		Port:          6379,
		Host:          "0.0.0.0",
		MaxClients:    10000,
		IdleTimeout:   5 * time.Minute,
		AOFEnabled:    false,
		AOFFilePath:   "appendonly.aof",
		DatabaseCount: 16,
	}

	if portStr := os.Getenv("REDIS_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.Port = port
		}
	}

	if host := os.Getenv("REDIS_HOST"); host != "" {
		cfg.Host = host
	}

	if aof := os.Getenv("REDIS_AOF_ENABLED"); aof == "true" || aof == "1" {
		cfg.AOFEnabled = true
	}

	return cfg
}
