package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"bms.com/pkg/container"
)

func SetupRouter(app *container.AppContainer) *chi.Mux {

	r := chi.NewRouter()

	// Production Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Health
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// API v1 grouping
	r.Route("/api/v1", func(r chi.Router) {
		StudentRoutes(r, app.StudentHandler)
		FileRoutes(r, app.FileHandler)
	})

	return r
}
