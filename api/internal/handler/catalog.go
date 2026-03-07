package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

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
