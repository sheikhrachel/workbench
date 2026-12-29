// Package router provides HTTP middleware shared by Workbench endpoints.
package router

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

const requestTimeout = 5 * time.Second

// WithMiddleware adds request logging, recovery, CORS and a request deadline.
func WithMiddleware(next http.Handler) http.Handler {
	timed := http.TimeoutHandler(next, requestTimeout, `"request timeout"`)
	handler := withCORS(timed)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// Share the deadline with responseWriter so it can identify timeouts.
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		response := &responseWriter{ResponseWriter: w, ctx: ctx, status: http.StatusOK}
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				slog.Error("handler panic", "panic", p, "stack", string(debug.Stack()))
				http.Error(response, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
			slog.Info("request", "method", r.Method, "path", r.URL.Path,
				"status", response.status, "duration", time.Since(start))
		}()
		handler.ServeHTTP(response, r.WithContext(ctx))
	})
}

type responseWriter struct {
	http.ResponseWriter
	ctx    context.Context
	status int
}

func (w *responseWriter) WriteHeader(status int) {
	// TimeoutHandler emits 503. Keep the API's JSON 408 for expired requests
	// while leaving a handler's own 503 response intact.
	if status == http.StatusServiceUnavailable && w.ctx.Err() == context.DeadlineExceeded {
		status = http.StatusRequestTimeout
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin != "http://"+r.Host && origin != "https://"+r.Host {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "*")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Access-Control-Expose-Headers", "Content-Length")
		}
		next.ServeHTTP(w, r)
	})
}
