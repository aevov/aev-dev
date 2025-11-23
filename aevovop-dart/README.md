# AevovOP Dart SDK

Dart SDK for AevovOP - Decentralized AI Platform built on PocketBase.

## Installation

Add to your `pubspec.yaml`:

```yaml
dependencies:
  aevovop_dart: ^1.0.0
```

Then run:

```bash
dart pub get
```

## Quick Start

```dart
import 'package:aevovop_dart/aevovop_dart.dart';

void main() async {
  // Initialize client
  final client = AevovOPClient('http://localhost:8090');

  // Extract patterns
  final patterns = await client.extractPatterns(
    ExtractionRequest(
      text: 'Machine learning transforms AI with neural networks',
      strategy: 'hybrid',
    ),
  );

  // Execute inference
  final result = await client.executeInference(
    InferenceRequest(
      modelId: 'default',
      query: 'What is machine learning?',
    ),
  );

  print(result.response);
}
```

## Features

- ✅ **Pattern Extraction** - Extract patterns using multiple strategies
- ✅ **Pattern Validation** - Validate pattern quality
- ✅ **Pattern Search** - Search patterns with filters
- ✅ **AI Inference** - Local inference with explainability
- ✅ **Realtime Updates** - Subscribe to pattern/inference updates
- ✅ **Authentication** - Built-in auth support

## API Reference

### Client Initialization

```dart
final client = AevovOPClient('http://localhost:8090');
```

### Authentication

```dart
// Login
await client.auth('user@example.com', 'password');

// Check auth status
if (client.isAuthenticated) {
  print('Authenticated!');
}

// Logout
client.logout();
```

### Pattern Extraction

```dart
final result = await client.extractPatterns(
  ExtractionRequest(
    text: 'Your text here',
    strategy: 'hybrid', // keyword, semantic, structural, hybrid
  ),
);

print(result.patterns);
print(result.extractionTimeMs);
```

### Pattern Search

```dart
final results = await client.searchPatterns(
  SearchRequest(
    query: 'machine learning',
    category: 'nlp',
    minConfidence: 0.5,
    limit: 10,
  ),
);

print(results.patterns);
print(results.total);
```

### Pattern Validation

```dart
final validation = await client.validatePattern(
  ValidationRequest(
    patternId: 'pattern-id',
    pattern: patternObject,
  ),
);

print(validation.isValid);
print(validation.confidence);
```

### AI Inference

```dart
final inference = await client.executeInference(
  InferenceRequest(
    modelId: 'default',
    query: 'What is AI?',
    context: {},
    maxTokens: 1000,
  ),
);

print(inference.response);
print(inference.confidence);
print(inference.matchedPatterns);
```

### Reasoning Trace

```dart
final trace = await client.getReasoningTrace(sessionId);

if (trace != null) {
  for (final step in trace.steps) {
    print('${step.stepNumber}. ${step.description}');
  }
}
```

### Realtime Subscriptions

```dart
// Subscribe to patterns
client.subscribe('patterns', (data) {
  print('Pattern update: $data');
});

// Unsubscribe
await client.unsubscribe('patterns');
```

## Examples

See the `example/` directory for complete examples:

- `main.dart` - Basic usage of all features

## Development

```bash
# Get dependencies
dart pub get

# Run example
dart run example/main.dart

# Run tests
dart test
```

## License

MIT License - See LICENSE file for details.

## Links

- [AevovOP Main Repository](https://github.com/Jesse-wakandaisland/aev-dev)
- [PocketBase Dart SDK](https://github.com/pocketbase/dart-sdk)
- [Documentation](../README.md)
