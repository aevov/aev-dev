package pattern

import "time"

// Pattern represents an extracted AI pattern
type Pattern struct {
	ID            string                 `json:"id"`
	PatternID     string                 `json:"pattern_id"`
	Category      string                 `json:"category"`
	Subcategory   string                 `json:"subcategory,omitempty"`
	PatternData   map[string]interface{} `json:"pattern_data"`
	Keywords      []string               `json:"keywords,omitempty"`
	Embedding     []float64              `json:"embedding,omitempty"`
	Confidence    float64                `json:"confidence"`
	SourceModel   string                 `json:"source_model,omitempty"`
	QualityScore  float64                `json:"quality_score"`
	UsageCount    int                    `json:"usage_count"`
	Synced        bool                   `json:"synced"`
	Status        string                 `json:"status"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// ExtractionRequest represents a request to extract patterns
type ExtractionRequest struct {
	Text     string   `json:"text"`
	Strategy string   `json:"strategy"` // keyword, semantic, structural, hybrid
	Model    string   `json:"model,omitempty"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

// ExtractionResponse represents the result of pattern extraction
type ExtractionResponse struct {
	Patterns      []*Pattern `json:"patterns"`
	TotalPatterns int        `json:"total_patterns"`
	ExtractionTime int64     `json:"extraction_time_ms"`
	Strategy      string     `json:"strategy"`
}

// ValidationRequest represents a request to validate a pattern
type ValidationRequest struct {
	PatternID string                 `json:"pattern_id"`
	Pattern   *Pattern               `json:"pattern,omitempty"`
	Options   map[string]interface{} `json:"options,omitempty"`
}

// ValidationResult represents the result of pattern validation
type ValidationResult struct {
	PatternID  string  `json:"pattern_id"`
	IsValid    bool    `json:"is_valid"`
	Confidence float64 `json:"confidence"`
	Consensus  bool    `json:"consensus"`
	Validators int     `json:"validators"`
	Timestamp  time.Time `json:"timestamp"`
}

// CompressionRequest represents a request to compress pattern data
type CompressionRequest struct {
	PatternID   string `json:"pattern_id"`
	Algorithm   string `json:"algorithm"` // gzip, brotli, zstd, custom
	Level       int    `json:"level,omitempty"`
}

// CompressionResult represents the result of pattern compression
type CompressionResult struct {
	PatternID        string  `json:"pattern_id"`
	OriginalSize     int64   `json:"original_size"`
	CompressedSize   int64   `json:"compressed_size"`
	CompressionRatio float64 `json:"compression_ratio"`
	Algorithm        string  `json:"algorithm"`
	CompressedData   []byte  `json:"compressed_data,omitempty"`
}

// SearchRequest represents a pattern search request
type SearchRequest struct {
	Query      string   `json:"query"`
	Category   string   `json:"category,omitempty"`
	MinConfidence float64 `json:"min_confidence,omitempty"`
	Limit      int      `json:"limit,omitempty"`
	Offset     int      `json:"offset,omitempty"`
}

// SearchResponse represents pattern search results
type SearchResponse struct {
	Patterns []*Pattern `json:"patterns"`
	Total    int        `json:"total"`
	Query    string     `json:"query"`
}
