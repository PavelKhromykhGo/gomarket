package config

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
