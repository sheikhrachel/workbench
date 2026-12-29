package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sheikhrachel/workbench/handlers"
)

func TestServerRoutes(t *testing.T) {
	handler := newHandler(&handlers.Handler{})
	for _, tc := range []struct {
		path     string
		status   int
		contains string
	}{
		{"/health", http.StatusOK, `"health"`},
		{"/debug/vars", http.StatusOK, `"memstats"`},
		{"/swagger", http.StatusMovedPermanently, "/swagger/"},
		{"/swagger/", http.StatusOK, "Swagger UI"},
		{"/swagger/openapi.json", http.StatusOK, `"/health"`},
		{"/swagger/paths/health_check.json", http.StatusOK, `"408"`},
		{"/swagger/missing", http.StatusNotFound, ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
			if !strings.Contains(w.Body.String(), tc.contains) {
				t.Errorf("response missing %q", tc.contains)
			}
			if strings.Contains(w.Header().Get("Content-Type"), "application/json") && !json.Valid(w.Body.Bytes()) {
				t.Error("invalid JSON response")
			}
		})
	}
}
