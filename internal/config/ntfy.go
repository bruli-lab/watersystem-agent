package config

import "github.com/caarlos0/env/v11"

type Ntfy struct {
	URL      string `env:"NTFY_URL,required,notEmpty"`
	Topic    string `env:"NTFY_TOPIC,required,notEmpty"`
	User     string `env:"NTFY_USER,required,notEmpty"`
	Password string `env:"NTFY_PASSWORD,required,notEmpty"`
}

func NewNtfy() (*Ntfy, error) {
	conf, err := env.ParseAs[Ntfy]()
	if err != nil {
		return nil, err
	}
	return &conf, nil
}
