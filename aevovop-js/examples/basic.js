import AevovOPClient from '../src/index.js';

// Example usage of AevovOP JavaScript SDK

async function main() {
  // Initialize client
  const client = new AevovOPClient('http://localhost:8090');

  console.log('🚀 AevovOP JavaScript SDK Example\n');

  try {
    // Example 1: Extract patterns
    console.log('📊 Extracting patterns from text...');
    const extractionResult = await client.extractPatterns({
      text: 'Machine learning is transforming AI. Neural networks enable deep learning and pattern recognition.',
      strategy: 'hybrid'
    });

    console.log(`✓ Extracted ${extractionResult.total_patterns} patterns in ${extractionResult.extraction_time_ms}ms`);
    console.log('Sample pattern:', extractionResult.patterns[0]);
    console.log('');

    // Example 2: Search patterns
    console.log('🔍 Searching for patterns...');
    const searchResult = await client.searchPatterns({
      query: 'machine',
      category: 'nlp',
      limit: 5
    });

    console.log(`✓ Found ${searchResult.total} patterns`);
    console.log('Top result:', searchResult.patterns[0]);
    console.log('');

    // Example 3: Execute inference
    console.log('🧠 Running inference...');
    const inferenceResult = await client.executeInference({
      model_id: 'default',
      query: 'What is machine learning?'
    });

    console.log(`✓ Inference completed in ${inferenceResult.execution_time_ms}ms`);
    console.log('Response:', inferenceResult.response);
    console.log('Confidence:', inferenceResult.confidence);
    console.log('Matched patterns:', inferenceResult.matched_patterns.length);
    console.log('');

    // Example 4: Get reasoning trace
    console.log('🔬 Getting reasoning trace...');
    const reasoning = await client.getReasoningTrace(inferenceResult.session_id);

    console.log('Reasoning steps:');
    reasoning.steps.forEach(step => {
      console.log(`  ${step.step_number}. ${step.description} (confidence: ${step.confidence})`);
    });
    console.log('');

    // Example 5: Validate pattern
    if (extractionResult.patterns.length > 0) {
      console.log('✅ Validating pattern...');
      const validation = await client.validatePattern({
        pattern_id: extractionResult.patterns[0].pattern_id,
        pattern: extractionResult.patterns[0]
      });

      console.log('Validation result:', validation.is_valid ? 'VALID' : 'INVALID');
      console.log('Confidence:', validation.confidence);
      console.log('Consensus:', validation.consensus);
    }

    console.log('\n✅ All examples completed successfully!');

  } catch (error) {
    console.error('❌ Error:', error.message);
  }
}

// Run if called directly
if (import.meta.url === `file://${process.argv[1]}`) {
  main();
}

export default main;
