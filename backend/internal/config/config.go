package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port         string
	DatabaseURL  string
	Go2RTCURL    string
	AppSecret    string
	CookieSecure string
	StaticDir    string
	LANSubnet    string
}

// Load reads and validates environment configuration.
func Load() (*Config, error) {
	cfg := &Config{
		Port:         getEnv("PORT", "8080"),
		DatabaseURL:  strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Go2RTCURL:    strings.TrimRight(getEnv("GO2RTC_URL", "http://go2rtc:1984"), "/"),
		AppSecret:    os.Getenv("APP_SECRET"),
		CookieSecure: strings.ToLower(getEnv("COOKIE_SECURE", "auto")),
		StaticDir:    getEnv("STATIC_DIR", "/app/web"),
		LANSubnet:    strings.TrimSpace(os.Getenv("LAN_SUBNET")),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if len(cfg.AppSecret) < 16 {
		return nil, fmt.Errorf("APP_SECRET must be at least 16 characters")
	}
	switch cfg.CookieSecure {
	case "auto", "true", "false":
	default:
		cfg.CookieSecure = "auto"
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
