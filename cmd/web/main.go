package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"equipment-booking/internal/auth"
	"equipment-booking/internal/config"
	"equipment-booking/internal/db"
	"equipment-booking/internal/handler"
	"equipment-booking/internal/repository"
	"equipment-booking/internal/service"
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

	userRepository := repository.NewUserRepository(pool)
	sessionRepository := repository.NewSessionRepository(pool)
	categoryRepository := repository.NewCategoryRepository(pool)
	equipmentRepository := repository.NewEquipmentRepository(pool)
	sessionManager := auth.NewSessionManager(sessionRepository, cfg.SessionSecret)
	authService := service.NewAuthService(userRepository, sessionManager)
	userService := service.NewUserService(userRepository)
	categoryService := service.NewCategoryService(categoryRepository)
	equipmentService := service.NewEquipmentService(equipmentRepository)
	bookingService := service.NewBookingService(pool)
	renderer := handler.NewRenderer("internal/templates")

	server := &http.Server{
		Addr: cfg.Address(),
		Handler: handler.NewRouter(
			pool,
			sessionManager,
			userRepository,
			userService,
			authService,
			categoryService,
			equipmentService,
			bookingService,
			renderer,
		),
	}

	log.Printf("starting server on %s", cfg.Address())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
