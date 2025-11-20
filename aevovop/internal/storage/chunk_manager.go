package storage

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// ChunkManager handles chunk operations
type ChunkManager struct {
	app            *pocketbase.PocketBase
	encryptionKey  []byte
	orchestrator   *Orchestrator
}

// NewChunkManager creates a new chunk manager
func NewChunkManager(app *pocketbase.PocketBase, orchestrator *Orchestrator) *ChunkManager {
	// Generate or load encryption key (in production, load from secure storage)
	key := make([]byte, 32) // AES-256
	rand.Read(key)

	return &ChunkManager{
		app:           app,
		encryptionKey: key,
		orchestrator:  orchestrator,
	}
}

// CreateChunk creates a new chunk and stores it
func (cm *ChunkManager) CreateChunk(ctx context.Context, data io.Reader, chunkType string, config *StorageConfig) (*ChunkInfo, error) {
	// Read data
	rawData, err := io.ReadAll(data)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	// Calculate hash
	hash := sha256.Sum256(rawData)
	hashStr := hex.EncodeToString(hash[:])

	// Generate chunk ID
	chunkID := cm.generateChunkID(chunkType, hashStr)

	// Compress if requested
	processedData := rawData
	compression := "none"
	if config.Compression != "" && config.Compression != "none" {
		compressed, err := cm.compressData(rawData, config.Compression)
		if err == nil {
			processedData = compressed
			compression = config.Compression
		}
	}

	// Encrypt if requested
	encrypted := false
	if config.Encryption {
		encryptedData, err := cm.encryptData(processedData)
		if err == nil {
			processedData = encryptedData
			encrypted = true
		}
	}

	// Upload to providers
	locations := []ChunkLocation{}
	providers := config.Providers
	if len(providers) == 0 {
		// Use all available providers
		providers = cm.orchestrator.ListProviders()
	}

	// Limit to redundancy count
	redundancyCount := config.MinRedundancy
	if redundancyCount == 0 {
		redundancyCount = 3 // Default
	}

	uploadCount := 0
	for _, providerName := range providers {
		if uploadCount >= redundancyCount {
			break
		}

		provider, err := cm.orchestrator.GetProvider(providerName)
		if err != nil {
			continue
		}

		// Upload to provider
		uploadReq := &UploadRequest{
			Key:         chunkID,
			Data:        bytesReader(processedData),
			Size:        int64(len(processedData)),
			ContentType: "application/octet-stream",
			Metadata:    config.Metadata,
			Encryption:  encrypted,
			Public:      config.Public,
		}

		uploadResp, err := provider.Upload(ctx, uploadReq)
		if err != nil {
			continue
		}

		locations = append(locations, ChunkLocation{
			Provider:   providerName,
			Key:        uploadResp.Key,
			URL:        uploadResp.URL,
			Verified:   true,
			VerifiedAt: time.Now(),
		})

		uploadCount++
	}

	if len(locations) == 0 {
		return nil, fmt.Errorf("failed to upload to any provider")
	}

	// Store chunk info in database
	chunkInfo := &ChunkInfo{
		ID:              chunkID,
		Type:            chunkType,
		Size:            int64(len(rawData)),
		Hash:            hashStr,
		Compression:     compression,
		Encryption:      encrypted,
		Locations:       locations,
		RedundancyCount: len(locations),
		Metadata:        make(map[string]interface{}),
		CreatedAt:       time.Now(),
		AccessCount:     0,
		LastAccessed:    time.Now(),
		Status:          "active",
	}

	// Add metadata
	for k, v := range config.Metadata {
		chunkInfo.Metadata[k] = v
	}

	if err := cm.storeChunkInfo(ctx, chunkInfo); err != nil {
		return nil, fmt.Errorf("failed to store chunk info: %w", err)
	}

	return chunkInfo, nil
}

// GetChunk retrieves a chunk
func (cm *ChunkManager) GetChunk(ctx context.Context, chunkID string) (io.ReadCloser, error) {
	// Get chunk info
	chunkInfo, err := cm.getChunkInfo(ctx, chunkID)
	if err != nil {
		return nil, fmt.Errorf("chunk not found: %w", err)
	}

	// Try to download from locations
	var lastErr error
	for _, location := range chunkInfo.Locations {
		provider, err := cm.orchestrator.GetProvider(location.Provider)
		if err != nil {
			lastErr = err
			continue
		}

		downloadReq := &DownloadRequest{
			Key:      location.Key,
			Provider: location.Provider,
		}

		downloadResp, err := provider.Download(ctx, downloadReq)
		if err != nil {
			lastErr = err
			continue
		}

		// Read data
		data, err := io.ReadAll(downloadResp.Data)
		downloadResp.Data.Close()
		if err != nil {
			lastErr = err
			continue
		}

		// Decrypt if needed
		if chunkInfo.Encryption {
			decrypted, err := cm.decryptData(data)
			if err != nil {
				lastErr = err
				continue
			}
			data = decrypted
		}

		// Decompress if needed
		if chunkInfo.Compression != "none" {
			decompressed, err := cm.decompressData(data, chunkInfo.Compression)
			if err != nil {
				lastErr = err
				continue
			}
			data = decompressed
		}

		// Update access count
		cm.updateAccessCount(ctx, chunkID)

		return io.NopCloser(bytesReader(data)), nil
	}

	return nil, fmt.Errorf("failed to download chunk: %w", lastErr)
}

