package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/gateways"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/routes"
)

func main() {
	db, err := database.NewSQliteConnection("arkyn.db")

	if err != nil {
		log.Fatal(err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	trafficSourceRepository := repositories.NewTrafficSourceGormRepository(db)
	webhookRepository := repositories.NewWebhookGormRepository(db)
	outgoingHostRepository := repositories.NewOutgoingHostGormRepository(db)
	outgoingPathRepository := repositories.NewOutgoingPathGormRepository(db)
	authGateway := &gateways.MockAuthGateway{}

	routes.RegisterTrafficSourceRoutes(
		mux,
		trafficSourceRepository,
		authGateway,
	)

	routes.RegisterWebhookRoutes(
		mux,
		trafficSourceRepository,
		webhookRepository,
		authGateway,
	)

	routes.RegisterOutgoingHostRoutes(
		mux,
		trafficSourceRepository,
		outgoingHostRepository,
		authGateway,
	)

	routes.RegisterOutgoingPathRoutes(
		mux,
		outgoingHostRepository,
		outgoingPathRepository,
		authGateway,
	)

	httpServer := &http.Server{
		Addr:         ":8082",
		Handler:      http.TimeoutHandler(mux, 10*time.Second, `{"message":"request timeout"}`),
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("Server error:", err)
		}
	}()

	log.Println("Server running on port :8082")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop

	log.Println("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Println("graceful shutdown failed:", err)
	}

	sqlDB, err := db.DB()

	if err == nil {
		sqlDB.Close()
	}

	log.Println("Server stopped")
}
