package health

import (
	"encoding/json"
	"net/http"
	"time"
)

// Status represents a simple readiness/liveness payload.
type Status struct {
	Service   string    `json:"service"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

// Handler returns an HTTP handler that reports a healthy status.
func Handler(serviceName string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(Status{
			Service:   serviceName,
			Status:    "ok",
			Timestamp: time.Now().UTC(),
		})
	}
}
