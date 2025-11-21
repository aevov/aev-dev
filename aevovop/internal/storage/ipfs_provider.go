package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// IPFSProvider implements the Provider interface for IPFS
type IPFSProvider struct {
	name       string
	apiURL     string
	gatewayURL string
	client     *http.Client
}

// NewIPFSProvider creates a new IPFS provider
func NewIPFSProvider(config *ProviderConfig) (*IPFSProvider, error) {
	apiURL := config.Credentials["api_url"]
	gatewayURL := config.Credentials["gateway_url"]

	if apiURL == "" {
		apiURL = "http://localhost:5001" // Default IPFS API
	}

	if gatewayURL == "" {
		gatewayURL = "https://ipfs.io" // Default public gateway
	}

	return &IPFSProvider{
		name:       config.Name,
		apiURL:     apiURL,
		gatewayURL: gatewayURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Name returns the provider name
func (p *IPFSProvider) Name() string {
	return p.name
}

// Type returns the provider type
func (p *IPFSProvider) Type() ProviderType {
	return ProviderTypeDecentralized
}

// Upload uploads data to IPFS
func (p *IPFSProvider) Upload(ctx context.Context, req *UploadRequest) (*UploadResponse, error) {
	// Read data
	data, err := io.ReadAll(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	// Calculate hash
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])

	// Upload to IPFS
	url := fmt.Sprintf("%s/api/v0/add", p.apiURL)

	// Create multipart request
	body := &bytes.Buffer{}
	body.Write(data)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/octet-stream")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to IPFS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IPFS upload failed with status: %d", resp.StatusCode)
	}

	// Parse response
	var result struct {
		Hash string `json:"Hash"`
		Size string `json:"Size"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse IPFS response: %w", err)
	}

	// Generate gateway URL
	gatewayURL := fmt.Sprintf("%s/ipfs/%s", p.gatewayURL, result.Hash)

	return &UploadResponse{
		Key:        result.Hash, // IPFS CID as key
		Provider:   p.name,
		URL:        gatewayURL,
		Size:       int64(len(data)),
		Hash:       hashStr,
		UploadedAt: time.Now(),
	}, nil
}

// Download downloads data from IPFS
func (p *IPFSProvider) Download(ctx context.Context, req *DownloadRequest) (*DownloadResponse, error) {
	// Download from IPFS gateway
	url := fmt.Sprintf("%s/ipfs/%s", p.gatewayURL, req.Key)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to download from IPFS: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("IPFS download failed with status: %d", resp.StatusCode)
	}

	return &DownloadResponse{
		Data:        resp.Body,
		Size:        resp.ContentLength,
		ContentType: resp.Header.Get("Content-Type"),
		Metadata:    make(map[string]string),
		Hash:        "", // Calculate if needed
	}, nil
}

// Delete deletes data from IPFS (pin removal)
func (p *IPFSProvider) Delete(ctx context.Context, key string) error {
	// Unpin from IPFS
	url := fmt.Sprintf("%s/api/v0/pin/rm?arg=%s", p.apiURL, key)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to unpin from IPFS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("IPFS unpin failed with status: %d", resp.StatusCode)
	}

	return nil
}

// List lists pinned objects in IPFS
func (p *IPFSProvider) List(ctx context.Context, prefix string) ([]*ObjectInfo, error) {
	url := fmt.Sprintf("%s/api/v0/pin/ls?type=recursive", p.apiURL)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to list IPFS pins: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IPFS list failed with status: %d", resp.StatusCode)
	}

	// Parse response
	var result struct {
		Keys map[string]struct {
			Type string `json:"Type"`
		} `json:"Keys"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse IPFS response: %w", err)
	}

	objects := make([]*ObjectInfo, 0, len(result.Keys))
	for cid := range result.Keys {
		// Filter by prefix if provided
		if prefix != "" && !bytes.HasPrefix([]byte(cid), []byte(prefix)) {
			continue
		}

		objects = append(objects, &ObjectInfo{
			Key:          cid,
			Size:         0, // Size not readily available
			LastModified: time.Now(),
		})
	}

	return objects, nil
}

// GetMetadata retrieves object metadata from IPFS
func (p *IPFSProvider) GetMetadata(ctx context.Context, key string) (*ObjectMetadata, error) {
	// Get object stats
	url := fmt.Sprintf("%s/api/v0/object/stat?arg=%s", p.apiURL, key)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to get IPFS stats: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IPFS stat failed with status: %d", resp.StatusCode)
	}

	// Parse response
	var result struct {
		Hash           string `json:"Hash"`
		NumLinks       int    `json:"NumLinks"`
		BlockSize      int64  `json:"BlockSize"`
		LinksSize      int64  `json:"LinksSize"`
		DataSize       int64  `json:"DataSize"`
		CumulativeSize int64  `json:"CumulativeSize"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse IPFS response: %w", err)
	}

	return &ObjectMetadata{
		Key:         key,
		Size:        result.CumulativeSize,
		ContentType: "application/octet-stream",
		Hash:        result.Hash,
		Modified:    time.Now(),
		Metadata:    make(map[string]string),
		Providers:   []string{p.name},
	}, nil
}

// IsHealthy checks if IPFS is accessible
func (p *IPFSProvider) IsHealthy(ctx context.Context) bool {
	url := fmt.Sprintf("%s/api/v0/id", p.apiURL)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return false
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
