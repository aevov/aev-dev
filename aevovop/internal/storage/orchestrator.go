package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	startTime := time.Now()

	// Get chunk information from database
	chunkRecord, err := o.app.Dao().FindFirstRecordByFilter(
		"storage_chunks",
		"chunk_id = {:chunkID}",
		map[string]interface{}{"chunkID": req.ChunkID},
	)
	if err != nil {
		return nil, fmt.Errorf("chunk not found: %w", err)
	}

	// Parse locations
	var locations []ChunkLocation
	locationsData := chunkRecord.Get("locations")
	if locationsData != nil {
		locationsBytes, _ := locationsData.([]byte)
		json.Unmarshal(locationsBytes, &locations)
	}

	if len(locations) == 0 {
		return nil, fmt.Errorf("no existing locations for chunk %s", req.ChunkID)
	}

	// Download from first available location
	var sourceData []byte
	var sourceProvider Provider
	for _, loc := range locations {
		provider, err := o.GetProvider(loc.Provider)
		if err != nil {
			continue
		}

		downloadReq := &DownloadRequest{
			Key: loc.Key,
		}

		resp, err := provider.Download(ctx, downloadReq)
		if err != nil {
			continue
		}

		// Read all data
		data, err := io.ReadAll(resp.Data)
		resp.Data.Close()
		if err != nil {
			continue
		}

		sourceData = data
		sourceProvider = provider
		break
	}

	if sourceData == nil {
		return nil, fmt.Errorf("failed to download chunk from any location")
	}

	// Determine target providers
	targetProviders := req.Providers
	if len(targetProviders) == 0 {
		targetProviders = o.getHealthyProviders(ctx)
	}

	// Track results
	syncedTo := []string{}
	failed := []string{}
	totalSize := int64(len(sourceData))

	// Upload to each target provider
	for _, providerName := range targetProviders {
		// Skip if already exists at this provider and not forcing
		if !req.Force {
			alreadyExists := false
			for _, loc := range locations {
				if loc.Provider == providerName {
					alreadyExists = true
					break
				}
			}
			if alreadyExists {
				syncedTo = append(syncedTo, providerName)
				continue
			}
		}

		provider, err := o.GetProvider(providerName)
		if err != nil {
			failed = append(failed, providerName)
			continue
		}

		// Upload to provider
		uploadReq := &UploadRequest{
			Key:         fmt.Sprintf("chunks/%s", req.ChunkID),
			Data:        bytes.NewReader(sourceData),
			Size:        int64(len(sourceData)),
			ContentType: "application/octet-stream",
		}

		_, err = provider.Upload(ctx, uploadReq)
		if err != nil {
			failed = append(failed, providerName)
			continue
		}

		syncedTo = append(syncedTo, providerName)

		// Add location to chunk record
		newLocation := ChunkLocation{
			Provider:   providerName,
			Key:        uploadReq.Key,
			Verified:   false,
			VerifiedAt: time.Time{},
		}
		locations = append(locations, newLocation)
	}

	// Update chunk record with new locations
	locationsJSON, _ := json.Marshal(locations)
	chunkRecord.Set("locations", locationsJSON)
	chunkRecord.Set("redundancy_count", len(locations))
	o.app.Dao().SaveRecord(chunkRecord)

	// Verify integrity if requested
	integrityOK := true
	if req.VerifyIntegrity {
		expectedHash := chunkRecord.GetString("hash")
		report, err := o.VerifyIntegrity(ctx, req.ChunkID, expectedHash)
		if err != nil || !report.AllValid {
			integrityOK = false
		}
	}

	return &SyncResponse{
		ChunkID:     req.ChunkID,
		SyncedTo:    syncedTo,
		Failed:      failed,
		TotalSize:   totalSize,
		Duration:    time.Since(startTime),
		IntegrityOK: integrityOK,
	}, nil
}

// VerifyIntegrity verifies the integrity of stored data
func (o *Orchestrator) VerifyIntegrity(ctx context.Context, chunkID string, expectedHash string) (*IntegrityReport, error) {
	// Get chunk information from database
	chunkRecord, err := o.app.Dao().FindFirstRecordByFilter(
		"storage_chunks",
		"chunk_id = {:chunkID}",
		map[string]interface{}{"chunkID": chunkID},
	)
	if err != nil {
		return nil, fmt.Errorf("chunk not found: %w", err)
	}

	// Parse locations
	var locations []ChunkLocation
	locationsData := chunkRecord.Get("locations")
	if locationsData != nil {
		locationsBytes, _ := locationsData.([]byte)
		json.Unmarshal(locationsBytes, &locations)
	}

	if len(locations) == 0 {
		return &IntegrityReport{
			ChunkID:        chunkID,
			ExpectedHash:   expectedHash,
			Locations:      []IntegrityLocation{},
			AllValid:       false,
			CorruptedCount: 0,
			MissingCount:   0,
			VerifiedAt:     time.Now(),
		}, fmt.Errorf("no locations found for chunk")
	}

	// Verify each location
	integrityLocations := []IntegrityLocation{}
	validCount := 0
	corruptedCount := 0
	missingCount := 0

	for _, loc := range locations {
		provider, err := o.GetProvider(loc.Provider)
		if err != nil {
			missingCount++
			integrityLocations = append(integrityLocations, IntegrityLocation{
				Provider:   loc.Provider,
				Key:        loc.Key,
				ActualHash: "",
				Valid:      false,
				Error:      "provider not available: " + err.Error(),
			})
			continue
		}

		// Download and verify hash
		downloadReq := &DownloadRequest{
			Key: loc.Key,
		}

		resp, err := provider.Download(ctx, downloadReq)
		if err != nil {
			missingCount++
			integrityLocations = append(integrityLocations, IntegrityLocation{
				Provider:   loc.Provider,
				Key:        loc.Key,
				ActualHash: "",
				Valid:      false,
				Error:      "download failed: " + err.Error(),
			})
			continue
		}

		// Calculate hash
		hasher := sha256.New()
		_, err = io.Copy(hasher, resp.Data)
		resp.Data.Close()
		if err != nil {
			missingCount++
			integrityLocations = append(integrityLocations, IntegrityLocation{
				Provider:   loc.Provider,
				Key:        loc.Key,
				ActualHash: "",
				Valid:      false,
				Error:      "hash calculation failed: " + err.Error(),
			})
			continue
		}

		actualHash := hex.EncodeToString(hasher.Sum(nil))
		valid := actualHash == expectedHash

		if valid {
			validCount++
		} else {
			corruptedCount++
		}

		integrityLocations = append(integrityLocations, IntegrityLocation{
			Provider:   loc.Provider,
			Key:        loc.Key,
			ActualHash: actualHash,
			Valid:      valid,
			Error:      "",
		})

		// Update location verification status
		loc.Verified = valid
		loc.VerifiedAt = time.Now()
	}

	// Update chunk record with verification status
	locationsJSON, _ := json.Marshal(locations)
	chunkRecord.Set("locations", locationsJSON)

	// Update chunk status
	if corruptedCount > 0 || missingCount == len(locations) {
		chunkRecord.Set("status", "corrupted")
	} else {
		chunkRecord.Set("status", "verified")
	}

	o.app.Dao().SaveRecord(chunkRecord)

	allValid := (validCount == len(locations))

	return &IntegrityReport{
		ChunkID:        chunkID,
		ExpectedHash:   expectedHash,
		Locations:      integrityLocations,
		AllValid:       allValid,
		CorruptedCount: corruptedCount,
		MissingCount:   missingCount,
		VerifiedAt:     time.Now(),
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
