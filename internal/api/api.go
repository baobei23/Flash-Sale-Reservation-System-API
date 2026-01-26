package api

import (
	"time"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/auth"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/ratelimiter"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/service"
)

type Application struct {
	Config         Config
	RateLimiter    ratelimiter.Limiter
	ReserveLimiter ratelimiter.Limiter
	Authenticator  auth.Authenticator
	Repository     repository.Repository
	Services       service.Services
}

type Config struct {
	Port           string
	Db             DbConfig
	RateLimiter    ratelimiter.Config
	ReserveLimiter ratelimiter.Config
	Auth           AuthConfig
	Reservation    ReservationConfig
	Redis          RedisConfig
}

type DbConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type AuthConfig struct {
	Secret string
	Exp    time.Duration
	Iss    string
}

type ReservationConfig struct {
	ExpiryDuration time.Duration
	ExpiryInterval time.Duration
}
