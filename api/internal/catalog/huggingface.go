package catalog

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/vfarcic/dot-inference-plane/api/internal/types"
)

const (
	hfAPIBase   = "https://huggingface.co/api/models"
	cacheTTL    = 5 * time.Minute
	defaultSort = "trendingScore"
)

// hfModel is the JSON shape returned by the Hugging Face API.
type hfModel struct {
	ID           string   `json:"id"`
	Author       string   `json:"author"`
	PipelineTag  string   `json:"pipeline_tag"`
	Downloads    int      `json:"downloads"`
	Likes        int      `json:"likes"`
	Tags         []string `json:"tags"`
	LastModified string   `json:"lastModified"`
	CreatedAt    string   `json:"createdAt"`
}

// cacheEntry holds cached results for a specific query.
type cacheEntry struct {
	models    []types.Model
	fetchedAt time.Time
}

// HFClient fetches model data from the Hugging Face Hub API.
type HFClient struct {
	httpClient *http.Client
	mu         sync.RWMutex
	cache      map[string]cacheEntry
}

// NewHFClient creates a new Hugging Face API client.
func NewHFClient() *HFClient {
	return &HFClient{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		cache:      make(map[string]cacheEntry),
	}
}

// QueryParams holds the parameters for listing models.
type QueryParams struct {
	Search string
	Sort   string
	Limit  int
	Offset int
	Filter string
}

// List fetches models from the HF API with caching.
func (c *HFClient) List(params QueryParams) (*types.CatalogResponse, error) {
	if params.Limit <= 0 {
		params.Limit = 20
	}
	if params.Sort == "" {
		params.Sort = defaultSort
	}

	cacheKey := fmt.Sprintf("%s|%s|%s|%d|%d", params.Search, params.Sort, params.Filter, params.Limit, params.Offset)

	c.mu.RLock()
	if entry, ok := c.cache[cacheKey]; ok && time.Since(entry.fetchedAt) < cacheTTL {
		c.mu.RUnlock()
		return &types.CatalogResponse{
			Models: entry.models,
			Total:  len(entry.models),
		}, nil
	}
	c.mu.RUnlock()

	models, err := c.fetch(params)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.cache[cacheKey] = cacheEntry{models: models, fetchedAt: time.Now()}
	c.mu.Unlock()

	return &types.CatalogResponse{
		Models: models,
		Total:  len(models),
	}, nil
}

func (c *HFClient) fetch(params QueryParams) ([]types.Model, error) {
	u, _ := url.Parse(hfAPIBase)
	q := u.Query()
	q.Set("sort", params.Sort)
	q.Set("limit", strconv.Itoa(params.Limit))
	q.Set("offset", strconv.Itoa(params.Offset))
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Filter != "" {
		q.Set("filter", params.Filter)
	}
	u.RawQuery = q.Encode()

	resp, err := c.httpClient.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("huggingface API request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("huggingface API returned %d: %s", resp.StatusCode, string(body))
	}

	var hfModels []hfModel
	if err := json.NewDecoder(resp.Body).Decode(&hfModels); err != nil {
		return nil, fmt.Errorf("decoding huggingface response: %w", err)
	}

	models := make([]types.Model, len(hfModels))
	for i, m := range hfModels {
		lastMod := m.LastModified
		if lastMod == "" {
			lastMod = m.CreatedAt
		}
		models[i] = types.Model{
			ID:           m.ID,
			Author:       m.Author,
			PipelineTag:  m.PipelineTag,
			Downloads:    m.Downloads,
			Likes:        m.Likes,
			Tags:         m.Tags,
			LastModified: lastMod,
		}
	}
	return models, nil
}
