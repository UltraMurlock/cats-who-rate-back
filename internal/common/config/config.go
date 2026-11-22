package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Auth     AuthConfig
	Database DatabaseConfig
	Server   ServerConfig
}

type AuthConfig struct {
	Secret string
	TTL    time.Duration
}

type DatabaseConfig struct {
	Driver string
	DSN    string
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

	viper.AutomaticEnv()
	viper.SetEnvPrefix("APP")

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
