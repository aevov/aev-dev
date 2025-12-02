pub mod models;
pub mod pattern;
pub mod inference;

use anyhow::Result;
use reqwest::Client;
use std::time::Duration;

pub use models::*;
pub use pattern::{PatternExtractor, PatternValidator, PatternSearcher};
pub use inference::InferenceEngine;

/// AevovOP Rust SDK Client
pub struct AevovOPClient {
    client: Client,
    base_url: String,
    auth_token: Option<String>,
}

impl AevovOPClient {
    /// Create a new AevovOP client
    pub fn new(base_url: impl Into<String>) -> Self {
        let client = Client::builder()
            .timeout(Duration::from_secs(30))
            .build()
            .unwrap();

        Self {
            client,
            base_url: base_url.into(),
            auth_token: None,
        }
    }

    /// Authenticate with email and password
    pub async fn auth(&mut self, email: &str, password: &str) -> Result<()> {
        let url = format!("{}/api/collections/users/auth-with-password", self.base_url);

        let auth_data = serde_json::json!({
            "identity": email,
            "password": password
        });

        let response = self.client.post(&url).json(&auth_data).send().await?;
        let auth_response: serde_json::Value = response.json().await?;

        if let Some(token) = auth_response.get("token").and_then(|t| t.as_str()) {
            self.auth_token = Some(token.to_string());
        }

        Ok(())
    }

    /// Check if authenticated
    pub fn is_authenticated(&self) -> bool {
        self.auth_token.is_some()
    }

    /// Get current auth token
    pub fn token(&self) -> Option<&str> {
        self.auth_token.as_deref()
    }

    /// Logout
    pub fn logout(&mut self) {
        self.auth_token = None;
    }

    /// Extract patterns from text
    pub async fn extract_patterns(&self, request: &ExtractionRequest) -> Result<ExtractionResponse> {
        let extractor = PatternExtractor::new(self.client.clone(), self.base_url.clone());
        extractor.extract(request).await
    }

    /// Validate a pattern
    pub async fn validate_pattern(&self, request: &ValidationRequest) -> Result<ValidationResult> {
        let validator = PatternValidator::new(self.client.clone(), self.base_url.clone());
        validator.validate(request).await
    }

    /// Search patterns
    pub async fn search_patterns(&self, request: &SearchRequest) -> Result<SearchResponse> {
        let searcher = PatternSearcher::new(self.client.clone(), self.base_url.clone());
        searcher.search(request).await
    }

    /// Execute inference
    pub async fn execute_inference(&self, request: &InferenceRequest) -> Result<InferenceResponse> {
        let mut engine = InferenceEngine::new(self.client.clone(), self.base_url.clone());
        engine.execute(request).await
    }

    /// Get inference session
    pub async fn get_inference_session(&self, session_id: &str) -> Result<serde_json::Value> {
        let engine = InferenceEngine::new(self.client.clone(), self.base_url.clone());
        engine.get_session(session_id).await
    }

    /// Get reasoning trace
    pub async fn get_reasoning_trace(&self, session_id: &str) -> Result<Option<ReasoningTrace>> {
        let engine = InferenceEngine::new(self.client.clone(), self.base_url.clone());
        engine.get_reasoning_trace(session_id).await
    }
}
