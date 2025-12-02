use crate::models::*;
use anyhow::Result;
use reqwest::Client;
use chrono::Utc;

pub struct PatternValidator {
    client: Client,
    base_url: String,
}

impl PatternValidator {
    pub fn new(client: Client, base_url: String) -> Self {
        Self { client, base_url }
    }

    pub async fn validate(&self, request: &ValidationRequest) -> Result<ValidationResult> {
        let pattern = if let Some(p) = &request.pattern {
            p.clone()
        } else {
            self.load_pattern(&request.pattern_id).await?
        };

        let checks = vec![
            self.validate_data(&pattern),
            self.validate_keywords(&pattern),
            self.validate_confidence(&pattern),
            self.validate_category(&pattern),
        ];

        let passed_checks = checks.iter().filter(|&&c| c).count();
        let total_checks = checks.len();

        let is_valid = passed_checks as f64 >= total_checks as f64 * 0.75;
        let confidence = passed_checks as f64 / total_checks as f64;

        let result = ValidationResult {
            pattern_id: pattern.pattern_id.clone(),
            is_valid,
            confidence,
            consensus: confidence >= 0.8,
            validators: 1,
            timestamp: Utc::now().to_rfc3339(),
        };

        // Store validation result
        let _ = self.store_validation(&result).await;

        Ok(result)
    }

    async fn load_pattern(&self, pattern_id: &str) -> Result<Pattern> {
        let filter = format!("pattern_id=\"{}\"", pattern_id);
        let url = format!(
            "{}/api/collections/patterns/records?filter={}",
            self.base_url, filter
        );

        let response = self.client.get(&url).send().await?;
        let list: PocketBaseListResponse<Pattern> = response.json().await?;

        list.items
            .first()
            .cloned()
            .ok_or_else(|| anyhow::anyhow!("Pattern not found"))
    }

    async fn store_validation(&self, result: &ValidationResult) -> Result<()> {
        let url = format!("{}/api/collections/consensus_validations/records", self.base_url);

        self.client.post(&url).json(result).send().await?;
        Ok(())
    }

    fn validate_data(&self, pattern: &Pattern) -> bool {
        !pattern.pattern_data.is_empty()
    }

    fn validate_keywords(&self, pattern: &Pattern) -> bool {
        pattern.keywords.as_ref().map(|k| !k.is_empty()).unwrap_or(false)
    }

    fn validate_confidence(&self, pattern: &Pattern) -> bool {
        pattern.confidence >= 0.0 && pattern.confidence <= 1.0
    }

    fn validate_category(&self, pattern: &Pattern) -> bool {
        let valid_categories = ["nlp", "code", "reference", "data", "system"];
        valid_categories.contains(&pattern.category.as_str())
    }
}
