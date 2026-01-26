package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (app *Application) Mount() http.Handler {

	router := gin.Default()
	router.Use(app.rateLimiterMiddleware())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	router.GET("/health", app.HealthCheck)

	router.POST("/auth/register", app.Register)
	router.POST("/auth/login", app.Login)

	router.GET("/items", app.ListItems)
	router.GET("/items/:id", app.GetItem)

	router.POST("/items", app.authTokenMiddleware(), app.requireRole("admin"), app.CreateItem)

	authenticated := router.Group("/")
	authenticated.Use(app.authTokenMiddleware())
	{
		authenticated.GET("/reservations", app.ListReservations)
		authenticated.POST("/reservations", app.reserveRateLimiterMiddleware(), app.ReserveItem)
		authenticated.POST("/reservations/:id/checkout", app.CheckoutReservation)
	}

	return router
}

func (app *Application) Run(mux http.Handler) error {
	srv := &http.Server{
		Addr:         app.Config.Port,
		Handler:      mux,
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  10 * time.Second,
	}

	//graceful shutdown
	shutdown := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)

		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		log.Println("signal caught")

		shutdown <- srv.Shutdown(ctx)
	}()

	log.Println("Server started")
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdown
	if err != nil {
		return err
	}

	log.Println("server has stopped")

	return nil
}
