package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	AppEnv            string        `envconfig:"APP_ENV" default:"development"`
	AppPort           string        `envconfig:"APP_PORT" default:"8080"`
	AppBaseURL        string        `envconfig:"APP_BASE_URL" default:"http://localhost:8080"`
	DatabaseURL       string        `envconfig:"DATABASE_URL" required:"true"`
	RedisURL          string        `envconfig:"REDIS_URL" default:"redis://localhost:6379/0"`
	JWTAccessSecret   string        `envconfig:"JWT_ACCESS_SECRET" required:"true"`
	JWTRefreshSecret  string        `envconfig:"JWT_REFRESH_SECRET" required:"true"`
	JWTAccessTTL      time.Duration `envconfig:"JWT_ACCESS_TTL" default:"15m"`
	JWTRefreshTTL     time.Duration `envconfig:"JWT_REFRESH_TTL" default:"168h"`
	CORSAllowedOrigins []string      `envconfig:"CORS_ALLOWED_ORIGINS" default:"http://localhost:3000"`
	LogLevel          string        `envconfig:"LOG_LEVEL" default:"info"`
}

func Load() (*Config, error) {
	var c Config
	if err := envconfig.Process("", &c); err != nil {
		return nil, fmt.Errorf("envconfig: %w", err)
	}
	for i, o := range c.CORSAllowedOrigins {
		c.CORSAllowedOrigins[i] = strings.TrimSpace(o)
	}
	if c.AppEnv == "development" {
		if len(c.JWTAccessSecret) < 8 {
			return nil, fmt.Errorf("JWT_ACCESS_SECRET too short (dev minimum 8 chars)")
		}
	}
	return &c, nil
}
