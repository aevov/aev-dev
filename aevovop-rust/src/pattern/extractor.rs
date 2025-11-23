use crate::models::*;
use anyhow::Result;
use reqwest::Client;
use sha2::{Digest, Sha256};
use std::collections::HashMap;
use std::time::{SystemTime, UNIX_EPOCH};

pub struct PatternExtractor {
    client: Client,
    base_url: String,
}

impl PatternExtractor {
    pub fn new(client: Client, base_url: String) -> Self {
        Self { client, base_url }
    }

    pub async fn extract(&self, request: &ExtractionRequest) -> Result<ExtractionResponse> {
        let start_time = SystemTime::now();
        let text = &request.text;
        let strategy = &request.strategy;

        let patterns = match strategy.as_str() {
            "keyword" => self.extract_keyword_patterns(text).await?,
            "semantic" => self.extract_semantic_patterns(text).await?,
            "structural" => self.extract_structural_patterns(text).await?,
            "hybrid" | _ => self.extract_hybrid_patterns(text).await?,
        };

        // Store patterns in database
        for pattern in &patterns {
            let _ = self.store_pattern(pattern).await;
        }

        let extraction_time = start_time.elapsed()?.as_millis() as i64;

        Ok(ExtractionResponse {
            patterns: patterns.clone(),
            total_patterns: patterns.len(),
            extraction_time_ms: extraction_time,
            strategy: strategy.clone(),
        })
    }

    async fn extract_keyword_patterns(&self, text: &str) -> Result<Vec<Pattern>> {
        let mut patterns = Vec::new();
        let words: Vec<&str> = text.split_whitespace().collect();
        let mut word_freq: HashMap<String, usize> = HashMap::new();

        for word in &words {
            let cleaned: String = word
                .to_lowercase()
                .chars()
                .filter(|c| c.is_alphanumeric())
                .collect();

            if cleaned.len() > 3 {
                *word_freq.entry(cleaned).or_insert(0) += 1;
            }
        }

        for (keyword, freq) in word_freq.iter() {
            if *freq >= 2 {
                let mut pattern_data = HashMap::new();
                pattern_data.insert("keyword".to_string(), serde_json::json!(keyword));
                pattern_data.insert("frequency".to_string(), serde_json::json!(freq));
                pattern_data.insert("context".to_string(), serde_json::json!(text));

                patterns.push(Pattern {
                    id: None,
                    pattern_id: self.generate_pattern_id(keyword),
                    category: "nlp".to_string(),
                    subcategory: Some("keyword".to_string()),
                    pattern_data,
                    keywords: Some(vec![keyword.clone()]),
                    embedding: None,
                    confidence: (*freq as f64) / (words.len() as f64),
                    source_model: None,
                    quality_score: 50.0,
                    usage_count: 0,
                    synced: false,
                    status: "active".to_string(),
                    created: None,
                    updated: None,
                });
            }
        }

        Ok(patterns)
    }

    async fn extract_semantic_patterns(&self, text: &str) -> Result<Vec<Pattern>> {
        let mut patterns = Vec::new();
        let sentences: Vec<&str> = text
            .split(|c| c == '.' || c == '!' || c == '?')
            .filter(|s| !s.trim().is_empty())
            .collect();

        for sentence in sentences {
            let trimmed = sentence.trim();
            if trimmed.len() > 20 {
                let mut pattern_data = HashMap::new();
                pattern_data.insert("sentence".to_string(), serde_json::json!(trimmed));
                pattern_data.insert("length".to_string(), serde_json::json!(trimmed.len()));

                let keywords: Vec<String> = trimmed
                    .split_whitespace()
                    .take(5)
                    .map(|s| s.to_string())
                    .collect();

                patterns.push(Pattern {
                    id: None,
                    pattern_id: self.generate_pattern_id(trimmed),
                    category: "nlp".to_string(),
                    subcategory: Some("semantic".to_string()),
                    pattern_data,
                    keywords: Some(keywords),
                    embedding: None,
                    confidence: 0.7,
                    source_model: None,
                    quality_score: 60.0,
                    usage_count: 0,
                    synced: false,
                    status: "active".to_string(),
                    created: None,
                    updated: None,
                });
            }
        }

        Ok(patterns)
    }

