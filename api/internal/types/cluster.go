package types

// FieldDescriptor describes a single field from a CRD OpenAPI schema.
type FieldDescriptor struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Description string            `json:"description,omitempty"`
	Required    bool              `json:"required"`
	Enum        []string          `json:"enum,omitempty"`
	Default     any               `json:"default,omitempty"`
	Properties  []FieldDescriptor `json:"properties,omitempty"`
	Items       *FieldDescriptor  `json:"items,omitempty"`
}

// SchemaResponse is the API response for CRD schema queries.
type SchemaResponse struct {
	Group    string            `json:"group"`
	Version  string            `json:"version"`
	Resource string            `json:"resource"`
	Fields   []FieldDescriptor `json:"fields"`
}

// ClusterCondition represents a status condition on a cluster CR.
type ClusterCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	LastTransitionTime string `json:"lastTransitionTime,omitempty"`
	Reason             string `json:"reason,omitempty"`
	Message            string `json:"message,omitempty"`
}

// Cluster represents a cluster custom resource.
type Cluster struct {
	Name       string             `json:"name"`
	Namespace  string             `json:"namespace"`
	Spec       map[string]any     `json:"spec"`
	Conditions []ClusterCondition `json:"conditions"`
	Ready      bool               `json:"ready"`
	CreatedAt  string             `json:"createdAt"`
}

// WatchEvent represents a Kubernetes watch event for SSE streaming.
type WatchEvent struct {
	Type   string `json:"type"`
	Object any    `json:"object"`
}

// ProviderCondition represents a status condition on a provider CR.
type ProviderCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	LastTransitionTime string `json:"lastTransitionTime,omitempty"`
	Reason             string `json:"reason,omitempty"`
	Message            string `json:"message,omitempty"`
}

// Provider represents a cloud provider configuration.
type Provider struct {
	Name       string              `json:"name"`
	Type       string              `json:"type"`
	Conditions []ProviderCondition `json:"conditions"`
	Ready      bool                `json:"ready"`
	CreatedAt  string              `json:"createdAt"`
}
