package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/vfarcic/dot-inference-plane/api/internal/catalog"
)

// Catalog handles model catalog API requests.
type Catalog struct {
	hf *catalog.HFClient
}

// NewCatalog creates a new Catalog handler.
func NewCatalog(hf *catalog.HFClient) *Catalog {
	return &Catalog{hf: hf}
}

// Get serves a single model detail from the Hugging Face Hub API as JSON.
// The model ID is extracted from the wildcard path (e.g. /api/v1/catalog/meta-llama/Llama-3).
func (c *Catalog) Get(w http.ResponseWriter, r *http.Request) {
	// Extract model ID from the wildcard path
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"model ID is required"}`, http.StatusBadRequest)
		return
	}

	detail, err := c.hf.Get(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, `{"error":"model not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("failed to fetch model detail from Hugging Face", "error", err, "id", id)
		http.Error(w, `{"error":"failed to fetch model detail"}`, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(detail); err != nil {
		slog.Error("failed to encode model detail response", "error", err)
	}
}

// List serves models from the Hugging Face Hub API as JSON.
func (c *Catalog) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := 20
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	offset := 0
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	params := catalog.QueryParams{
		Search: q.Get("search"),
		Sort:   q.Get("sort"),
		Limit:  limit,
		Offset: offset,
		Filter: q.Get("filter"),
	}

	resp, err := c.hf.List(params)
	if err != nil {
		slog.Error("failed to fetch catalog from Hugging Face", "error", err)
		http.Error(w, `{"error":"failed to fetch catalog"}`, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode catalog response", "error", err)
	}
}
