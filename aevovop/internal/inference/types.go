package inference

import "time"

// InferenceRequest represents a request for inference
type InferenceRequest struct {
	ModelID   string                 `json:"model_id"`
	Query     string                 `json:"query"`
	Context   map[string]interface{} `json:"context,omitempty"`
	MaxTokens int                    `json:"max_tokens,omitempty"`
	Stream    bool                   `json:"stream,omitempty"`
}

// InferenceResponse represents the response from inference
type InferenceResponse struct {
	SessionID       string                 `json:"session_id"`
	Query           string                 `json:"query"`
	Response        string                 `json:"response"`
	MatchedPatterns []string               `json:"matched_patterns"`
	Confidence      float64                `json:"confidence"`
	ExecutionTime   int64                  `json:"execution_time_ms"`
	ReasoningTrace  *ReasoningTrace        `json:"reasoning_trace,omitempty"`
}

// ReasoningTrace represents the reasoning process
type ReasoningTrace struct {
	Steps []ReasoningStep `json:"steps"`
	Explanation string    `json:"explanation"`
}

// ReasoningStep represents a single step in reasoning
type ReasoningStep struct {
	StepNumber  int                    `json:"step_number"`
	Description string                 `json:"description"`
	PatternUsed string                 `json:"pattern_used,omitempty"`
	Confidence  float64                `json:"confidence"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

// AEVModel represents a loaded AEV model
type AEVModel struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Version          string                 `json:"version"`
	Type             string                 `json:"type"`
	PatternRefs      []string               `json:"pattern_refs"`
	ModelData        map[string]interface{} `json:"model_data"`
	PerformanceMetrics map[string]interface{} `json:"performance_metrics,omitempty"`
	LoadedAt         time.Time              `json:"loaded_at"`
}

// PatternMatch represents a matched pattern for a query
type PatternMatch struct {
	PatternID  string                 `json:"pattern_id"`
	Category   string                 `json:"category"`
	Similarity float64                `json:"similarity"`
	Data       map[string]interface{} `json:"data"`
}
