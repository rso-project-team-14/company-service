// Package config reads the service configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

const (
	defaultPort        = "8080"
	defaultLogLevel    = "info"
	defaultServiceName = "company-membership"
)

// Config holds the Stage 1 configuration. DATABASE_URL and RABBITMQ_URL are
// added in Stage 2.
type Config struct {
	Port        string
	LogLevel    slog.Level
	ServiceName string
}

// Load reads the configuration using getenv (usually os.Getenv).
func Load(getenv func(string) string) (Config, error) {
	port := valueOr(getenv("PORT"), defaultPort)
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %q: must be a number from 1 to 65535", port)
	}

	var level slog.Level
	raw := valueOr(getenv("LOG_LEVEL"), defaultLogLevel)
	if err := level.UnmarshalText([]byte(strings.ToLower(raw))); err != nil {
		return Config{}, fmt.Errorf("invalid LOG_LEVEL %q: use debug, info, warn or error", raw)
	}

	return Config{
		Port:        port,
		LogLevel:    level,
		ServiceName: valueOr(getenv("SERVICE_NAME"), defaultServiceName),
	}, nil
}

func valueOr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