    async fn extract_structural_patterns(&self, text: &str) -> Result<Vec<Pattern>> {
        let mut patterns = Vec::new();

        // Detect code blocks
        let code_regex = regex::Regex::new(r"```[\s\S]*?```|`[^`]+`").unwrap();
        for cap in code_regex.captures_iter(text) {
            if let Some(block) = cap.get(0) {
                let code = block.as_str();
                let mut pattern_data = HashMap::new();
                pattern_data.insert("code".to_string(), serde_json::json!(code));
                pattern_data.insert(
                    "type".to_string(),
                    serde_json::json!(if code.starts_with("```") { "block" } else { "inline" }),
                );

                patterns.push(Pattern {
                    id: None,
                    pattern_id: self.generate_pattern_id(code),
                    category: "code".to_string(),
                    subcategory: Some("structural".to_string()),
                    pattern_data,
                    keywords: None,
                    embedding: None,
                    confidence: 0.85,
                    source_model: None,
                    quality_score: 70.0,
                    usage_count: 0,
                    synced: false,
                    status: "active".to_string(),
                    created: None,
                    updated: None,
                });
            }
        }

        // Detect URLs
        let url_regex = regex::Regex::new(r"https?://[^\s]+").unwrap();
        for cap in url_regex.captures_iter(text) {
            if let Some(url_match) = cap.get(0) {
                let url = url_match.as_str();
                let mut pattern_data = HashMap::new();
                pattern_data.insert("url".to_string(), serde_json::json!(url));

                patterns.push(Pattern {
                    id: None,
                    pattern_id: self.generate_pattern_id(url),
                    category: "reference".to_string(),
                    subcategory: Some("url".to_string()),
                    pattern_data,
                    keywords: Some(vec![url.to_string()]),
                    embedding: None,
                    confidence: 0.95,
                    source_model: None,
                    quality_score: 80.0,
                    usage_count: 0,
                    synced: false,
                    status: "active".to_string(),
                    created: None,
                    updated: None,
                });
            }
        }

        Ok(patterns)
    }

    async fn extract_hybrid_patterns(&self, text: &str) -> Result<Vec<Pattern>> {
        let mut all_patterns = Vec::new();

        let keyword_patterns = self.extract_keyword_patterns(text).await?;
        let semantic_patterns = self.extract_semantic_patterns(text).await?;
        let structural_patterns = self.extract_structural_patterns(text).await?;

        all_patterns.extend(keyword_patterns);
        all_patterns.extend(semantic_patterns);
        all_patterns.extend(structural_patterns);

        Ok(all_patterns)
    }

    async fn store_pattern(&self, pattern: &Pattern) -> Result<()> {
        let url = format!("{}/api/collections/patterns/records", self.base_url);

        match self.client.post(&url).json(pattern).send().await {
            Ok(_) => Ok(()),
            Err(_) => {
                // Pattern might exist, try to update
                let filter = format!("pattern_id=\"{}\"", pattern.pattern_id);
                let list_url = format!(
                    "{}/api/collections/patterns/records?filter={}",
                    self.base_url, filter
                );

                if let Ok(response) = self.client.get(&list_url).send().await {
                    if let Ok(list) = response.json::<PocketBaseListResponse<Pattern>>().await {
                        if let Some(existing) = list.items.first() {
                            let update_url = format!(
                                "{}/api/collections/patterns/records/{}",
                                self.base_url,
                                existing.id.as_ref().unwrap()
                            );

                            let mut update_data = HashMap::new();
                            update_data.insert("usage_count", serde_json::json!(existing.usage_count + 1));

                            self.client.patch(&update_url).json(&update_data).send().await?;
                        }
                    }
                }
                Ok(())
            }
        }
    }

    fn generate_pattern_id(&self, data: &str) -> String {
        let timestamp = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos()
            .to_string();

        let mut hasher = Sha256::new();
        hasher.update(data.as_bytes());
        hasher.update(timestamp.as_bytes());

        hex::encode(&hasher.finalize()[..8])
    }
}
