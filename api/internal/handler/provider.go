package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
	"github.com/vfarcic/dot-inference-plane/api/internal/types"
)

const (
	providerSecretNamespace = "crossplane-system"
	providerTypeLabel       = "dot-ip.devopstoolkit.ai/provider-type"
)

type cloudProvider struct {
	typeName string
	group    string
	version  string
	resource string
	kind     string
}

var cloudProviders = []cloudProvider{
	{typeName: "aws", group: "aws.m.upbound.io", version: "v1beta1", resource: "clusterproviderconfigs", kind: "ClusterProviderConfig"},
	{typeName: "gcp", group: "gcp.m.upbound.io", version: "v1beta1", resource: "clusterproviderconfigs", kind: "ClusterProviderConfig"},
	{typeName: "azure", group: "azure.m.upbound.io", version: "v1beta1", resource: "clusterproviderconfigs", kind: "ClusterProviderConfig"},
}

// ProviderHandler handles provider CRUD API requests.
type ProviderHandler struct {
	k8sClient *k8s.Client
}

// NewProviderHandler creates a new ProviderHandler.
func NewProviderHandler(k8sClient *k8s.Client) *ProviderHandler {
	return &ProviderHandler{k8sClient: k8sClient}
}

// List returns all providers across all cloud types.
func (h *ProviderHandler) List(w http.ResponseWriter, r *http.Request) {
	var providers []types.Provider

	for _, cp := range cloudProviders {
		items, err := h.k8sClient.ListCR(r.Context(), cp.group, cp.version, cp.resource)
		if err != nil {
			slog.Debug("skipping provider type (CRD may not be installed)", "type", cp.typeName, "error", err)
			continue
		}
		for _, item := range items {
			providers = append(providers, unstructuredToProvider(item.Object, cp.typeName))
		}
	}

	if providers == nil {
		providers = []types.Provider{}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(providers); err != nil {
		slog.Error("failed to encode providers response", "error", err)
	}
}

// Create creates a new provider (Secret + ProviderConfig CR).
func (h *ProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string         `json:"name"`
		Type        string         `json:"type"`
		Credentials map[string]any `json:"credentials"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if body.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusUnprocessableEntity)
		return
	}
	if body.Credentials == nil {
		http.Error(w, `{"error":"credentials are required"}`, http.StatusUnprocessableEntity)
		return
	}

	// Find the cloud provider config
	var cp *cloudProvider
	for i := range cloudProviders {
		if cloudProviders[i].typeName == body.Type {
			cp = &cloudProviders[i]
			break
		}
	}
	if cp == nil {
		http.Error(w, `{"error":"unknown provider type, must be aws, gcp, or azure"}`, http.StatusUnprocessableEntity)
		return
	}

	// Build credential bytes
	credBytes, err := buildCredentialBytes(body.Type, body.Credentials)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnprocessableEntity)
		return
	}

	// Create the secret
	secretName := fmt.Sprintf("%s-creds", body.Type)
	err = h.k8sClient.CreateSecret(r.Context(), providerSecretNamespace, secretName, map[string][]byte{
		"credentials": credBytes,
		"creds":       credBytes,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			http.Error(w, `{"error":"provider already exists"}`, http.StatusConflict)
			return
		}
		slog.Error("failed to create provider secret", "error", err)
		http.Error(w, `{"error":"failed to create provider secret"}`, http.StatusInternalServerError)
		return
	}

	// Create the ProviderConfig CR
	spec := map[string]any{
		"credentials": map[string]any{
			"source": "Secret",
			"secretRef": map[string]any{
				"namespace": providerSecretNamespace,
				"name":      secretName,
				"key":       "credentials",
			},
		},
	}

	// Add provider-specific spec fields
	switch body.Type {
	case "gcp":
		projectID, _ := body.Credentials["projectId"].(string)
		if projectID == "" {
			// Try to extract from service account key JSON
			var saKey map[string]any
			if saKeyStr, ok := body.Credentials["serviceAccountKey"].(string); ok {
				_ = json.Unmarshal([]byte(saKeyStr), &saKey)
				projectID, _ = saKey["project_id"].(string)
			}
		}
		if projectID == "" {
			http.Error(w, `{"error":"GCP requires projectId or a service account key with project_id"}`, http.StatusUnprocessableEntity)
			return
		}
		spec["projectID"] = projectID
	case "azure":
		if clientID, ok := body.Credentials["clientId"].(string); ok && clientID != "" {
			spec["clientID"] = clientID
		}
		if tenantID, ok := body.Credentials["tenantId"].(string); ok && tenantID != "" {
			spec["tenantID"] = tenantID
		}
		if subscriptionID, ok := body.Credentials["subscriptionId"].(string); ok && subscriptionID != "" {
			spec["subscriptionID"] = subscriptionID
		}
	}
	labels := map[string]string{
		providerTypeLabel: body.Type,
	}

	obj, err := h.k8sClient.CreateClusterCR(r.Context(), cp.group, cp.version, cp.resource, cp.kind, body.Name, spec, labels)
	if err != nil {
		// Rollback: delete the secret
		if delErr := h.k8sClient.DeleteSecret(r.Context(), providerSecretNamespace, secretName); delErr != nil {
			slog.Error("failed to rollback provider secret", "error", delErr)
		}
		if strings.Contains(err.Error(), "already exists") {
			http.Error(w, `{"error":"provider already exists"}`, http.StatusConflict)
			return
		}
		slog.Error("failed to create provider config", "error", err)
		http.Error(w, `{"error":"failed to create provider config"}`, http.StatusInternalServerError)
		return
	}

	provider := unstructuredToProvider(obj.Object, body.Type)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(provider); err != nil {
		slog.Error("failed to encode provider response", "error", err)
	}
}

// Delete deletes a provider (ProviderConfig CR + Secret).
func (h *ProviderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}

	// Find which cloud type owns this provider
	var foundCP *cloudProvider
	for i := range cloudProviders {
		cp := &cloudProviders[i]
		_, err := h.k8sClient.GetCR(r.Context(), cp.group, cp.version, cp.resource, "", name)
		if err == nil {
			foundCP = cp
			break
		}
	}

	if foundCP == nil {
		http.Error(w, `{"error":"provider not found"}`, http.StatusNotFound)
		return
	}

	// Delete the ProviderConfig CR
	if err := h.k8sClient.DeleteClusterCR(r.Context(), foundCP.group, foundCP.version, foundCP.resource, name); err != nil {
		slog.Error("failed to delete provider config", "error", err)
		http.Error(w, `{"error":"failed to delete provider"}`, http.StatusInternalServerError)
		return
	}

	// Delete the secret
	secretName := fmt.Sprintf("%s-creds", foundCP.typeName)
	if err := h.k8sClient.DeleteSecret(r.Context(), providerSecretNamespace, secretName); err != nil {
		slog.Warn("failed to delete provider secret (may not exist)", "error", err)
	}

	w.WriteHeader(http.StatusNoContent)
}

func buildCredentialBytes(providerType string, credentials map[string]any) ([]byte, error) {
	switch providerType {
	case "aws":
		accessKey, _ := credentials["accessKeyId"].(string)
		secretKey, _ := credentials["secretAccessKey"].(string)
		if accessKey == "" || secretKey == "" {
			return nil, fmt.Errorf("AWS requires accessKeyId and secretAccessKey")
		}
		ini := fmt.Sprintf("[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n", accessKey, secretKey)
		return []byte(ini), nil
	case "gcp":
		serviceAccountKey, _ := credentials["serviceAccountKey"].(string)
		if serviceAccountKey == "" {
			return nil, fmt.Errorf("GCP requires serviceAccountKey")
		}
		return []byte(serviceAccountKey), nil
	case "azure":
		clientID, _ := credentials["clientId"].(string)
		clientSecret, _ := credentials["clientSecret"].(string)
		tenantID, _ := credentials["tenantId"].(string)
		subscriptionID, _ := credentials["subscriptionId"].(string)
		if clientID == "" || clientSecret == "" || tenantID == "" || subscriptionID == "" {
			return nil, fmt.Errorf("Azure requires clientId, clientSecret, tenantId, and subscriptionId")
		}
		azureCreds := map[string]string{
			"clientId":       clientID,
			"clientSecret":   clientSecret,
			"tenantId":       tenantID,
			"subscriptionId": subscriptionID,
		}
		data, err := json.Marshal(azureCreds)
		if err != nil {
			return nil, fmt.Errorf("marshaling Azure credentials: %w", err)
		}
		return data, nil
	default:
		return nil, fmt.Errorf("unknown provider type: %s", providerType)
	}
}

func unstructuredToProvider(obj map[string]any, providerType string) types.Provider {
	p := types.Provider{
		Type: providerType,
	}

	if meta, ok := obj["metadata"].(map[string]any); ok {
		if name, ok := meta["name"].(string); ok {
			p.Name = name
		}
		if ts, ok := meta["creationTimestamp"].(string); ok {
			p.CreatedAt = ts
		}
		// Try to get type from label if not provided
		if providerType == "" {
			if labels, ok := meta["labels"].(map[string]any); ok {
				if t, ok := labels[providerTypeLabel].(string); ok {
					p.Type = t
				}
			}
		}
	}

	// ProviderConfigs are passive configuration objects. If no conditions
	// report an error, the provider is considered ready/usable.
	p.Ready = true
	if status, ok := obj["status"].(map[string]any); ok {
		if conditions, ok := status["conditions"].([]any); ok {
			for _, cond := range conditions {
				if cm, ok := cond.(map[string]any); ok {
					pc := types.ProviderCondition{}
					if v, ok := cm["type"].(string); ok {
						pc.Type = v
					}
					if v, ok := cm["status"].(string); ok {
						pc.Status = v
					}
					if v, ok := cm["lastTransitionTime"].(string); ok {
						pc.LastTransitionTime = v
					}
					if v, ok := cm["reason"].(string); ok {
						pc.Reason = v
					}
					if v, ok := cm["message"].(string); ok {
						pc.Message = v
					}
					p.Conditions = append(p.Conditions, pc)
					if pc.Type == "Ready" && pc.Status == "False" {
						p.Ready = false
					}
				}
			}
		}
	}

	return p
}
