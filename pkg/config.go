package pkg

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Server   ServerCfg   `envPrefix:"SERVER_"`
	JWT      JWTConfig   `envPrefix:"JWT_"`
	Database DatabaseCfg `envPrefix:"DB_"`
}

type ServerCfg struct {
	Port uint16 `env:"PORT" envDefault:"8080"`
}

type JWTConfig struct {
	SecretKey string        `env:"SECRET,required"`
	TTL       time.Duration `env:"TTL" envDefault:"24h"` // время жизни, например (24ч)
}
	
type DatabaseCfg struct {
	Host     string `env:"HOST,required"`
	Port     uint16 `env:"PORT" envDefault:"5432"`
	User     string `env:"USER,required"`
	Password string `env:"PASSWORD"`
	Name     string `env:"NAME,required"`
}

// LoadConfig читает всё из окружения
func LoadConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
