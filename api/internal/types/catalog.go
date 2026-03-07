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
