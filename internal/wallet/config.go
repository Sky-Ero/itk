package wallet

import "wallet/internal/platform/config"

type Config struct {
	Postgres config.Postgres `envPrefix:"POSTGRES_"`
	Log      config.Log      `envPrefix:"LOG_"`
	HTTP     config.HTTP     `envPrefix:"HTTP_"`

	ShardsCount    int `env:"WORKER_SHARDS" envDefault:"128"`
	BufferPerShard int `env:"WORKER_BUFFER" envDefault:"1000"`
}
