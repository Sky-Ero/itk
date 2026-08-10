package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type HTTP struct {
	Port         string        `env:"PORT" envDefault:"8080"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout  time.Duration `env:"IDLE_TIMEOUT" envDefault:"15s"`
}

type Postgres struct {
	DSN             string        `env:"DSN"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS" envDefault:"25"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS" envDefault:"25"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"5m"`
}

type Log struct {
	Level  string `env:"LEVEL"`
	Format string `env:"FORMAT"`
}

func Load[T any](prefix string) (T, error) {
	opts := env.Options{
		Prefix: prefix,
	}
	return env.ParseAsWithOptions[T](opts)
}
