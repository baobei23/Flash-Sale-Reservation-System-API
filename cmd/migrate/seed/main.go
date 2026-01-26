package main

import (
	"log"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/db"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/env"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	addr := env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/flashsale?sslmode=disable")
	conn, err := db.New(addr, 3, 3, "15m")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	store := repository.NewRepository(conn)

	db.Seed(store, conn)
}
