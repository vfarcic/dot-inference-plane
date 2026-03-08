package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
	"github.com/vfarcic/dot-inference-plane/api/internal/types"
)

// Schema handles CRD schema API requests.
type Schema struct {
	k8sClient *k8s.Client
}

// NewSchema creates a new Schema handler.
func NewSchema(k8sClient *k8s.Client) *Schema {
	return &Schema{k8sClient: k8sClient}
}

// Get serves the normalized CRD schema for a given group/version/resource.
func (s *Schema) Get(w http.ResponseWriter, r *http.Request) {
	group := r.PathValue("group")
	version := r.PathValue("version")
	resource := r.PathValue("resource")

	if group == "" || version == "" || resource == "" {
		http.Error(w, `{"error":"group, version, and resource are required"}`, http.StatusBadRequest)
		return
	}

	fields, err := s.k8sClient.GetCRDSchema(r.Context(), group, version, resource)
	if err != nil {
		slog.Error("failed to get CRD schema", "error", err, "group", group, "version", version, "resource", resource)
		http.Error(w, `{"error":"failed to get CRD schema"}`, http.StatusInternalServerError)
		return
	}

	resp := types.SchemaResponse{
		Group:    group,
		Version:  version,
		Resource: resource,
		Fields:   fields,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode schema response", "error", err)
	}
}
