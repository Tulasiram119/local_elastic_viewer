package handlers

import (
	"encoding/json"
	"net/http"
)

// HealthHandler checks if the service is healthy
func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
