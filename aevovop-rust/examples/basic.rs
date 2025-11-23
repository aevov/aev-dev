use aevovop_rust::*;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    // Initialize client
    let client = AevovOPClient::new("http://localhost:8090");

    println!("🚀 AevovOP Rust SDK Example\n");

    // Example 1: Extract patterns
    println!("📊 Extracting patterns from text...");
    let extraction_result = client
        .extract_patterns(&ExtractionRequest {
            text: "Machine learning is transforming AI. Neural networks enable deep learning and pattern recognition.".to_string(),
            strategy: "hybrid".to_string(),
            model: None,
            options: None,
        })
        .await?;

    println!(
        "✓ Extracted {} patterns in {}ms",
        extraction_result.total_patterns, extraction_result.extraction_time_ms
    );
    if let Some(pattern) = extraction_result.patterns.first() {
        println!("Sample pattern: {}", pattern.category);
    }
    println!();

    // Example 2: Search patterns
    println!("🔍 Searching for patterns...");
    let search_result = client
        .search_patterns(&SearchRequest {
            query: "machine".to_string(),
            category: Some("nlp".to_string()),
            min_confidence: None,
            limit: Some(5),
            offset: None,
        })
        .await?;

    println!("✓ Found {} patterns", search_result.total);
    if let Some(pattern) = search_result.patterns.first() {
        println!("Top result: {}", pattern.pattern_id);
    }
    println!();

    // Example 3: Execute inference
    println!("🧠 Running inference...");
    let inference_result = client
        .execute_inference(&InferenceRequest {
            model_id: "default".to_string(),
            query: "What is machine learning?".to_string(),
            context: None,
            max_tokens: None,
            stream: None,
        })
        .await?;

    println!(
        "✓ Inference completed in {}ms",
        inference_result.execution_time_ms
    );
    println!("Response: {}", inference_result.response);
    println!("Confidence: {}", inference_result.confidence);
    println!(
        "Matched patterns: {}",
        inference_result.matched_patterns.len()
    );
    println!();

    // Example 4: Get reasoning trace
    println!("🔬 Getting reasoning trace...");
    if let Some(reasoning) = client
        .get_reasoning_trace(&inference_result.session_id)
        .await?
    {
        println!("Reasoning steps:");
        for step in reasoning.steps {
            println!(
                "  {}. {} (confidence: {})",
                step.step_number, step.description, step.confidence
            );
        }
    }
    println!();

    // Example 5: Validate pattern
    if let Some(pattern) = extraction_result.patterns.first() {
        println!("✅ Validating pattern...");
        let validation = client
            .validate_pattern(&ValidationRequest {
                pattern_id: pattern.pattern_id.clone(),
                pattern: Some(pattern.clone()),
                options: None,
            })
            .await?;

        println!(
            "Validation result: {}",
            if validation.is_valid { "VALID" } else { "INVALID" }
        );
        println!("Confidence: {}", validation.confidence);
        println!("Consensus: {}", validation.consensus);
    }

    println!("\n✅ All examples completed successfully!");

    Ok(())
}
