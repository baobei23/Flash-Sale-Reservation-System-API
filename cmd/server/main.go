package main

import (
	"context"
	"log"
	"time"

	_ "github.com/baobei23/flash-sale-reservation-system-api/docs"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/api"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/auth"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/db"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/env"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/ratelimiter"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/service"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//	@title			Flash Sale Reservation System API
//	@description	API for Flash Sale Reservation System, a system for managing flash sales
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@BasePath	/

// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description				Description for what is this security definition being used for. value: "Bearer {token}"
func main() {

	cfg := api.Config{
		Port: env.GetString("PORT", ":8080"),
		Db: api.DbConfig{
			Addr:         env.GetString("DB_ADDR", "postgres://postgres:postgres@localhost:5432/flash-sale-reservation-system?sslmode=disable"),
			MaxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 25),
			MaxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		RateLimiter: ratelimiter.Config{
			RequestsPerTimeFrame: env.GetInt("RATELIMITER_REQUESTS_COUNT", 20),
			TimeFrame:            time.Second * 5,
			Enabled:              env.GetBool("RATELIMITER_ENABLED", true),
		},
		ReserveLimiter: ratelimiter.Config{
			RequestsPerTimeFrame: env.GetInt("RESERVE_RATELIMITER_REQUESTS_COUNT", 5),
			TimeFrame:            time.Second,
			Enabled:              env.GetBool("RESERVE_RATELIMITER_ENABLED", true),
		},
		Auth: api.AuthConfig{
			Secret: env.GetString("AUTH_SECRET", "example-secret"),
			Exp:    time.Hour * 24,
			Iss:    env.GetString("AUTH_ISS", "flash-sale-reservation-system"),
		},
		Reservation: api.ReservationConfig{
			ExpiryDuration: env.GetDuration("RESERVATION_EXPIRY_DURATION", 15*time.Minute),
			ExpiryInterval: env.GetDuration("RESERVATION_EXPIRY_INTERVAL", time.Minute),
		},
		Redis: api.RedisConfig{
			Addr:     env.GetString("REDIS_ADDR", "localhost:6379"),
			Password: env.GetString("REDIS_PASSWORD", ""),
			DB:       env.GetInt("REDIS_DB", 0),
		},
	}

	// Main Database
	dbConn, err := db.New(
		cfg.Db.Addr,
		cfg.Db.MaxOpenConns,
		cfg.Db.MaxIdleConns,
		cfg.Db.MaxIdleTime,
	)
	if err != nil {
		log.Fatal(err)
	}

	defer dbConn.Close()
	log.Println("database connection pool established")

	// Redis
	rdb, err := db.NewRedis(
		cfg.Redis.Addr,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer rdb.Close()
	log.Println("redis connection established")

	// Rate limiter
	rateLimiter := ratelimiter.NewFixedWindowLimiter(
		cfg.RateLimiter.RequestsPerTimeFrame,
		cfg.RateLimiter.TimeFrame,
	)
	reserveLimiter := ratelimiter.NewFixedWindowLimiter(
		cfg.ReserveLimiter.RequestsPerTimeFrame,
		cfg.ReserveLimiter.TimeFrame,
	)

	// Authenticator
	authenticator := auth.NewJWTAuthenticator(
		cfg.Auth.Secret,
		cfg.Auth.Iss,
		cfg.Auth.Iss,
	)

	// Repository
	repository := repository.NewRepository(dbConn)

	services := service.NewServices(
		repository,
		rdb,
		authenticator,
		service.Config{
			Auth: service.AuthConfig{
				Exp: cfg.Auth.Exp,
				Iss: cfg.Auth.Iss,
			},
			Reservation: service.ReservationConfig{
				ExpiryDuration: cfg.Reservation.ExpiryDuration,
			},
		},
	)

	//application
	app := &api.Application{
		Config:         cfg,
		RateLimiter:    rateLimiter,
		ReserveLimiter: reserveLimiter,
		Authenticator:  authenticator,
		Repository:     repository,
		Services:       services,
	}

	mux := app.Mount()

	go services.Reservations.StartExpiryScheduler(context.Background(), cfg.Reservation.ExpiryInterval)

	log.Fatal(app.Run(mux))

}
