package main

import (
	"log"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/api"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/db"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/env"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	cfg := api.Config{
		Port: env.GetString("PORT", ":8080"),
		Db: api.DbConfig{
			Addr:         env.GetString("DB_ADDR", "postgres://postgres:postgres@localhost:5432/flash-sale-reservation-system?sslmode=disable"),
			MaxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 25),
			MaxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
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

	//application
	app := &api.Application{
		Config: cfg,
	}

	mux := app.Mount()

	log.Fatal(app.Run(mux))

}
