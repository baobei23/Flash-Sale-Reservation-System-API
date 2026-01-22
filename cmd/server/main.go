package main

import (
	"log"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/api"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/env"
)

func main() {

	cfg := api.Config{
		Port: env.GetString("PORT", ":8080"),
	}

	//application
	app := &api.Application{
		Config: cfg,
	}

	mux := app.Mount()

	log.Fatal(app.Run(mux))

}
