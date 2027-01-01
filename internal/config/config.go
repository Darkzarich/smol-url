package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Env string

const (
	EnvLocal Env = "local"
	EnvDev   Env = "dev"
	EnvProd  Env = "prod"
)

type Config struct {
	Env         Env    `yaml:"env" env-default:"dev"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer  `yaml:"http_server"`
}

type HTTPServer struct {
	Address          string        `yaml:"address" env-default:"0.0.0.0:8080"`
	ReadWriteTimeout time.Duration `yaml:"timeout" env-default:"5s"`
	IdleTimeout      time.Duration `yaml:"idle_timeout" env-default:"60s"`
	User             string        `yaml:"user" env-required:"true"`
	Password         string        `yaml:"password" env-required:"true" env:"HTTP_SERVER_PASSWORD"`
}

func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, errors.New("configuration path is required")
	}

	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return Config{}, fmt.Errorf("read configuration %q: %w", path, err)
	}

	switch cfg.Env {
	case EnvLocal, EnvDev, EnvProd:
		return cfg, nil
	default:
		return Config{}, fmt.Errorf("unknown environment %q (expected local, dev, or prod)", cfg.Env)
	}
}
