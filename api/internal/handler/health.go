package handler

import (
	"net/http"

	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
)

// Health provides liveness and readiness HTTP handlers.
type Health struct {
	k8sClient *k8s.Client
}

// NewHealth creates a Health handler set.
func NewHealth(k8sClient *k8s.Client) *Health {
	return &Health{k8sClient: k8sClient}
}

// Liveness is the /healthz handler. It always returns 200 OK
// as long as the process is running.
func (h *Health) Liveness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// Readiness is the /readyz handler. It returns 200 OK only when
// the Kubernetes client can reach the API server.
func (h *Health) Readiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := h.k8sClient.Healthy(r.Context()); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"status":"unavailable","reason":"kubernetes api unreachable"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
