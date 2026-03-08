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

// detailCacheEntry holds cached model detail results.
type detailCacheEntry struct {
	detail    *types.ModelDetail
	fetchedAt time.Time
}

// HFClient fetches model data from the Hugging Face Hub API.
type HFClient struct {
	httpClient  *http.Client
	mu          sync.RWMutex
	cache       map[string]cacheEntry
	detailMu    sync.RWMutex
	detailCache map[string]detailCacheEntry
}

// NewHFClient creates a new Hugging Face API client.
func NewHFClient() *HFClient {
	return &HFClient{
		httpClient:  &http.Client{Timeout: 15 * time.Second},
		cache:       make(map[string]cacheEntry),
		detailCache: make(map[string]detailCacheEntry),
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

// hfModelDetail is the JSON shape for a single-model detail response from HF API.
type hfModelDetail struct {
	hfModel
	Safetensors *struct {
		Parameters map[string]int64 `json:"parameters"`
		Total      int64            `json:"total"`
	} `json:"safetensors"`
	UsedStorage int64 `json:"usedStorage"`
	Config      *struct {
		Architectures []string `json:"architectures"`
	} `json:"config"`
}

// Get fetches a single model's detail from the HF API with caching.
func (c *HFClient) Get(id string) (*types.ModelDetail, error) {
	c.detailMu.RLock()
	if entry, ok := c.detailCache[id]; ok && time.Since(entry.fetchedAt) < cacheTTL {
		c.detailMu.RUnlock()
		return entry.detail, nil
	}
	c.detailMu.RUnlock()

	detail, err := c.fetchDetail(id)
	if err != nil {
		return nil, err
	}

	c.detailMu.Lock()
	c.detailCache[id] = detailCacheEntry{detail: detail, fetchedAt: time.Now()}
	c.detailMu.Unlock()

	return detail, nil
}

func (c *HFClient) fetchDetail(id string) (*types.ModelDetail, error) {
	u := hfAPIBase + "/" + id
	resp, err := c.httpClient.Get(u)
	if err != nil {
		return nil, fmt.Errorf("huggingface API request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("model not found: %s", id)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("huggingface API returned %d: %s", resp.StatusCode, string(body))
	}

	var m hfModelDetail
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decoding huggingface response: %w", err)
	}

	lastMod := m.LastModified
	if lastMod == "" {
		lastMod = m.CreatedAt
	}

	detail := &types.ModelDetail{
		Model: types.Model{
			ID:           m.ID,
			Author:       m.Author,
			PipelineTag:  m.PipelineTag,
			Downloads:    m.Downloads,
			Likes:        m.Likes,
			Tags:         m.Tags,
			LastModified: lastMod,
		},
		UsedStorage: m.UsedStorage,
	}

	if m.Safetensors != nil {
		detail.SafetensorsParameters = m.Safetensors.Parameters
		detail.SafetensorsTotal = m.Safetensors.Total

		// Compute VRAM estimates for each dtype present
		for dtype, count := range m.Safetensors.Parameters {
			detail.VRAMEstimates = append(detail.VRAMEstimates, EstimateVRAM(count, dtype))
		}
	}
	if m.Config != nil {
		detail.Architectures = m.Config.Architectures
	}

	return detail, nil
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