// DeleteChunk deletes a chunk
func (cm *ChunkManager) DeleteChunk(ctx context.Context, chunkID string) error {
	// Get chunk info
	chunkInfo, err := cm.getChunkInfo(ctx, chunkID)
	if err != nil {
		return fmt.Errorf("chunk not found: %w", err)
	}

	// Delete from all locations
	for _, location := range chunkInfo.Locations {
		provider, err := cm.orchestrator.GetProvider(location.Provider)
		if err != nil {
			continue
		}

		provider.Delete(ctx, location.Key)
	}

	// Delete from database
	return cm.deleteChunkInfo(ctx, chunkID)
}

// compressData compresses data using the specified algorithm
func (cm *ChunkManager) compressData(data []byte, algorithm string) ([]byte, error) {
	switch algorithm {
	case "gzip":
		return compressGzip(data)
	default:
		return data, nil
	}
}

// decompressData decompresses data using the specified algorithm
func (cm *ChunkManager) decompressData(data []byte, algorithm string) ([]byte, error) {
	switch algorithm {
	case "gzip":
		return decompressGzip(data)
	default:
		return data, nil
	}
}

// encryptData encrypts data using AES-256
func (cm *ChunkManager) encryptData(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(cm.encryptionKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// decryptData decrypts data using AES-256
func (cm *ChunkManager) decryptData(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(cm.encryptionKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// generateChunkID generates a unique chunk ID
func (cm *ChunkManager) generateChunkID(chunkType, hash string) string {
	return fmt.Sprintf("%s_%s_%d", chunkType, hash[:16], time.Now().Unix())
}

// storeChunkInfo stores chunk info in database
func (cm *ChunkManager) storeChunkInfo(ctx context.Context, info *ChunkInfo) error {
	collection, err := cm.app.Dao().FindCollectionByNameOrId("storage_chunks")
	if err != nil {
		return err
	}

	record := models.NewRecord(collection)

	// Marshal locations
	locationsJSON, _ := json.Marshal(info.Locations)
	metadataJSON, _ := json.Marshal(info.Metadata)

	record.Set("chunk_id", info.ID)
	record.Set("chunk_type", info.Type)
	record.Set("size_bytes", info.Size)
	record.Set("content_hash", info.Hash)
	record.Set("compression", info.Compression)
	record.Set("encryption", info.Encryption)
	record.Set("storage_locations", string(locationsJSON))
	record.Set("redundancy_factor", info.RedundancyCount)
	record.Set("access_count", info.AccessCount)
	record.Set("last_accessed", info.LastAccessed)
	record.Set("status", info.Status)

	return cm.app.Dao().SaveRecord(record)
}

// getChunkInfo retrieves chunk info from database
func (cm *ChunkManager) getChunkInfo(ctx context.Context, chunkID string) (*ChunkInfo, error) {
	record, err := cm.app.Dao().FindFirstRecordByFilter(
		"storage_chunks",
		"chunk_id = {:chunkID}",
		map[string]interface{}{"chunkID": chunkID},
	)

	if err != nil {
		return nil, err
	}

	// Parse locations
	var locations []ChunkLocation
	locationsStr := record.GetString("storage_locations")
	json.Unmarshal([]byte(locationsStr), &locations)

	info := &ChunkInfo{
		ID:              record.GetString("chunk_id"),
		Type:            record.GetString("chunk_type"),
		Size:            record.GetInt("size_bytes"),
		Hash:            record.GetString("content_hash"),
		Compression:     record.GetString("compression"),
		Encryption:      record.GetBool("encryption"),
		Locations:       locations,
		RedundancyCount: int(record.GetInt("redundancy_factor")),
		AccessCount:     record.GetInt("access_count"),
		LastAccessed:    record.GetDateTime("last_accessed").Time(),
		Status:          record.GetString("status"),
		CreatedAt:       record.Created.Time(),
	}

	return info, nil
}

// updateAccessCount updates the access count for a chunk
func (cm *ChunkManager) updateAccessCount(ctx context.Context, chunkID string) error {
	record, err := cm.app.Dao().FindFirstRecordByFilter(
		"storage_chunks",
		"chunk_id = {:chunkID}",
		map[string]interface{}{"chunkID": chunkID},
	)

	if err != nil {
		return err
	}

	accessCount := record.GetInt("access_count")
	record.Set("access_count", accessCount+1)
	record.Set("last_accessed", time.Now())

	return cm.app.Dao().SaveRecord(record)
}

// deleteChunkInfo deletes chunk info from database
func (cm *ChunkManager) deleteChunkInfo(ctx context.Context, chunkID string) error {
	record, err := cm.app.Dao().FindFirstRecordByFilter(
		"storage_chunks",
		"chunk_id = {:chunkID}",
		map[string]interface{}{"chunkID": chunkID},
	)

	if err != nil {
		return err
	}

	return cm.app.Dao().DeleteRecord(record)
}

// Helper functions

func bytesReader(data []byte) io.Reader {
	return io.NopCloser(io.Reader(io.LimitReader(io.MultiReader(), 0)))
}

func compressGzip(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	_, err := writer.Write(data)
	if err != nil {
		writer.Close()
		return nil, err
	}
	writer.Close()
	return buf.Bytes(), nil
}

func decompressGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}
