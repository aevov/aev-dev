package storage

import (
	"context"
	"io"
	"time"
)

// Provider represents a storage provider interface
type Provider interface {
	// Name returns the provider name
	Name() string

	// Type returns the provider type (centralized, decentralized)
	Type() ProviderType

	// Upload uploads data to the provider
	Upload(ctx context.Context, req *UploadRequest) (*UploadResponse, error)

	// Download downloads data from the provider
	Download(ctx context.Context, req *DownloadRequest) (*DownloadResponse, error)

	// Delete deletes data from the provider
	Delete(ctx context.Context, key string) error

	// List lists objects with optional prefix
	List(ctx context.Context, prefix string) ([]*ObjectInfo, error)

	// GetMetadata retrieves object metadata
	GetMetadata(ctx context.Context, key string) (*ObjectMetadata, error)

	// IsHealthy checks if the provider is accessible
	IsHealthy(ctx context.Context) bool
}

// ProviderType represents the type of storage provider
type ProviderType string

const (
	ProviderTypeCentralized   ProviderType = "centralized"
	ProviderTypeDecentralized ProviderType = "decentralized"
	ProviderTypeHybrid        ProviderType = "hybrid"
)

// UploadRequest represents a request to upload data
type UploadRequest struct {
	Key         string            // Object key/path
	Data        io.Reader         // Data to upload
	Size        int64             // Size in bytes
	ContentType string            // MIME type
	Metadata    map[string]string // Custom metadata
	Encryption  bool              // Whether to encrypt
	Public      bool              // Whether object is public
}

// UploadResponse represents the result of an upload
type UploadResponse struct {
	Key      string    // Object key
	Provider string    // Provider name
	URL      string    // Access URL (if public)
	Size     int64     // Uploaded size
	Hash     string    // Content hash
	UploadedAt time.Time // Upload timestamp
}

// DownloadRequest represents a request to download data
type DownloadRequest struct {
	Key        string // Object key
	Provider   string // Specific provider (optional)
	Decryption bool   // Whether to decrypt
}

// DownloadResponse represents downloaded data
type DownloadResponse struct {
	Data        io.ReadCloser     // Data stream
	Size        int64             // Size in bytes
	ContentType string            // MIME type
	Metadata    map[string]string // Custom metadata
	Hash        string            // Content hash
}

// ObjectInfo represents information about a stored object
type ObjectInfo struct {
	Key          string    // Object key
	Size         int64     // Size in bytes
	LastModified time.Time // Last modification time
	ContentType  string    // MIME type
	Hash         string    // Content hash
}

// ObjectMetadata represents detailed object metadata
type ObjectMetadata struct {
	Key         string            // Object key
	Size        int64             // Size in bytes
	ContentType string            // MIME type
	Hash        string            // Content hash
	Created     time.Time         // Creation time
	Modified    time.Time         // Last modification time
	Metadata    map[string]string // Custom metadata
	Encrypted   bool              // Whether encrypted
	Providers   []string          // Providers storing this object
}

// ChunkInfo represents information about a storage chunk
type ChunkInfo struct {
	ID              string                 // Chunk ID
	Type            string                 // Chunk type (pattern, model, etc)
	Size            int64                  // Size in bytes
	Hash            string                 // Content hash
	Compression     string                 // Compression algorithm
	Encryption      bool                   // Whether encrypted
	Locations       []ChunkLocation        // Storage locations
	RedundancyCount int                    // Number of replicas
	Metadata        map[string]interface{} // Additional metadata
	CreatedAt       time.Time              // Creation time
	AccessCount     int64                  // Access counter
	LastAccessed    time.Time              // Last access time
	Status          string                 // active, syncing, archived, corrupted
}

// ChunkLocation represents a location where a chunk is stored
type ChunkLocation struct {
	Provider   string    // Provider name
	Key        string    // Object key at provider
	URL        string    // Access URL
	Verified   bool      // Whether integrity verified
	VerifiedAt time.Time // Last verification time
}

// StorageConfig represents configuration for storage operations
type StorageConfig struct {
	// Providers to use (empty = use all available)
	Providers []string

	// Minimum redundancy (number of copies)
	MinRedundancy int

	// Maximum redundancy
	MaxRedundancy int

	// Encryption enabled
	Encryption bool

	// Compression algorithm (gzip, brotli, zstd, none)
	Compression string

	// Public access
	Public bool

	// Metadata
	Metadata map[string]string
}

// SyncRequest represents a request to sync chunks across providers
type SyncRequest struct {
	ChunkID       string   // Specific chunk ID (optional)
	Providers     []string // Providers to sync to (optional)
	Force         bool     // Force re-sync even if up to date
	VerifyIntegrity bool   // Verify integrity after sync
}

// SyncResponse represents the result of a sync operation
type SyncResponse struct {
	ChunkID       string        // Chunk ID
	SyncedTo      []string      // Providers synced to
	Failed        []string      // Providers that failed
	TotalSize     int64         // Total bytes synced
	Duration      time.Duration // Sync duration
	IntegrityOK   bool          // Integrity check result
}

// IntegrityReport represents the result of integrity verification
type IntegrityReport struct {
	ChunkID       string              // Chunk ID
	ExpectedHash  string              // Expected content hash
	Locations     []IntegrityLocation // Per-location results
	AllValid      bool                // Whether all locations are valid
	CorruptedCount int                // Number of corrupted copies
	MissingCount  int                 // Number of missing copies
	VerifiedAt    time.Time           // Verification timestamp
}

// IntegrityLocation represents integrity status at a location
type IntegrityLocation struct {
	Provider   string // Provider name
	Key        string // Object key
	ActualHash string // Actual content hash
	Valid      bool   // Whether hash matches
	Error      string // Error message if any
}

// ProviderConfig represents configuration for a storage provider
type ProviderConfig struct {
	Name        string            // Provider name
	Type        ProviderType      // Provider type
	Enabled     bool              // Whether enabled
	Credentials map[string]string // Provider-specific credentials
	Options     map[string]interface{} // Provider-specific options
}

// ProviderStats represents statistics for a provider
type ProviderStats struct {
	Provider       string    // Provider name
	TotalObjects   int64     // Total objects stored
	TotalSize      int64     // Total bytes stored
	UploadCount    int64     // Number of uploads
	DownloadCount  int64     // Number of downloads
	ErrorCount     int64     // Number of errors
	LastUpload     time.Time // Last upload time
	LastDownload   time.Time // Last download time
	Healthy        bool      // Current health status
	AverageLatency int64     // Average operation latency (ms)
}
