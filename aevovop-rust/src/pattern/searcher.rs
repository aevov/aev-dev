use crate::models::*;
use anyhow::Result;
use reqwest::Client;

pub struct PatternSearcher {
    client: Client,
    base_url: String,
}

impl PatternSearcher {
    pub fn new(client: Client, base_url: String) -> Self {
        Self { client, base_url }
    }

    pub async fn search(&self, request: &SearchRequest) -> Result<SearchResponse> {
        let mut filters = Vec::new();

        if let Some(category) = &request.category {
            filters.push(format!("category=\"{}\"", category));
        }

        if let Some(min_conf) = request.min_confidence {
            if min_conf > 0.0 {
                filters.push(format!("confidence>={}", min_conf));
            }
        }

        if !request.query.is_empty() {
            filters.push(format!(
                "(keywords~\"{}\" || pattern_id~\"{}\")",
                request.query, request.query
            ));
        }

        let filter = if filters.is_empty() {
            String::new()
        } else {
            filters.join(" && ")
        };

        let page = if let (Some(offset), Some(limit)) = (request.offset, request.limit) {
            (offset / limit) + 1
        } else {
            1
        };

        let per_page = request.limit.unwrap_or(20);

        let url = format!(
            "{}/api/collections/patterns/records?page={}&perPage={}&filter={}&sort=-confidence,-created",
            self.base_url, page, per_page, filter
        );

        let response = self.client.get(&url).send().await?;
        let list: PocketBaseListResponse<Pattern> = response.json().await?;

        Ok(SearchResponse {
            patterns: list.items,
            total: list.total_items as usize,
            query: request.query.clone(),
        })
    }

    pub async fn find_similar(&self, pattern_id: &str, limit: i32) -> Result<Vec<Pattern>> {
        let filter = format!("pattern_id=\"{}\"", pattern_id);
        let url = format!(
            "{}/api/collections/patterns/records?filter={}",
            self.base_url, filter
        );

        let response = self.client.get(&url).send().await?;
        let list: PocketBaseListResponse<Pattern> = response.json().await?;

        if let Some(source_pattern) = list.items.first() {
            let similar_url = format!(
                "{}/api/collections/patterns/records?page=1&perPage={}&filter=category=\"{}\" && pattern_id!=\"{}\"&sort=-confidence,-quality_score",
                self.base_url, limit, source_pattern.category, pattern_id
            );

            let similar_response = self.client.get(&similar_url).send().await?;
            let similar_list: PocketBaseListResponse<Pattern> = similar_response.json().await?;

            Ok(similar_list.items)
        } else {
            Ok(Vec::new())
        }
    }
}
