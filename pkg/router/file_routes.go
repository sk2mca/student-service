package router

import (
	"bms.com/pkg/handler"
	"github.com/go-chi/chi/v5"
)

func FileRoutes(r chi.Router, h *handler.FileHandler) {

	r.Route("/files", func(r chi.Router) {

		r.Post("/upload", h.FileUpload)

		r.Get("/download", h.FileDownload)

		r.Delete("/delete", h.FileDelete)

	})

}
