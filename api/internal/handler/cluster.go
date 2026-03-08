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
	clusterGroup    = "devopstoolkit.ai"
	clusterVersion  = "v2"
	clusterResource = "clusters"
)

// ClusterHandler handles cluster CRUD API requests.
type ClusterHandler struct {
	k8sClient *k8s.Client
}

// NewClusterHandler creates a new ClusterHandler.
func NewClusterHandler(k8sClient *k8s.Client) *ClusterHandler {
	return &ClusterHandler{k8sClient: k8sClient}
}

// List returns all clusters across all namespaces.
func (h *ClusterHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.k8sClient.ListCR(r.Context(), clusterGroup, clusterVersion, clusterResource)
	if err != nil {
		slog.Error("failed to list clusters", "error", err)
		http.Error(w, `{"error":"failed to list clusters"}`, http.StatusInternalServerError)
		return
	}

	clusters := make([]types.Cluster, 0, len(items))
	for _, item := range items {
		clusters = append(clusters, unstructuredToCluster(item.Object))
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(clusters); err != nil {
		slog.Error("failed to encode clusters response", "error", err)
	}
}

// Get returns a single cluster by namespace and name.
func (h *ClusterHandler) Get(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")
	name := r.PathValue("name")
	if namespace == "" || name == "" {
		http.Error(w, `{"error":"namespace and name are required"}`, http.StatusBadRequest)
		return
	}

	obj, err := h.k8sClient.GetCR(r.Context(), clusterGroup, clusterVersion, clusterResource, namespace, name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, `{"error":"cluster not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("failed to get cluster", "error", err, "namespace", namespace, "name", name)
		http.Error(w, `{"error":"failed to get cluster"}`, http.StatusInternalServerError)
		return
	}

	cluster := unstructuredToCluster(obj.Object)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(cluster); err != nil {
		slog.Error("failed to encode cluster response", "error", err)
	}
}

// Create creates a new cluster.
func (h *ClusterHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	// Set the composition selector using the provider label.
	// The KCL pipelines in compositions read compositionSelector.matchLabels.provider.
	if body.Composition != "" {
		// Extract the provider from the composition name (e.g. "cluster-aws" -> "aws")
		provider := body.Composition
		if parts := strings.SplitN(body.Composition, "-", 2); len(parts) == 2 {
			provider = parts[1]
		}
		body.Spec["crossplane"] = map[string]any{
			"compositionSelector": map[string]any{
				"matchLabels": map[string]any{
					"provider": provider,
				},
			},
		}
	}

	obj, err := h.k8sClient.CreateCR(r.Context(), clusterGroup, clusterVersion, clusterResource, body.Namespace, body.Name, body.Spec)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			http.Error(w, `{"error":"cluster already exists"}`, http.StatusConflict)
			return
		}
		slog.Error("failed to create cluster", "error", err, "namespace", body.Namespace, "name", body.Name)
		http.Error(w, `{"error":"failed to create cluster"}`, http.StatusInternalServerError)
		return
	}

	cluster := unstructuredToCluster(obj.Object)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(cluster); err != nil {
		slog.Error("failed to encode cluster response", "error", err)
	}
}

// Delete deletes a cluster by namespace and name.
func (h *ClusterHandler) Delete(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")
	name := r.PathValue("name")
	if namespace == "" || name == "" {
		http.Error(w, `{"error":"namespace and name are required"}`, http.StatusBadRequest)
		return
	}

	err := h.k8sClient.DeleteCR(r.Context(), clusterGroup, clusterVersion, clusterResource, namespace, name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, `{"error":"cluster not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("failed to delete cluster", "error", err, "namespace", namespace, "name", name)
		http.Error(w, `{"error":"failed to delete cluster"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Namespaces returns all namespace names in the cluster.
func (h *ClusterHandler) Namespaces(w http.ResponseWriter, r *http.Request) {
	names, err := h.k8sClient.ListNamespaces(r.Context())
	if err != nil {
		slog.Error("failed to list namespaces", "error", err)
		http.Error(w, `{"error":"failed to list namespaces"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(names); err != nil {
		slog.Error("failed to encode namespaces response", "error", err)
	}
}

// Compositions returns composition names for the cluster CRD type.
func (h *ClusterHandler) Compositions(w http.ResponseWriter, r *http.Request) {
	group := r.PathValue("group")
	version := r.PathValue("version")
	kind := r.PathValue("kind")
	if group == "" || version == "" || kind == "" {
		http.Error(w, `{"error":"group, version, and kind are required"}`, http.StatusBadRequest)
		return
	}

	apiVersion := group + "/" + version
	names, err := h.k8sClient.ListCompositions(r.Context(), apiVersion, kind)
	if err != nil {
		slog.Error("failed to list compositions", "error", err)
		http.Error(w, `{"error":"failed to list compositions"}`, http.StatusInternalServerError)
		return
	}
	if names == nil {
		names = []string{}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(names); err != nil {
		slog.Error("failed to encode compositions response", "error", err)
	}
}

func unstructuredToCluster(obj map[string]any) types.Cluster {
	c := types.Cluster{
		Spec: make(map[string]any),
	}

	if meta, ok := obj["metadata"].(map[string]any); ok {
		if name, ok := meta["name"].(string); ok {
			c.Name = name
		}
		if ns, ok := meta["namespace"].(string); ok {
			c.Namespace = ns
		}
		if ts, ok := meta["creationTimestamp"].(string); ok {
			c.CreatedAt = ts
		}
	}

	if spec, ok := obj["spec"].(map[string]any); ok {
		c.Spec = spec
	}

	if status, ok := obj["status"].(map[string]any); ok {
		if conditions, ok := status["conditions"].([]any); ok {
			for _, cond := range conditions {
				if cm, ok := cond.(map[string]any); ok {
					cc := types.ClusterCondition{}
					if v, ok := cm["type"].(string); ok {
						cc.Type = v
					}
					if v, ok := cm["status"].(string); ok {
						cc.Status = v
					}
					if v, ok := cm["lastTransitionTime"].(string); ok {
						cc.LastTransitionTime = v
					}
					if v, ok := cm["reason"].(string); ok {
						cc.Reason = v
					}
					if v, ok := cm["message"].(string); ok {
						cc.Message = v
					}
					c.Conditions = append(c.Conditions, cc)
					if cc.Type == "Ready" && cc.Status == "True" {
						c.Ready = true
					}
				}
			}
		}
	}

	return c
}
