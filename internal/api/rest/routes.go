package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"github.com/mohashari/asyioflow-engine/internal/metrics"
)

func NewRouter(e *engine.Engine) http.Handler {
	h := &Handler{engine: e}
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/jobs", h.listJobs)
		r.Post("/jobs", h.submitJob)
		r.Get("/jobs/{id}", h.getJob)
		r.Delete("/jobs/{id}", h.cancelJob)
	})
	r.Get("/metrics", metrics.Handler().ServeHTTP)
	return r
}
