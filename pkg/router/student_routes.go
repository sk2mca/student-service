package router

import (
	"bms.com/pkg/handler"
	"github.com/go-chi/chi/v5"
)

func StudentRoutes(r chi.Router, h *handler.StudentHandler) {

	r.Route("/students", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
	})

}
