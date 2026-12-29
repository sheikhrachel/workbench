package handlers

import (
	"io"
	"net/http"
)

// HealthCheck responds to deployment probes with a JSON string.
func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	io.WriteString(w, `"health"`)
}
