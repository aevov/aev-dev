use crate::models::*;
use anyhow::Result;
use reqwest::Client;
use sha2::{Digest, Sha256};
use std::collections::HashMap;
use std::time::{SystemTime, UNIX_EPOCH};

pub struct InferenceEngine {
    client: Client,
    base_url: String,
    model_cache: HashMap<String, serde_json::Value>,
}

impl InferenceEngine {
    pub fn new(client: Client, base_url: String) -> Self {
        Self {
            client,
            base_url,
            model_cache: HashMap::new(),
        }
    }

    pub async fn execute(&mut self, request: &InferenceRequest) -> Result<InferenceResponse> {
        let start_time = SystemTime::now();

        // Load model
        let model = self.load_model(&request.model_id).await?;

        // Match patterns
        let matches = self.match_patterns(&request.query).await?;

        // Generate response
        let (response, reasoning) = self.generate_response(&matches, &request.query).await?;

        // Calculate confidence
        let confidence = self.calculate_confidence(&matches);

        // Generate session ID
        let session_id = self.generate_session_id(&request.query);

        let execution_time = start_time.elapsed()?.as_millis() as i64;

        let result = InferenceResponse {
            session_id: session_id.clone(),
            query: request.query.clone(),
            response,
            matched_patterns: matches.iter().map(|m| m.pattern_id.clone()).collect(),
            confidence,
            execution_time_ms: execution_time,
            reasoning_trace: Some(reasoning),
        };

        // Store session
        let _ = self.store_session(request, &result, &model).await;

        Ok(result)
    }

    async fn load_model(&mut self, model_id: &str) -> Result<serde_json::Value> {
        if let Some(cached) = self.model_cache.get(model_id) {
            return Ok(cached.clone());
        }

        let filter = format!("model_name=\"{}\" || id=\"{}\"", model_id, model_id);
        let url = format!(
            "{}/api/collections/aev_models/records?filter={}",
            self.base_url, filter
        );

        let model = match self.client.get(&url).send().await {
            Ok(response) => {
                if let Ok(list) = response.json::<PocketBaseListResponse<serde_json::Value>>().await {
                    if let Some(record) = list.items.first() {
                        record.clone()
                    } else {
                        self.default_model()
                    }
                } else {
                    self.default_model()
                }
            }
            Err(_) => self.default_model(),
        };

        self.model_cache.insert(model_id.to_string(), model.clone());
        Ok(model)
    }

    fn default_model(&self) -> serde_json::Value {
        serde_json::json!({
            "id": "default",
            "model_name": "Default Model",
            "version": "1.0.0",
            "model_type": "pattern-based",
            "pattern_refs": [],
            "model_data": {}
        })
    }

    async fn match_patterns(&self, query: &str) -> Result<Vec<PatternMatch>> {
        let query_words: Vec<String> = query
            .to_lowercase()
            .split_whitespace()
            .map(|s| s.to_string())
            .collect();

        let url = format!(
            "{}/api/collections/patterns/records?page=1&perPage=50&filter=status=\"active\"&sort=-confidence",
            self.base_url
        );

        let response = self.client.get(&url).send().await?;
        let list: PocketBaseListResponse<Pattern> = response.json().await?;

        let mut matches = Vec::new();

        for pattern in list.items {
            let similarity = self.calculate_similarity(&query_words, &pattern);

            if similarity > 0.3 {
                matches.push(PatternMatch {
                    pattern_id: pattern.pattern_id,
                    category: pattern.category,
                    similarity,
                    data: pattern.pattern_data,
                });
            }
        }

        matches.sort_by(|a, b| b.similarity.partial_cmp(&a.similarity).unwrap());
        Ok(matches.into_iter().take(10).collect())
    }

    fn calculate_similarity(&self, query_words: &[String], pattern: &Pattern) -> f64 {
        if let Some(keywords) = &pattern.keywords {
            if keywords.is_empty() {
                return 0.0;
            }

            let pattern_keywords: Vec<String> = keywords.iter().map(|k| k.to_lowercase()).collect();

            let match_count = query_words
                .iter()
                .filter(|word| {
                    pattern_keywords
                        .iter()
                        .any(|k| k.contains(word.as_str()) || word.contains(k.as_str()))
                })
                .count();

            match_count as f64 / query_words.len().max(pattern_keywords.len()) as f64
        } else {
            0.0
        }
    }

