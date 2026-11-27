package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config holds validated application configuration loaded from environment variables.
type Config struct {
	AppEnv      string `env:"APP_ENV" envDefault:"development"`
	Port        int    `env:"PORT" envDefault:"3000"`
	AppURL      string `env:"APP_URL" envDefault:"http://localhost:3000"`
	APIPrefix   string `env:"API_PREFIX" envDefault:"/api"`
	SwaggerPath string `env:"SWAGGER_PATH" envDefault:"/docs"`
	CORSOrigin  string `env:"CORS_ORIGIN" envDefault:"*"`
	LogLevel    string `env:"LOG_LEVEL" envDefault:"debug"`
}

// Load reads .env if present, parses environment variables, and validates configuration.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("invalid environment configuration: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid PORT %d: must be between 1 and 65535", c.Port)
	}

	validEnvs := []string{"development", "staging", "production", "test"}
	if !slices.Contains(validEnvs, strings.ToLower(c.AppEnv)) {
		return fmt.Errorf("invalid APP_ENV %q: must be one of %v", c.AppEnv, validEnvs)
	}

	validLevels := []string{"debug", "info", "warn", "error"}
	if !slices.Contains(validLevels, strings.ToLower(c.LogLevel)) {
		return fmt.Errorf("invalid LOG_LEVEL %q: must be one of %v", c.LogLevel, validLevels)
	}

	if !strings.HasPrefix(c.APIPrefix, "/") {
		return fmt.Errorf("invalid API_PREFIX %q: must start with '/'", c.APIPrefix)
	}

	if !strings.HasPrefix(c.SwaggerPath, "/") {
		return fmt.Errorf("invalid SWAGGER_PATH %q: must start with '/'", c.SwaggerPath)
	}

	return nil
}

// Address returns the listen address in 0.0.0.0:<PORT> format.
func (c *Config) Address() string {
	return fmt.Sprintf("0.0.0.0:%d", c.Port)
}
