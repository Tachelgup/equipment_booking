package main

import (
	"log"
	"net/http"

	"equipment-booking/internal/config"
	"equipment-booking/internal/handler"
)

func main() {
	cfg := config.Load()

	server := &http.Server{
		Addr:    cfg.Address(),
		Handler: handler.NewRouter(),
	}

	log.Printf("starting server on %s", cfg.Address())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
