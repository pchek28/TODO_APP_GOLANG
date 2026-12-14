package core_sso

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Addr   string `envconfig:"ADDR" required:"true"`
	Issuer string `envconfig:"ISSUER" default:"sso"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("SSO", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("get sso config: %w", err))
	}

	return config
}
