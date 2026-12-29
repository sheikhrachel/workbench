package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestCORS(t *testing.T) {
	handler := WithMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		name, origin, method            string
		status                          int
		allow, expose, methods, headers string
	}{
		{"no origin", "", "GET", 200, "", "", "", ""},
		{"same origin", "https://example.com", "GET", 200, "", "", "", ""},
		{"cross origin", "https://client.example", "GET", 200, "*", "Content-Length", "", ""},
		{"preflight", "https://client.example", "OPTIONS", 204, "*", "", "GET,POST,PUT,DELETE", "*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "https://example.com/health", nil)
			req.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Errorf("status = %d, want %d", w.Code, tc.status)
			}
			for header, want := range map[string]string{
				"Access-Control-Allow-Origin":      tc.allow,
				"Access-Control-Expose-Headers":    tc.expose,
				"Access-Control-Allow-Methods":     tc.methods,
				"Access-Control-Allow-Headers":     tc.headers,
				"Access-Control-Allow-Credentials": "",
			} {
				if got := w.Header().Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
		})
	}
}

func TestRequestTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		handler := WithMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("partial"))
			<-r.Context().Done()
			if err := r.Context().Err(); err != context.DeadlineExceeded {
				t.Errorf("context error = %v", err)
			}
			<-done
			if _, err := w.Write([]byte("late")); err != http.ErrHandlerTimeout {
				t.Errorf("late write error = %v", err)
			}
		}))
		w := httptest.NewRecorder()
		start := time.Now()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		close(done)
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Errorf("timeout after %v, want 5s", elapsed)
		}
		if w.Code != http.StatusRequestTimeout || w.Body.String() != `"request timeout"` {
			t.Errorf("timeout response = %d %q", w.Code, w.Body.String())
		}
		if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
			t.Errorf("Content-Type = %q", got)
		}
	})
}

func TestServiceUnavailable(t *testing.T) {
	handler := WithMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusServiceUnavailable || w.Body.String() != "offline\n" {
		t.Errorf("response = %d %q", w.Code, w.Body.String())
	}
}

func TestPanicRecovery(t *testing.T) {
	handler := WithMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test")
	}))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}
