package config

import "os"

type Config struct {
	HTTPPort string
	LogLevel string
}

func Load() (Config, error) {
	return Config{
		HTTPPort: getEnv("APP_HTTP_PORT", "8080"),
		LogLevel: getEnv("APP_LOG_LEVEL", "info"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
