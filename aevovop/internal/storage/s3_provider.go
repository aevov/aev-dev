package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// S3Provider implements the Provider interface for S3-compatible storage
type S3Provider struct {
	name      string
	bucket    string
	region    string
	endpoint  string
	client    *s3.S3
	publicURL string
}

// NewS3Provider creates a new S3-compatible provider
func NewS3Provider(config *ProviderConfig) (*S3Provider, error) {
	// Extract credentials
	accessKey := config.Credentials["access_key"]
	secretKey := config.Credentials["secret_key"]
	bucket := config.Credentials["bucket"]
	region := config.Credentials["region"]
	endpoint := config.Credentials["endpoint"]

	if accessKey == "" || secretKey == "" || bucket == "" {
		return nil, fmt.Errorf("missing required S3 credentials")
	}

	// Default region
	if region == "" {
		region = "us-east-1"
	}

	// Create AWS session
	awsConfig := &aws.Config{
		Region:      aws.String(region),
		Credentials: credentials.NewStaticCredentials(accessKey, secretKey, ""),
	}

	// Set custom endpoint if provided (for S3-compatible services)
	if endpoint != "" {
		awsConfig.Endpoint = aws.String(endpoint)
		awsConfig.S3ForcePathStyle = aws.Bool(true)
	}

	sess, err := session.NewSession(awsConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %w", err)
	}

	// Get public URL from options
	publicURL := ""
	if url, ok := config.Options["public_url"].(string); ok {
		publicURL = url
	}

	return &S3Provider{
		name:      config.Name,
		bucket:    bucket,
		region:    region,
		endpoint:  endpoint,
		client:    s3.New(sess),
		publicURL: publicURL,
	}, nil
}

// Name returns the provider name
func (p *S3Provider) Name() string {
	return p.name
}

// Type returns the provider type
func (p *S3Provider) Type() ProviderType {
	return ProviderTypeCentralized
}

// Upload uploads data to S3
func (p *S3Provider) Upload(ctx context.Context, req *UploadRequest) (*UploadResponse, error) {
	// Read data into buffer to calculate hash
	data, err := io.ReadAll(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	// Calculate SHA256 hash
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])

	// Prepare metadata
	metadata := make(map[string]*string)
	for k, v := range req.Metadata {
		metadata[k] = aws.String(v)
	}
	metadata["content-hash"] = aws.String(hashStr)

	// Upload to S3
	input := &s3.PutObjectInput{
		Bucket:      aws.String(p.bucket),
		Key:         aws.String(req.Key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(req.ContentType),
		Metadata:    metadata,
	}

	// Set ACL if public
	if req.Public {
		input.ACL = aws.String("public-read")
	}

	_, err = p.client.PutObjectWithContext(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to S3: %w", err)
	}

	// Generate URL
	url := ""
	if req.Public && p.publicURL != "" {
		url = fmt.Sprintf("%s/%s", p.publicURL, req.Key)
	}

	return &UploadResponse{
		Key:        req.Key,
		Provider:   p.name,
		URL:        url,
		Size:       int64(len(data)),
		Hash:       hashStr,
		UploadedAt: time.Now(),
	}, nil
}

// Download downloads data from S3
func (p *S3Provider) Download(ctx context.Context, req *DownloadRequest) (*DownloadResponse, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(req.Key),
	}

	result, err := p.client.GetObjectWithContext(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to download from S3: %w", err)
	}

	// Extract metadata
	metadata := make(map[string]string)
	for k, v := range result.Metadata {
		if v != nil {
			metadata[k] = *v
		}
	}

	contentType := ""
	if result.ContentType != nil {
		contentType = *result.ContentType
	}

	size := int64(0)
	if result.ContentLength != nil {
		size = *result.ContentLength
	}

	hash := metadata["content-hash"]

	return &DownloadResponse{
		Data:        result.Body,
		Size:        size,
		ContentType: contentType,
		Metadata:    metadata,
		Hash:        hash,
	}, nil
}

// Delete deletes an object from S3
func (p *S3Provider) Delete(ctx context.Context, key string) error {
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	}

	_, err := p.client.DeleteObjectWithContext(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to delete from S3: %w", err)
	}

	return nil
}

// List lists objects in S3
func (p *S3Provider) List(ctx context.Context, prefix string) ([]*ObjectInfo, error) {
	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(p.bucket),
	}

	if prefix != "" {
		input.Prefix = aws.String(prefix)
	}

	result, err := p.client.ListObjectsV2WithContext(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to list S3 objects: %w", err)
	}

	objects := make([]*ObjectInfo, 0, len(result.Contents))
	for _, obj := range result.Contents {
		info := &ObjectInfo{
			Key:  *obj.Key,
			Size: *obj.Size,
		}

		if obj.LastModified != nil {
			info.LastModified = *obj.LastModified
		}

		objects = append(objects, info)
	}

	return objects, nil
}

// GetMetadata retrieves object metadata from S3
func (p *S3Provider) GetMetadata(ctx context.Context, key string) (*ObjectMetadata, error) {
	input := &s3.HeadObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	}

	result, err := p.client.HeadObjectWithContext(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to get S3 metadata: %w", err)
	}

	// Extract metadata
	metadata := make(map[string]string)
	for k, v := range result.Metadata {
		if v != nil {
			metadata[k] = *v
		}
	}

	contentType := ""
	if result.ContentType != nil {
		contentType = *result.ContentType
	}

	size := int64(0)
	if result.ContentLength != nil {
		size = *result.ContentLength
	}

	modified := time.Now()
	if result.LastModified != nil {
		modified = *result.LastModified
	}

	hash := metadata["content-hash"]

	return &ObjectMetadata{
		Key:         key,
		Size:        size,
		ContentType: contentType,
		Hash:        hash,
		Modified:    modified,
		Metadata:    metadata,
		Providers:   []string{p.name},
	}, nil
}

// IsHealthy checks if S3 is accessible
func (p *S3Provider) IsHealthy(ctx context.Context) bool {
	// Try to list objects with limit 1
	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(p.bucket),
		MaxKeys: aws.Int64(1),
	}

	_, err := p.client.ListObjectsV2WithContext(ctx, input)
	return err == nil
}
