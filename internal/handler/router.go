package handler

import (
	"context"
	"net/http"
	"time"

	appmiddleware "equipment-booking/internal/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type SessionManager interface {
	appmiddleware.SessionValidator
	SessionCookies
}

func NewRouter(
	db Pinger,
	sessions SessionManager,
	users appmiddleware.UserGetter,
	userService UserManager,
	authService AuthService,
	categoryService CategoryService,
	equipmentService EquipmentService,
	bookingService BookingService,
	renderer *Renderer,
) http.Handler {
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	r.Use(appmiddleware.LoadUser(sessions, users))

	authHandler := NewAuthHandler(authService, sessions, renderer)
	categoryHandler := NewCategoryHandler(categoryService)
	equipmentHandler := NewEquipmentHandler(equipmentService, categoryService, renderer)
	bookingHandler := NewBookingHandler(bookingService, renderer)
	userHandler := NewUserHandler(userService, renderer)

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("internal/static"))))

	r.Get("/", Home(renderer))
	r.Get("/login", authHandler.LoginPage)
	r.Get("/register", authHandler.RegisterPage)
	r.Get("/health", Health(db))
	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)
	r.Post("/logout", authHandler.Logout)

	r.Get("/categories", categoryHandler.List)
	r.Get("/equipment", equipmentHandler.List)
	r.Get("/equipment/{id}", equipmentHandler.GetByID)

	r.Group(func(r chi.Router) {
		r.Use(appmiddleware.RequireUser)

		r.Get("/profile", userHandler.Profile)
		r.Post("/bookings", bookingHandler.Create)
		r.Get("/my/bookings", bookingHandler.MyBookings)
		r.Get("/bookings/{id}", bookingHandler.GetByID)
		r.Post("/bookings/{id}/cancel", bookingHandler.Cancel)
		r.Patch("/bookings/{id}/cancel", bookingHandler.Cancel)
	})

	r.Group(func(r chi.Router) {
		r.Use(appmiddleware.RequireAdmin)

		r.Post("/admin/categories", categoryHandler.Create)
		r.Put("/admin/categories/{id}", categoryHandler.Update)
		r.Post("/admin/categories/{id}/update", categoryHandler.Update)

		r.Get("/admin/equipment", equipmentHandler.AdminList)
		r.Post("/admin/equipment", equipmentHandler.Create)
		r.Get("/admin/equipment/{id}/edit", equipmentHandler.EditPage)
		r.Put("/admin/equipment/{id}", equipmentHandler.Update)
		r.Post("/admin/equipment/{id}/update", equipmentHandler.Update)
		r.Patch("/admin/equipment/{id}/status", equipmentHandler.ChangeStatus)
		r.Post("/admin/equipment/{id}/status", equipmentHandler.ChangeStatus)
		r.Patch("/admin/equipment/{id}/deactivate", equipmentHandler.Deactivate)
		r.Post("/admin/equipment/{id}/deactivate", equipmentHandler.Deactivate)

		r.Get("/admin/bookings", bookingHandler.AdminList)
		r.Post("/admin/bookings/{id}/cancel", bookingHandler.AdminCancel)
		r.Patch("/admin/bookings/{id}/cancel", bookingHandler.AdminCancel)
		r.Get("/admin/users", userHandler.AdminList)
		r.Patch("/admin/users/{id}/role", userHandler.UpdateRole)
		r.Post("/admin/users/{id}/role", userHandler.UpdateRole)
	})

	return r
}

func Home(renderer *Renderer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		renderer.Render(w, r, "home.html", PageData{Title: "Главная"})
	}
}

func Health(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}
}
