package main

import (
	"log"
	"time"

	_ "github.com/baobei23/flash-sale-reservation-system-api/docs"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/api"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/auth"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/db"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/env"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/ratelimiter"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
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

// @BasePath	/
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
			Enabled:              env.GetBool("RATE_LIMITER_ENABLED", true),
		},
		Auth: api.AuthConfig{
			Secret: env.GetString("AUTH_SECRET", "example-secret"),
			Exp:    time.Hour * 24,
			Iss:    env.GetString("AUTH_ISS", "flash-sale-reservation-system"),
		},
	}

	// Main Database
	db, err := db.New(
		cfg.Db.Addr,
		cfg.Db.MaxOpenConns,
		cfg.Db.MaxIdleConns,
		cfg.Db.MaxIdleTime,
	)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	log.Println("database connection pool established")

	// Rate limiter
	rateLimiter := ratelimiter.NewFixedWindowLimiter(
		cfg.RateLimiter.RequestsPerTimeFrame,
		cfg.RateLimiter.TimeFrame,
	)

	// Authenticator
	authenticator := auth.NewJWTAuthenticator(
		cfg.Auth.Secret,
		cfg.Auth.Iss,
		cfg.Auth.Iss,
	)

	// Repository
	repository := repository.NewRepository(db)

	//application
	app := &api.Application{
		Config:        cfg,
		RateLimiter:   rateLimiter,
		Authenticator: authenticator,
		Repository:    repository,
	}

	mux := app.Mount()

	log.Fatal(app.Run(mux))

}
