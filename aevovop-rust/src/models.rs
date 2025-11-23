use serde::{Deserialize, Serialize};
use std::collections::HashMap;

// Pattern Models

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Pattern {
    #[serde(skip_serializing_if = "Option::is_none")]
    pub id: Option<String>,
    pub pattern_id: String,
    pub category: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub subcategory: Option<String>,
    pub pattern_data: HashMap<String, serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub keywords: Option<Vec<String>>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub embedding: Option<Vec<f64>>,
    pub confidence: f64,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub source_model: Option<String>,
    pub quality_score: f64,
    pub usage_count: i32,
    pub synced: bool,
    pub status: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub created: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub updated: Option<String>,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct ExtractionRequest {
    pub text: String,
    #[serde(default = "default_strategy")]
    pub strategy: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub model: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub options: Option<HashMap<String, serde_json::Value>>,
}

fn default_strategy() -> String {
    "hybrid".to_string()
}

#[derive(Debug, Deserialize)]
pub struct ExtractionResponse {
    pub patterns: Vec<Pattern>,
    pub total_patterns: usize,
    pub extraction_time_ms: i64,
    pub strategy: String,
}

#[derive(Debug, Serialize)]
pub struct ValidationRequest {
    pub pattern_id: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub pattern: Option<Pattern>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub options: Option<HashMap<String, serde_json::Value>>,
}

#[derive(Debug, Deserialize)]
pub struct ValidationResult {
    pub pattern_id: String,
    pub is_valid: bool,
    pub confidence: f64,
    pub consensus: bool,
    pub validators: i32,
    pub timestamp: String,
}

#[derive(Debug, Serialize)]
pub struct SearchRequest {
    pub query: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub category: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub min_confidence: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub limit: Option<i32>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub offset: Option<i32>,
}

#[derive(Debug, Deserialize)]
pub struct SearchResponse {
    pub patterns: Vec<Pattern>,
    pub total: usize,
    pub query: String,
}

// Inference Models

#[derive(Debug, Serialize)]
pub struct InferenceRequest {
    pub model_id: String,
    pub query: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub context: Option<HashMap<String, serde_json::Value>>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub max_tokens: Option<i32>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub stream: Option<bool>,
}

#[derive(Debug, Deserialize, Clone)]
pub struct ReasoningStep {
    pub step_number: i32,
    pub description: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub pattern_used: Option<String>,
    pub confidence: f64,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub data: Option<HashMap<String, serde_json::Value>>,
}

#[derive(Debug, Deserialize, Clone)]
pub struct ReasoningTrace {
    pub steps: Vec<ReasoningStep>,
    pub explanation: String,
}

#[derive(Debug, Deserialize)]
pub struct InferenceResponse {
    pub session_id: String,
    pub query: String,
    pub response: String,
    pub matched_patterns: Vec<String>,
    pub confidence: f64,
    pub execution_time_ms: i64,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub reasoning_trace: Option<ReasoningTrace>,
}

#[derive(Debug, Deserialize)]
pub struct PatternMatch {
    pub pattern_id: String,
    pub category: String,
    pub similarity: f64,
    pub data: HashMap<String, serde_json::Value>,
}

// PocketBase Response Wrapper
#[derive(Debug, Deserialize)]
pub struct PocketBaseListResponse<T> {
    pub page: i32,
    pub per_page: i32,
    #[serde(rename = "totalItems")]
    pub total_items: i32,
    #[serde(rename = "totalPages")]
    pub total_pages: i32,
    pub items: Vec<T>,
}
