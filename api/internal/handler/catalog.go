package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/vfarcic/dot-inference-plane/api/internal/catalog"
)

// Catalog handles model catalog API requests.
type Catalog struct {
	store *catalog.Store
}

// NewCatalog creates a new Catalog handler.
func NewCatalog(store *catalog.Store) *Catalog {
	return &Catalog{store: store}
}

// List serves the full model catalog as JSON.
func (c *Catalog) List(w http.ResponseWriter, r *http.Request) {
	models, err := c.store.List()
	if err != nil {
		slog.Error("failed to load catalog", "error", err)
		http.Error(w, `{"error":"failed to load catalog"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(models); err != nil {
		slog.Error("failed to encode catalog", "error", err)
	}
}
