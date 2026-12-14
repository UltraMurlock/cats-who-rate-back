package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Auth     AuthConfig
	Database DatabaseConfig
	CORS     CORSConfig
	Server   ServerConfig
}

type AuthConfig struct {
	Secret string
	TTL    time.Duration
}

type DatabaseConfig struct {
	DSN string
}

type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
	MaxAge         string   `mapstructure:"max_age"`
}

type ServerConfig struct {
	Host string
	Port int
}

func (c ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func Load() (*Config, error) {
	viper.SetConfigFile("config.yaml")
	viper.SetEnvPrefix("APP")
	viper.AutomaticEnv()

	viper.SetDefault("cors.allowed_origins", []string{"*"})
	viper.SetDefault("cors.allowed_methods", []string{
		"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS",
	})
	viper.SetDefault("cors.allowed_headers", []string{
		"Authorization", "Content-Type", "Accept", "Origin",
	})
	viper.SetDefault("cors.max_age", "3600")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}
