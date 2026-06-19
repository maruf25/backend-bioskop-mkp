package config

import (
	"os"
	"time"
)

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

func LoadJWTConfig() JWTConfig {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "rahasia-default"
	}

	return JWTConfig{
		Secret:     secret,
		Expiration: 24 * time.Hour,
	}
}
