package api

import "github.com/baobei23/flash-sale-reservation-system-api/internal/ratelimiter"

type Application struct {
	Config      Config
	RateLimiter ratelimiter.Limiter
}

type Config struct {
	Port        string
	Db          DbConfig
	RateLimiter ratelimiter.Config
}

type DbConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}
