package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
	"github.com/vfarcic/dot-inference-plane/api/internal/types"
)

const (
	modelGroup    = "inference.devopstoolkit.ai"
	modelVersion  = "v1alpha1"
	modelResource = "llminferences"
)

// ModelHandler handles deployed model CRUD API requests.
type ModelHandler struct {
	k8sClient *k8s.Client
}

// NewModelHandler creates a new ModelHandler.
func NewModelHandler(k8sClient *k8s.Client) *ModelHandler {
	return &ModelHandler{k8sClient: k8sClient}
}

// List returns all deployed models across all namespaces.
func (h *ModelHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.k8sClient.ListCR(r.Context(), modelGroup, modelVersion, modelResource)
	if err != nil {
		slog.Error("failed to list models", "error", err)
		http.Error(w, `{"error":"failed to list models"}`, http.StatusInternalServerError)
		return
	}

	models := make([]types.DeployedModel, 0, len(items))
	for _, item := range items {
		models = append(models, unstructuredToDeployedModel(item.Object))
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(models); err != nil {
		slog.Error("failed to encode models response", "error", err)
	}
}

// Get returns a single deployed model by namespace and name.
func (h *ModelHandler) Get(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")
	name := r.PathValue("name")
	if namespace == "" || name == "" {
		http.Error(w, `{"error":"namespace and name are required"}`, http.StatusBadRequest)
		return
	}

	obj, err := h.k8sClient.GetCR(r.Context(), modelGroup, modelVersion, modelResource, namespace, name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, `{"error":"model not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("failed to get model", "error", err, "namespace", namespace, "name", name)
		http.Error(w, `{"error":"failed to get model"}`, http.StatusInternalServerError)
		return
	}

	model := unstructuredToDeployedModel(obj.Object)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(model); err != nil {
		slog.Error("failed to encode model response", "error", err)
	}
}

// Create creates a new deployed model (LLMInference CR).
func (h *ModelHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string         `json:"name"`
		Namespace   string         `json:"namespace"`
		Composition string         `json:"composition"`
		Spec        map[string]any `json:"spec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if body.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusUnprocessableEntity)
		return
	}
	if body.Namespace == "" {
		http.Error(w, `{"error":"namespace is required"}`, http.StatusUnprocessableEntity)
		return
	}
	if body.Spec == nil {
		http.Error(w, `{"error":"spec is required"}`, http.StatusUnprocessableEntity)
		return
	}

	// Set the composition reference if a composition is provided
	if body.Composition != "" {
		body.Spec["compositionRef"] = map[string]any{
			"name": body.Composition,
		}
	}

	obj, err := h.k8sClient.CreateCR(r.Context(), modelGroup, modelVersion, modelResource, body.Namespace, body.Name, body.Spec)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			http.Error(w, `{"error":"model already exists"}`, http.StatusConflict)
			return
		}
		slog.Error("failed to create model", "error", err, "namespace", body.Namespace, "name", body.Name)
		http.Error(w, `{"error":"failed to create model"}`, http.StatusInternalServerError)
		return
	}

	model := unstructuredToDeployedModel(obj.Object)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(model); err != nil {
		slog.Error("failed to encode model response", "error", err)
	}
}

// Delete deletes a deployed model by namespace and name.
func (h *ModelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")
	name := r.PathValue("name")
	if namespace == "" || name == "" {
		http.Error(w, `{"error":"namespace and name are required"}`, http.StatusBadRequest)
		return
	}

	err := h.k8sClient.DeleteCR(r.Context(), modelGroup, modelVersion, modelResource, namespace, name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, `{"error":"model not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("failed to delete model", "error", err, "namespace", namespace, "name", name)
		http.Error(w, `{"error":"failed to delete model"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func unstructuredToDeployedModel(obj map[string]any) types.DeployedModel {
	m := types.DeployedModel{
		Spec: make(map[string]any),
	}

	if meta, ok := obj["metadata"].(map[string]any); ok {
		if name, ok := meta["name"].(string); ok {
			m.Name = name
		}
		if ns, ok := meta["namespace"].(string); ok {
			m.Namespace = ns
		}
		if ts, ok := meta["creationTimestamp"].(string); ok {
			m.CreatedAt = ts
		}
	}

	if spec, ok := obj["spec"].(map[string]any); ok {
		m.Spec = spec
	}

	if status, ok := obj["status"].(map[string]any); ok {
		if conditions, ok := status["conditions"].([]any); ok {
			for _, cond := range conditions {
				if cm, ok := cond.(map[string]any); ok {
					mc := types.ModelCondition{}
					if v, ok := cm["type"].(string); ok {
						mc.Type = v
					}
					if v, ok := cm["status"].(string); ok {
						mc.Status = v
					}
					if v, ok := cm["lastTransitionTime"].(string); ok {
						mc.LastTransitionTime = v
					}
					if v, ok := cm["reason"].(string); ok {
						mc.Reason = v
					}
					if v, ok := cm["message"].(string); ok {
						mc.Message = v
					}
					m.Conditions = append(m.Conditions, mc)
					if mc.Type == "Ready" && mc.Status == "True" {
						m.Ready = true
					}
				}
			}
		}
	}

	return m
}
