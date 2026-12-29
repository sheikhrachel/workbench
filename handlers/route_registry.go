package handlers

import (
	"expvar"
	"net/http"
)

// RegisterRoutes adds the API endpoints to mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.HealthCheck)
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.Handle("GET /debug/vars", expvar.Handler())
	mux.Handle("GET /health/{$}", http.RedirectHandler("/health", http.StatusMovedPermanently))
	mux.Handle("GET /debug/vars/{$}", http.RedirectHandler("/debug/vars", http.StatusMovedPermanently))
}
