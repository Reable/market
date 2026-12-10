package config

import (
	"errors"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

var (
	ErrEnvUnload = errors.New("Env is not loading")
	ErrEnvParse  = errors.New("Failed to parse config")
)

type Config struct {
	HTTP HTTPConfig `envPrefix:"HTTP_"`
}

type HTTPConfig struct {
	Addr            string        `env:"ADDR"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT"`
	WriteTimeout    time.Duration `env:"WRITE_TIMEOUT"`
	IdleTimeout     time.Duration `env:"IDLE_TIMEOUT"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT"`
	TLSCert         string        `env:"TLS_SERT"`
	TLSKey          string        `env:"TLS_KEY"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, ErrEnvUnload
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, ErrEnvParse
	}

	return &cfg, nil
}
