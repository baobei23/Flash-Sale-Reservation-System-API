package api

import (
	"time"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/auth"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/ratelimiter"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
)

type Application struct {
	Config        Config
	RateLimiter   ratelimiter.Limiter
	Authenticator auth.Authenticator
	Repository    repository.Repository
}

type Config struct {
	Port        string
	Db          DbConfig
	RateLimiter ratelimiter.Config
	Auth        AuthConfig
}

type DbConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}

type AuthConfig struct {
	Secret string
	Exp    time.Duration
	Iss    string
}
