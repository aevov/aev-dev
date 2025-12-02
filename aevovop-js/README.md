# AevovOP JavaScript SDK

JavaScript/Node.js SDK for AevovOP - Decentralized AI Platform built on PocketBase.

## Installation

```bash
npm install aevovop-js
# or
yarn add aevovop-js
```

## Quick Start

```javascript
import AevovOPClient from 'aevovop-js';

// Initialize client
const client = new AevovOPClient('http://localhost:8090');

// Extract patterns
const patterns = await client.extractPatterns({
  text: 'Machine learning transforms AI with neural networks',
  strategy: 'hybrid'
});

// Execute inference
const result = await client.executeInference({
  model_id: 'default',
  query: 'What is machine learning?'
});

console.log(result.response);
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

```javascript
const client = new AevovOPClient(baseUrl);
```

### Authentication

```javascript
// Login
await client.auth('user@example.com', 'password');

// Check auth status
if (client.isAuthenticated) {
  console.log('Authenticated!');
}

// Logout
client.logout();
```

### Pattern Extraction

```javascript
const result = await client.extractPatterns({
  text: 'Your text here',
  strategy: 'hybrid', // keyword, semantic, structural, hybrid
  options: {}
});

console.log(result.patterns);
console.log(result.extraction_time_ms);
```

### Pattern Search

```javascript
const results = await client.searchPatterns({
  query: 'machine learning',
  category: 'nlp',
  min_confidence: 0.5,
  limit: 10,
  offset: 0
});

console.log(results.patterns);
console.log(results.total);
```

### Pattern Validation

```javascript
const validation = await client.validatePattern({
  pattern_id: 'pattern-id',
  pattern: patternObject,
  options: {}
});

console.log(validation.is_valid);
console.log(validation.confidence);
```

### AI Inference

```javascript
const inference = await client.executeInference({
  model_id: 'default',
  query: 'What is AI?',
  context: {},
  max_tokens: 1000
});

console.log(inference.response);
console.log(inference.confidence);
console.log(inference.matched_patterns);
```

### Reasoning Trace

```javascript
const trace = await client.getReasoningTrace(sessionId);

trace.steps.forEach(step => {
  console.log(`${step.step_number}. ${step.description}`);
});
```

### Realtime Subscriptions

```javascript
// Subscribe to patterns
client.subscribe('patterns', (data) => {
  console.log('Pattern update:', data.record);
});

// Unsubscribe
await client.unsubscribe('patterns');
```

## Examples

See the `examples/` directory for complete examples:

- `basic.js` - Basic usage of all features
- More examples coming soon!

## TypeScript Support

This SDK includes JSDoc type definitions for IDE autocomplete. Full TypeScript support coming soon.

## Development

```bash
# Install dependencies
npm install

# Run examples
npm run example

# Run tests
npm test
```

## License

MIT License - See LICENSE file for details.

## Links

- [AevovOP Main Repository](https://github.com/Jesse-wakandaisland/aev-dev)
- [PocketBase JavaScript SDK](https://github.com/pocketbase/js-sdk)
- [Documentation](../README.md)
