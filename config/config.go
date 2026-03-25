package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string `yaml:"env" env:"ENV" env-default:"local"`
	HTTPPort int    `yaml:"http+port" env:"HTTP_PORT" env-default:"8080"`

	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" env-requred:"true"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"8080"`
	Name     string `yaml:"name" env:"DB_NAME" env-required:"true"`
	User     string `yaml:"user" env:"DB_USER" env-required:"true"`
	Password string `yaml:"password" env:"DB_PASSWORD" env-required:"true"`
	MaxConns int    `yaml:"max_conns" env:"MAX_CONNS" env-default:"25"`
}

type RedisConfig struct {
	Host     string `yaml:"host" env:"REDIS_HOST" env-required:"true"`
	Port     int    `yaml:"port" env:"REDIS_PORT" env-default:"6379"`
	Password string `yaml:"password" env:"REDIS_PASSWORD" env-required:"true"`
	DB       int    `yaml:"db" env:"REDIS_DB" env-default:"0"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config/config.yaml"
	}
	cfg := &Config{}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := cleanenv.ReadEnv(cfg); err != nil {
			log.Fatalf("failed to read env: %v", err)
		}
		return cfg
	}

	if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
		log.Fatalf("failed to read config file %s: %v", configPath, err)
	}
	return cfg
}
