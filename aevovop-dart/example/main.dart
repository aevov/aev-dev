import 'package:aevovop_dart/aevovop_dart.dart';

void main() async {
  // Initialize client
  final client = AevovOPClient('http://localhost:8090');

  print('🚀 AevovOP Dart SDK Example\n');

  try {
    // Example 1: Extract patterns
    print('📊 Extracting patterns from text...');
    final extractionResult = await client.extractPatterns(
      ExtractionRequest(
        text: 'Machine learning is transforming AI. '
            'Neural networks enable deep learning and pattern recognition.',
        strategy: 'hybrid',
      ),
    );

    print('✓ Extracted ${extractionResult.totalPatterns} patterns '
        'in ${extractionResult.extractionTimeMs}ms');
    if (extractionResult.patterns.isNotEmpty) {
      print('Sample pattern: ${extractionResult.patterns.first.category}');
    }
    print('');

    // Example 2: Search patterns
    print('🔍 Searching for patterns...');
    final searchResult = await client.searchPatterns(
      SearchRequest(
        query: 'machine',
        category: 'nlp',
        limit: 5,
      ),
    );

    print('✓ Found ${searchResult.total} patterns');
    if (searchResult.patterns.isNotEmpty) {
      print('Top result: ${searchResult.patterns.first.patternId}');
    }
    print('');

    // Example 3: Execute inference
    print('🧠 Running inference...');
    final inferenceResult = await client.executeInference(
      InferenceRequest(
        modelId: 'default',
        query: 'What is machine learning?',
      ),
    );

    print('✓ Inference completed in ${inferenceResult.executionTimeMs}ms');
    print('Response: ${inferenceResult.response}');
    print('Confidence: ${inferenceResult.confidence}');
    print('Matched patterns: ${inferenceResult.matchedPatterns.length}');
    print('');

    // Example 4: Get reasoning trace
    print('🔬 Getting reasoning trace...');
    final reasoning = await client.getReasoningTrace(inferenceResult.sessionId);

    if (reasoning != null) {
      print('Reasoning steps:');
      for (final step in reasoning.steps) {
        print('  ${step.stepNumber}. ${step.description} '
            '(confidence: ${step.confidence})');
      }
    }
    print('');

    // Example 5: Validate pattern
    if (extractionResult.patterns.isNotEmpty) {
      print('✅ Validating pattern...');
      final validation = await client.validatePattern(
        ValidationRequest(
          patternId: extractionResult.patterns.first.patternId,
          pattern: extractionResult.patterns.first,
        ),
      );

      print('Validation result: ${validation.isValid ? "VALID" : "INVALID"}');
      print('Confidence: ${validation.confidence}');
      print('Consensus: ${validation.consensus}');
    }

    print('\n✅ All examples completed successfully!');
  } catch (e) {
    print('❌ Error: $e');
  }
}
