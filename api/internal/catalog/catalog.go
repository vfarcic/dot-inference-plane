package catalog

import (
	_ "embed"
	"fmt"
	"os"
	"sync"

	"github.com/vfarcic/dot-inference-plane/api/internal/types"
	"gopkg.in/yaml.v3"
)

//go:embed models.yaml
var embeddedModels []byte

// Store provides access to the model catalog.
// It lazy-loads and caches the parsed YAML data.
type Store struct {
	filePath string // optional override via env var
	models   []types.Model
	once     sync.Once
	err      error
}

// NewStore creates a new catalog Store.
// If filePath is non-empty, models are loaded from that file
// instead of the embedded default.
func NewStore(filePath string) *Store {
	return &Store{filePath: filePath}
}

// List returns all models in the catalog.
func (s *Store) List() ([]types.Model, error) {
	s.once.Do(func() {
		s.models, s.err = s.load()
	})
	return s.models, s.err
}

func (s *Store) load() ([]types.Model, error) {
	data := embeddedModels
	if s.filePath != "" {
		var err error
		data, err = os.ReadFile(s.filePath)
		if err != nil {
			return nil, fmt.Errorf("reading catalog file %s: %w", s.filePath, err)
		}
	}

	var cf types.CatalogFile
	if err := yaml.Unmarshal(data, &cf); err != nil {
		return nil, fmt.Errorf("parsing catalog YAML: %w", err)
	}
	return cf.Models, nil
}
