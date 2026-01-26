package service

import (
	"time"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/auth"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Auth        AuthConfig
	Reservation ReservationConfig
}

type AuthConfig struct {
	Exp time.Duration
	Iss string
}

type ReservationConfig struct {
	ExpiryDuration time.Duration
}

type Services struct {
	Auth         *AuthService
	Items        *ItemService
	Reservations *ReservationService
	Users        *UserService
}

func NewServices(repo repository.Repository, rdb *redis.Client, authenticator auth.Authenticator, cfg Config) Services {
	return Services{
		Auth:         NewAuthService(repo, authenticator, cfg.Auth),
		Items:        NewItemService(repo),
		Reservations: NewReservationService(repo, rdb, cfg.Reservation),
		Users:        NewUserService(repo),
	}
}
