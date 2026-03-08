package types

// ModelCondition represents a Crossplane-style status condition on a deployed model.
type ModelCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	LastTransitionTime string `json:"lastTransitionTime,omitempty"`
	Reason             string `json:"reason,omitempty"`
	Message            string `json:"message,omitempty"`
}

// DeployedModel represents a deployed LLMInference custom resource.
type DeployedModel struct {
	Name       string            `json:"name"`
	Namespace  string            `json:"namespace"`
	Spec       map[string]any    `json:"spec"`
	Conditions []ModelCondition  `json:"conditions"`
	Ready      bool              `json:"ready"`
	CreatedAt  string            `json:"createdAt"`
}
