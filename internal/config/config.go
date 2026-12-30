package config

import (
	"net"
	"net/url"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	InfluxDBURL      string `env:"INFLUXDB_URL,required,notEmpty"`
	InfluxDBToken    string `env:"INFLUXDB_TOKEN,required,notEmpty"`
	InfluxDBOrg      string `env:"INFLUXDB_ORG,required,notEmpty"`
	InfluxDBBucket   string `env:"INFLUXDB_BUCKET,required,notEmpty"`
	PostgresHost     string `env:"POSTGRES_HOST,required,notEmpty"`
	PostgresPort     string `env:"POSTGRES_PORT,required,notEmpty"`
	PostgresDatabase string `env:"POSTGRES_DATABASE,required,notEmpty"`
	PostgresUser     string `env:"POSTGRES_USER,required,notEmpty"`
	PostgresPassword string `env:"POSTGRES_PASSWORD,required,notEmpty"`
	PostgresSSLMode  string `env:"POSTGRES_SSLMODE" envDefault:"disable"`
	ZonesFile        string `env:"ZONES_FILE" envDefault:"config/zones.json"`
	TimeZone         string `env:"TIME_ZONE" envDefault:"Europe/Madrid"`
}

func New() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) PostgresReadOnlyDataSource() string {
	dataSource := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.PostgresUser, c.PostgresPassword),
		Host:   net.JoinHostPort(c.PostgresHost, c.PostgresPort),
		Path:   c.PostgresDatabase,
		RawQuery: url.Values{
			"sslmode":                       {c.PostgresSSLMode},
			"default_transaction_read_only": {"on"},
			"connect_timeout":               {"10"},
		}.Encode(),
	}
	return dataSource.String()
}
