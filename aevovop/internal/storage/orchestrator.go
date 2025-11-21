package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/pocketbase/pocketbase"
)

// Orchestrator coordinates storage operations across multiple providers
type Orchestrator struct {
	app       *pocketbase.PocketBase
	providers map[string]Provider
	mu        sync.RWMutex
	stats     map[string]*ProviderStats
}

// NewOrchestrator creates a new storage orchestrator
func NewOrchestrator(app *pocketbase.PocketBase) *Orchestrator {
	return &Orchestrator{
		app:       app,
		providers: make(map[string]Provider),
		stats:     make(map[string]*ProviderStats),
	}
}

// RegisterProvider registers a storage provider
func (o *Orchestrator) RegisterProvider(provider Provider) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	name := provider.Name()
	if _, exists := o.providers[name]; exists {
		return fmt.Errorf("provider %s already registered", name)
	}

	o.providers[name] = provider
	o.stats[name] = &ProviderStats{
		Provider: name,
		Healthy:  true,
	}

	return nil
}

// GetProvider retrieves a provider by name
func (o *Orchestrator) GetProvider(name string) (Provider, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	provider, exists := o.providers[name]
	if !exists {
		return nil, fmt.Errorf("provider %s not found", name)
	}

	return provider, nil
}

// ListProviders returns all registered provider names
func (o *Orchestrator) ListProviders() []string {
	o.mu.RLock()
	defer o.mu.RUnlock()

	names := make([]string, 0, len(o.providers))
	for name := range o.providers {
		names = append(names, name)
	}

	return names
}

// Upload uploads data to multiple providers based on config
func (o *Orchestrator) Upload(ctx context.Context, req *UploadRequest, config *StorageConfig) ([]*UploadResponse, error) {
	providers := config.Providers
	if len(providers) == 0 {
		providers = o.getHealthyProviders(ctx)
	}

	redundancy := config.MinRedundancy
	if redundancy == 0 {
		redundancy = 3 // Default
	}

	// Read data into buffer
	data, err := io.ReadAll(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	// Upload to multiple providers concurrently
	results := make(chan *UploadResponse, len(providers))
	errors := make(chan error, len(providers))

	uploadCount := 0
	for _, providerName := range providers {
		if uploadCount >= redundancy {
			break
		}

		provider, err := o.GetProvider(providerName)
		if err != nil {
			continue
		}

		uploadCount++

		go func(p Provider) {
			// Create new reader for each upload
			uploadReq := &UploadRequest{
				Key:         req.Key,
				Data:        bytes.NewReader(data),
				Size:        req.Size,
				ContentType: req.ContentType,
				Metadata:    req.Metadata,
				Encryption:  req.Encryption,
				Public:      req.Public,
			}

			startTime := time.Now()
			resp, err := p.Upload(ctx, uploadReq)
			duration := time.Since(startTime)

			if err != nil {
				errors <- fmt.Errorf("%s: %w", p.Name(), err)
				o.updateStats(p.Name(), false, duration)
				return
			}

			results <- resp
			o.updateStats(p.Name(), true, duration)
		}(provider)
	}

	// Collect results
	responses := []*UploadResponse{}
	var lastErr error

	for i := 0; i < uploadCount; i++ {
		select {
		case resp := <-results:
			responses = append(responses, resp)
		case err := <-errors:
			lastErr = err
		case <-ctx.Done():
			return responses, ctx.Err()
		}
	}

	if len(responses) == 0 {
		return nil, fmt.Errorf("failed to upload to any provider: %w", lastErr)
	}

	return responses, nil
}

// Download downloads data from the first available provider
func (o *Orchestrator) Download(ctx context.Context, req *DownloadRequest, providers []string) (*DownloadResponse, error) {
	if len(providers) == 0 {
		providers = o.getHealthyProviders(ctx)
	}

	var lastErr error
	for _, providerName := range providers {
		provider, err := o.GetProvider(providerName)
		if err != nil {
			lastErr = err
			continue
		}

		startTime := time.Now()
		resp, err := provider.Download(ctx, req)
		duration := time.Since(startTime)

		if err != nil {
			lastErr = err
			o.updateStats(providerName, false, duration)
			continue
		}

		o.updateStats(providerName, true, duration)
		return resp, nil
	}

	return nil, fmt.Errorf("failed to download from any provider: %w", lastErr)
}

// Sync synchronizes a chunk across providers
func (o *Orchestrator) Sync(ctx context.Context, req *SyncRequest) (*SyncResponse, error) {
	// TODO: Implement sync logic
	return &SyncResponse{
		ChunkID:  req.ChunkID,
		SyncedTo: []string{},
		Failed:   []string{},
	}, nil
}

// VerifyIntegrity verifies the integrity of stored data
func (o *Orchestrator) VerifyIntegrity(ctx context.Context, chunkID string, expectedHash string) (*IntegrityReport, error) {
	// TODO: Implement integrity verification
	return &IntegrityReport{
		ChunkID:      chunkID,
		ExpectedHash: expectedHash,
		AllValid:     true,
		VerifiedAt:   time.Now(),
	}, nil
}

// GetStats returns statistics for all providers
func (o *Orchestrator) GetStats() map[string]*ProviderStats {
	o.mu.RLock()
	defer o.mu.RUnlock()

	// Create a copy
	stats := make(map[string]*ProviderStats)
	for name, stat := range o.stats {
		statCopy := *stat
		stats[name] = &statCopy
	}

	return stats
}

// HealthCheck performs health check on all providers
func (o *Orchestrator) HealthCheck(ctx context.Context) map[string]bool {
	o.mu.RLock()
	providers := make([]Provider, 0, len(o.providers))
	for _, p := range o.providers {
		providers = append(providers, p)
	}
	o.mu.RUnlock()

	results := make(map[string]bool)
	var mu sync.Mutex

	var wg sync.WaitGroup
	for _, provider := range providers {
		wg.Add(1)
		go func(p Provider) {
			defer wg.Done()

			healthy := p.IsHealthy(ctx)

			mu.Lock()
			results[p.Name()] = healthy
			o.mu.Lock()
			if stat, exists := o.stats[p.Name()]; exists {
				stat.Healthy = healthy
			}
			o.mu.Unlock()
			mu.Unlock()
		}(provider)
	}

	wg.Wait()

	return results
}

// getHealthyProviders returns list of healthy provider names
func (o *Orchestrator) getHealthyProviders(ctx context.Context) []string {
	o.mu.RLock()
	defer o.mu.RUnlock()

	healthy := []string{}
	for name, stat := range o.stats {
		if stat.Healthy {
			healthy = append(healthy, name)
		}
	}

	return healthy
}

// updateStats updates provider statistics
func (o *Orchestrator) updateStats(providerName string, success bool, duration time.Duration) {
	o.mu.Lock()
	defer o.mu.Unlock()

	stat, exists := o.stats[providerName]
	if !exists {
		return
	}

	if success {
		stat.UploadCount++
		stat.LastUpload = time.Now()
	} else {
		stat.ErrorCount++
	}

	// Update average latency
	if stat.AverageLatency == 0 {
		stat.AverageLatency = duration.Milliseconds()
	} else {
		stat.AverageLatency = (stat.AverageLatency + duration.Milliseconds()) / 2
	}
}
