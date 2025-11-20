package pattern

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/pocketbase/pocketbase"
)

// Compressor handles pattern data compression
type Compressor struct {
	app *pocketbase.PocketBase
}

// NewCompressor creates a new pattern compressor
func NewCompressor(app *pocketbase.PocketBase) *Compressor {
	return &Compressor{app: app}
}

// Compress compresses pattern data using the specified algorithm
func (c *Compressor) Compress(ctx context.Context, req *CompressionRequest) (*CompressionResult, error) {
	// Get pattern from database
	record, err := c.app.Dao().FindFirstRecordByFilter(
		"patterns",
		"pattern_id = {:patternID}",
		map[string]interface{}{"patternID": req.PatternID},
	)

	if err != nil {
		return nil, fmt.Errorf("pattern not found: %w", err)
	}

	// Get pattern data
	patternDataStr := record.GetString("pattern_data")
	originalSize := int64(len(patternDataStr))

	var compressedData []byte
	var algorithm string

	switch req.Algorithm {
	case "gzip":
		compressedData, err = c.compressGzip([]byte(patternDataStr), req.Level)
		algorithm = "gzip"
	case "brotli":
		// For now, fallback to gzip (brotli would require additional library)
		compressedData, err = c.compressGzip([]byte(patternDataStr), req.Level)
		algorithm = "gzip"
	case "zstd":
		// For now, fallback to gzip (zstd would require additional library)
		compressedData, err = c.compressGzip([]byte(patternDataStr), req.Level)
		algorithm = "gzip"
	default:
		compressedData, err = c.compressGzip([]byte(patternDataStr), gzip.DefaultCompression)
		algorithm = "gzip"
	}

	if err != nil {
		return nil, fmt.Errorf("compression failed: %w", err)
	}

	compressedSize := int64(len(compressedData))
	compressionRatio := float64(compressedSize) / float64(originalSize)

	result := &CompressionResult{
		PatternID:        req.PatternID,
		OriginalSize:     originalSize,
		CompressedSize:   compressedSize,
		CompressionRatio: compressionRatio,
		Algorithm:        algorithm,
		CompressedData:   compressedData,
	}

	return result, nil
}

// compressGzip compresses data using gzip
func (c *Compressor) compressGzip(data []byte, level int) ([]byte, error) {
	if level == 0 {
		level = gzip.DefaultCompression
	}

	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, level)
	if err != nil {
		return nil, err
	}

	_, err = writer.Write(data)
	if err != nil {
		writer.Close()
		return nil, err
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Decompress decompresses pattern data
func (c *Compressor) Decompress(compressedData []byte, algorithm string) ([]byte, error) {
	switch algorithm {
	case "gzip":
		return c.decompressGzip(compressedData)
	default:
		return c.decompressGzip(compressedData)
	}
}

// decompressGzip decompresses gzip data
func (c *Compressor) decompressGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}
