package types

// Model represents a Hugging Face model from the HF Hub API.
type Model struct {
	ID           string   `json:"id"`
	Author       string   `json:"author"`
	PipelineTag  string   `json:"pipelineTag"`
	Downloads    int      `json:"downloads"`
	Likes        int      `json:"likes"`
	Tags         []string `json:"tags"`
	LastModified string   `json:"lastModified"`
}

// CatalogResponse is the paginated response from the catalog API.
type CatalogResponse struct {
	Models []Model `json:"models"`
	Total  int     `json:"total"`
}

// VRAMEstimate holds GPU memory estimation for running a model.
type VRAMEstimate struct {
	Bytes             int64   `json:"bytes"`
	GiB               float64 `json:"gib"`
	SuggestedGPUCount int     `json:"suggestedGpuCount"`
	Dtype             string  `json:"dtype"`
}

// ModelDetail extends Model with safetensors/parameter data and VRAM estimates.
type ModelDetail struct {
	Model
	SafetensorsParameters map[string]int64 `json:"safetensorsParameters,omitempty"`
	SafetensorsTotal      int64            `json:"safetensorsTotal,omitempty"`
	UsedStorage           int64            `json:"usedStorage,omitempty"`
	Architectures         []string         `json:"architectures,omitempty"`
	VRAMEstimates         []VRAMEstimate   `json:"vramEstimates,omitempty"`
}
