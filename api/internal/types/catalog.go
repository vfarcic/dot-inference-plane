package types

// CatalogFile is the top-level structure of models.yaml.
type CatalogFile struct {
	Models []Model `json:"models" yaml:"models"`
}

// Model represents a single model in the catalog.
type Model struct {
	ID         string      `json:"id" yaml:"id"`
	Name       string      `json:"name" yaml:"name"`
	Provider   string      `json:"provider" yaml:"provider"`
	Category   string      `json:"category" yaml:"category"`
	Params     string      `json:"params" yaml:"params"`
	License    string      `json:"license" yaml:"license"`
	UseCase    string      `json:"useCase" yaml:"useCase"`
	GPUConfigs []GPUConfig `json:"gpuConfigs" yaml:"gpuConfigs"`
}

// GPUConfig describes a GPU configuration for running a model.
type GPUConfig struct {
	GPU          string `json:"gpu" yaml:"gpu"`
	VRAM         string `json:"vram" yaml:"vram"`
	Count        int    `json:"count" yaml:"count"`
	Quantization string `json:"quantization" yaml:"quantization"`
}
