package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"equipment-booking/internal/config"
	"equipment-booking/internal/db"
	"equipment-booking/internal/handler"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	server := &http.Server{
		Addr:    cfg.Address(),
		Handler: handler.NewRouter(pool),
	}

	log.Printf("starting server on %s", cfg.Address())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
