package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"github.com/mohashari/asyioflow-engine/internal/metrics"
	"github.com/redis/go-redis/v9"
)

func NewRouter(e *engine.Engine, rdb *redis.Client) http.Handler {
	h := &Handler{engine: e, rdb: rdb}
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/jobs", h.listJobs)
		r.Post("/jobs", h.submitJob)
		// IMPORTANT: /jobs/stream BEFORE /jobs/{id} — static segment wins in chi radix-tree
		r.Get("/jobs/stream", h.streamJobs)
		r.Get("/jobs/{id}", h.getJob)
		r.Delete("/jobs/{id}", h.cancelJob)
	})
	r.Get("/metrics", metrics.Handler().ServeHTTP)
	return r
}
