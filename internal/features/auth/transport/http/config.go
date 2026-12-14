package auth_transport_http

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	CookieSecure     bool          `envconfig:"COOKIE_SECURE" defaule:"false"`
	RefreshCookieTTL time.Duration `envconfig:"REFRESH_COOKIE_TTL" default:"720h"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("AUTH", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("get auth http config: %w", err))
	}
	return config
}