    async fn generate_response(
        &self,
        matches: &[PatternMatch],
        query: &str,
    ) -> Result<(String, ReasoningTrace)> {
        let mut steps = Vec::new();

        // Step 1: Analyze query
        let mut step1_data = HashMap::new();
        step1_data.insert("query".to_string(), serde_json::json!(query));
        step1_data.insert("word_count".to_string(), serde_json::json!(query.split_whitespace().count()));

        steps.push(ReasoningStep {
            step_number: 1,
            description: "Analyzed query and identified key concepts".to_string(),
            pattern_used: None,
            confidence: 0.9,
            data: Some(step1_data),
        });

        // Step 2: Pattern matching
        let mut step2_data = HashMap::new();
        step2_data.insert("match_count".to_string(), serde_json::json!(matches.len()));

        steps.push(ReasoningStep {
            step_number: 2,
            description: format!("Found {} relevant patterns", matches.len()),
            pattern_used: matches.first().map(|m| m.pattern_id.clone()),
            confidence: matches.first().map(|m| m.similarity).unwrap_or(0.0),
            data: Some(step2_data),
        });

        // Step 3: Response synthesis
        let response = if !matches.is_empty() {
            let contexts: Vec<String> = matches
                .iter()
                .take(3)
                .filter_map(|m| {
                    m.data.get("context")
                        .or_else(|| m.data.get("sentence"))
                        .and_then(|v| v.as_str())
                        .map(|s| s.to_string())
                })
                .collect();

            if !contexts.is_empty() {
                format!("Based on the available patterns, {}", contexts[0])
            } else {
                format!(
                    "I found {} related patterns about \"{}\". The most relevant pattern suggests this is related to {}.",
                    matches.len(), query, matches[0].category
                )
            }
        } else {
            format!(
                "I don't have enough patterns to provide a detailed answer about \"{}\". This might be a new concept that needs more pattern data.",
                query
            )
        };

        let mut step3_data = HashMap::new();
        step3_data.insert("response_length".to_string(), serde_json::json!(response.len()));

        steps.push(ReasoningStep {
            step_number: 3,
            description: "Synthesized response from matched patterns".to_string(),
            pattern_used: None,
            confidence: if !matches.is_empty() { 0.8 } else { 0.4 },
            data: Some(step3_data),
        });

        let reasoning = ReasoningTrace {
            steps,
            explanation: format!(
                "Processed query through 3 reasoning steps with {} pattern matches.",
                matches.len()
            ),
        };

        Ok((response, reasoning))
    }

    fn calculate_confidence(&self, matches: &[PatternMatch]) -> f64 {
        if matches.is_empty() {
            return 0.0;
        }

        let avg_similarity: f64 = matches.iter().map(|m| m.similarity).sum::<f64>() / matches.len() as f64;
        (avg_similarity * 1.2).min(1.0)
    }

    fn generate_session_id(&self, query: &str) -> String {
        let timestamp = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos()
            .to_string();

        let mut hasher = Sha256::new();
        hasher.update(query.as_bytes());
        hasher.update(timestamp.as_bytes());

        hex::encode(&hasher.finalize()[..8])
    }

    async fn store_session(
        &self,
        request: &InferenceRequest,
        response: &InferenceResponse,
        _model: &serde_json::Value,
    ) -> Result<()> {
        let url = format!("{}/api/collections/inference_sessions/records", self.base_url);

        let session_data = serde_json::json!({
            "session_id": response.session_id,
            "model_id": request.model_id,
            "query": request.query,
            "response": response.response,
            "matched_patterns": response.matched_patterns,
            "confidence": response.confidence,
            "execution_time_ms": response.execution_time_ms,
            "reasoning_trace": response.reasoning_trace,
            "context": request.context
        });

        self.client.post(&url).json(&session_data).send().await?;
        Ok(())
    }

    pub async fn get_session(&self, session_id: &str) -> Result<serde_json::Value> {
        let filter = format!("session_id=\"{}\"", session_id);
        let url = format!(
            "{}/api/collections/inference_sessions/records?filter={}",
            self.base_url, filter
        );

        let response = self.client.get(&url).send().await?;
        let list: PocketBaseListResponse<serde_json::Value> = response.json().await?;

        list.items
            .first()
            .cloned()
            .ok_or_else(|| anyhow::anyhow!("Session not found"))
    }

    pub async fn get_reasoning_trace(&self, session_id: &str) -> Result<Option<ReasoningTrace>> {
        let session = self.get_session(session_id).await?;

        if let Some(trace) = session.get("reasoning_trace") {
            Ok(serde_json::from_value(trace.clone()).ok())
        } else {
            Ok(None)
        }
    }
}
