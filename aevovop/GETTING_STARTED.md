# Getting Started with AevovOP

**Version**: 2.0.0

Welcome to AevovOP - the Aevov Optimized Platform! This guide will help you get started with developing and using the system.

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Development Setup](#development-setup)
3. [Core Concepts](#core-concepts)
4. [Your First API Call](#your-first-api-call)
5. [Common Use Cases](#common-use-cases)
6. [Best Practices](#best-practices)
7. [Next Steps](#next-steps)

---

## Quick Start

### 1. Install Dependencies

```bash
# Install Go 1.21+
sudo apt-get update
sudo apt-get install golang-1.21

# Verify installation
go version
```

### 2. Clone and Build

```bash
# Clone repository
git clone https://github.com/aevov/aevovop.git
cd aevovop

# Install dependencies
go mod download

# Build
make build

# Or directly with go
go build -o aevovop main.go
```

### 3. Run Development Server

```bash
# Run with default settings
./aevovop serve

# Or specify port
./aevovop serve --http=0.0.0.0:8090
```

### 4. Verify Installation

```bash
# Check health
curl http://localhost:8090/api/health

# Expected response:
# {
#   "status": "healthy",
#   "version": "2.0.0",
#   "name": "AevovOP - Aevov Optimized Platform"
# }
```

---

## Development Setup

### Project Structure

```
aevovop/
├── main.go                 # Application entry point
├── internal/               # Internal packages
│   ├── pattern/           # Pattern extraction
│   ├── inference/         # AI inference
│   ├── storage/           # Storage management
│   ├── consensus/         # Consensus protocol
│   ├── network/           # Network & nodes
│   ├── rewards/           # Rewards & AevCoin
│   ├── analytics/         # Analytics & metrics
│   └── handlers/          # HTTP handlers
├── migrations/            # Database migrations
├── pb_data/              # PocketBase data directory
├── docs/                 # Documentation
└── tests/                # Test files
```

### Development Tools

#### Install Development Dependencies

```bash
# Install air for live reloading
go install github.com/cosmtrek/air@latest

# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Install mockgen for mocks
go install github.com/golang/mock/mockgen@latest
```

#### Live Reloading

Create `.air.toml`:

```toml
root = "."
tmp_dir = "tmp"

[build]
  cmd = "go build -o ./tmp/aevovop ."
  bin = "tmp/aevovop"
  include_ext = ["go"]
  exclude_dir = ["tmp", "vendor", "pb_data"]
  delay = 1000
```

Run with air:
```bash
air
```

### IDE Setup

#### VS Code

Install extensions:
- Go (golang.go)
- REST Client (humao.rest-client)
- Thunder Client

`.vscode/settings.json`:
```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "workspace",
  "[go]": {
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    }
  }
}
```

#### GoLand/IntelliJ

- Enable Go modules support
- Configure code style (gofmt)
- Set up run configurations

---

## Core Concepts

### 1. Pattern System

Patterns are AI-extracted knowledge structures.

**Extract a Pattern:**
```go
import "github.com/aevov/aevovop/internal/pattern"

extractor := pattern.NewExtractor(app)
response, err := extractor.Extract(ctx, &pattern.ExtractionRequest{
    Text:     "Your text here",
    Strategy: "hybrid",
    Category: "nlp",
})
```

### 2. Inference System

Run local AI inference without external APIs.

**Execute Inference:**
```go
import "github.com/aevov/aevovop/internal/inference"

engine := inference.NewEngine(app)
response, err := engine.Execute(ctx, &inference.InferenceRequest{
    ModelID: "model_v1_nlp",
    Query:   "What is AI?",
    Context: map[string]interface{}{"session": "123"},
})
```

### 3. Storage System

Distributed multi-cloud storage with encryption.

**Upload Chunk:**
```go
import "github.com/aevov/aevovop/internal/storage"

manager := storage.NewChunkManager(app, orchestrator)
chunkInfo, err := manager.CreateChunk(ctx, dataReader, "user_data", &storage.StorageConfig{
    MinRedundancy: 3,
    Encryption:    true,
    Compression:   "gzip",
})
```

### 4. Consensus System

Byzantine fault-tolerant consensus for validation.

**Initiate Consensus:**
```go
import "github.com/aevov/aevovop/internal/consensus"

engine := consensus.NewEngine(app, config)
round, err := engine.Initiate(ctx, &consensus.InitiateRequest{
    Type:      consensus.ConsensusTypePatternValidation,
    Subject:   "pattern_abc123",
    Threshold: 0.66,
})
```

### 5. Rewards System

AevCoin cryptocurrency and reward distribution.

**Calculate Reward:**
```go
import "github.com/aevov/aevovop/internal/rewards"

calculator := rewards.NewCalculator(app, config)
response, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
    NodeID: "node_abc123",
    Type:   rewards.RewardTypeValidation,
    Metadata: map[string]interface{}{
        "quality": "high",
    },
})
```

---

## Your First API Call

### Using cURL

#### 1. Extract a Pattern

```bash
curl -X POST http://localhost:8090/api/aevovop/patterns/extract \
  -H "Content-Type: application/json" \
  -d '{
    "text": "Machine learning is a subset of artificial intelligence that enables computers to learn from data.",
    "strategy": "hybrid",
    "category": "nlp"
  }'
```

#### 2. Run Inference

```bash
curl -X POST http://localhost:8090/api/aevovop/inference/execute \
  -H "Content-Type: application/json" \
  -d '{
    "model_id": "model_v1_nlp",
    "query": "What is machine learning?",
    "context": {}
  }'
```

#### 3. Register a Node

```bash
curl -X POST http://localhost:8090/api/aevovop/network/nodes/register \
  -H "Content-Type: application/json" \
  -d '{
    "public_key": "YOUR_PUBLIC_KEY",
    "endpoint": "node1.example.com:8090",
    "type": "validator",
    "capabilities": ["validation", "storage"],
    "version": "2.0.0"
  }'
```

### Using Go Client

Create a simple client:

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

func main() {
    // Extract pattern
    req := map[string]interface{}{
        "text":     "AI is transforming the world",
        "strategy": "hybrid",
        "category": "nlp",
    }

    jsonData, _ := json.Marshal(req)
    resp, err := http.Post(
        "http://localhost:8090/api/aevovop/patterns/extract",
        "application/json",
        bytes.NewBuffer(jsonData),
    )

    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    fmt.Printf("Extracted %d patterns\n", len(result["patterns"].([]interface{})))
}
```

### Using Python Client

```python
import requests

# Extract pattern
response = requests.post(
    'http://localhost:8090/api/aevovop/patterns/extract',
    json={
        'text': 'AI is transforming the world',
        'strategy': 'hybrid',
        'category': 'nlp'
    }
)

patterns = response.json()
print(f"Extracted {patterns['count']} patterns")
```

---

## Common Use Cases

### Use Case 1: AI Pattern Extraction Pipeline

```go
// 1. Extract patterns from text
extractor := pattern.NewExtractor(app)
patterns, _ := extractor.Extract(ctx, &pattern.ExtractionRequest{
    Text:     rawText,
    Strategy: "hybrid",
    Category: "nlp",
})

// 2. Validate patterns
validator := pattern.NewValidator(app)
for _, p := range patterns.Patterns {
    valid, _ := validator.Validate(ctx, p)
    if valid.Valid {
        // 3. Store pattern
        storage.SavePattern(ctx, p)
    }
}

// 4. Compile into model
compiler := inference.NewCompiler(app)
model, _ := compiler.Compile(ctx, validPatterns)
```

### Use Case 2: Distributed Storage Upload

```go
// 1. Create chunk manager
orchestrator := storage.NewOrchestrator(app)
manager := storage.NewChunkManager(app, orchestrator)

// 2. Configure storage
config := &storage.StorageConfig{
    MinRedundancy: 3,              // Store on 3 providers
    Encryption:    true,           // Enable encryption
    Compression:   "gzip",         // Compress data
    Providers:     []string{"s3", "ipfs"},
}

// 3. Upload chunk
file, _ := os.Open("data.bin")
defer file.Close()

chunkInfo, _ := manager.CreateChunk(ctx, file, "user_data", config)
fmt.Printf("Uploaded to %d locations\n", len(chunkInfo.Locations))

// 4. Verify integrity
report, _ := orchestrator.VerifyIntegrity(ctx, chunkInfo.ID, chunkInfo.Hash)
if report.AllValid {
    fmt.Println("All locations verified")
}
```

### Use Case 3: Consensus Validation

```go
// 1. Initialize consensus engine
engine := consensus.NewEngine(app, consensus.DefaultConfig())

// 2. Initiate consensus round
round, _ := engine.Initiate(ctx, &consensus.InitiateRequest{
    Type:      consensus.ConsensusTypePatternValidation,
    Subject:   patternID,
    SubjectData: patternData,
    Threshold: 0.66,  // 2/3 majority
    Timeout:   300,   // 5 minutes
})

// 3. Wait for votes (validators submit votes independently)
// Validators call: engine.SubmitVote(ctx, vote, validatorID)

// 4. Get result
result, _ := engine.GetRound(ctx, round.ID)
if result.Status == consensus.RoundStatusCompleted {
    if result.Result.Decision == consensus.VoteApprove {
        fmt.Println("Pattern validated by consensus!")
    }
}
```

### Use Case 4: Reward Distribution

```go
// 1. Calculate reward
calculator := rewards.NewCalculator(app, config)
response, _ := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
    NodeID: nodeID,
    Type:   rewards.RewardTypeValidation,
    Metadata: map[string]interface{}{
        "quality":    "high",
        "difficulty": 0.8,
    },
})

// 2. Store reward
if response.Eligible {
    calculator.StoreReward(ctx, response.Reward)
}

// 3. Distribute rewards (automated or manual)
distributor := rewards.NewDistributor(app, calculator, walletMgr, txMgr)
distResp, _ := distributor.AutoDistribute(ctx)

fmt.Printf("Distributed %f AEV to %d nodes\n",
    distResp.TotalAmount,
    distResp.SuccessfulRewards,
)
```

### Use Case 5: Analytics Dashboard

```go
// 1. Get comprehensive dashboard
collector := analytics.NewCollector(app, config)
dashboard, _ := collector.GetDashboardData(ctx)

fmt.Printf("System Metrics:\n")
fmt.Printf("  Total Requests: %d\n", dashboard.System.TotalRequests)
fmt.Printf("  Active Nodes: %d\n", dashboard.System.ActiveNodes)
fmt.Printf("  Network Health: %.1f%%\n", dashboard.Network.NetworkHealth)

// 2. Query time-series data
queryEngine := analytics.NewQueryEngine(app, collector)
trends, _ := queryEngine.QuerySystemTrends(ctx, startTime, endTime, "1h")

// 3. Compare node performance
comparison, _ := queryEngine.QueryComparison(ctx,
    "average_latency",
    analytics.CategoryNode,
    []string{"node1", "node2", "node3"},
    startTime,
    endTime,
)
```

---

## Best Practices

### 1. Error Handling

Always handle errors properly:

```go
// Bad
result, _ := engine.Execute(ctx, req)

// Good
result, err := engine.Execute(ctx, req)
if err != nil {
    log.Printf("Inference failed: %v", err)
    return fmt.Errorf("execution failed: %w", err)
}
```

### 2. Context Usage

Use context for cancellation and timeouts:

```go
// Set timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// Use context
result, err := engine.Execute(ctx, req)
```

### 3. Resource Cleanup

Always clean up resources:

```go
file, err := os.Open("data.bin")
if err != nil {
    return err
}
defer file.Close()  // Ensure cleanup

data, err := io.ReadAll(file)
// ... use data
```

### 4. Configuration Management

Use environment-specific configs:

```go
func loadConfig() *Config {
    env := os.Getenv("AEVOVOP_ENV")

    var configFile string
    switch env {
    case "production":
        configFile = "config.prod.json"
    case "staging":
        configFile = "config.staging.json"
    default:
        configFile = "config.dev.json"
    }

    // Load and parse config
    data, _ := os.ReadFile(configFile)
    var config Config
    json.Unmarshal(data, &config)
    return &config
}
```

### 5. Testing

Write comprehensive tests:

```go
func TestPatternExtraction(t *testing.T) {
    app := setupTestApp(t)
    defer app.Cleanup()

    extractor := pattern.NewExtractor(app)

    req := &pattern.ExtractionRequest{
        Text:     "Test text",
        Strategy: "keyword",
        Category: "nlp",
    }

    resp, err := extractor.Extract(context.Background(), req)

    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.Greater(t, resp.Count, 0)
}
```

---

## Next Steps

### 1. Explore Documentation

- [API Reference](API_REFERENCE.md) - Complete API documentation
- [Storage System](STORAGE_SYSTEM.md) - Distributed storage details
- [Consensus & Network](CONSENSUS_NETWORK.md) - Consensus protocol
- [Rewards & WaterChain](REWARDS_WATERCHAIN.md) - AevCoin system (WaterChain integration pending)
- [Analytics System](ANALYTICS_SYSTEM.md) - Metrics and monitoring

### 2. Build Your Application

Start building on top of AevovOP:
- Create custom patterns
- Develop inference models
- Integrate storage
- Implement rewards
- Build analytics

### 3. Join the Community

- GitHub: https://github.com/aevov/aevovop
- Discord: https://discord.gg/aevovop
- Twitter: @aevovop
- Email: dev@aevovop.com

### 4. Contribute

We welcome contributions!
- Fork the repository
- Create a feature branch
- Write tests
- Submit a pull request

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

---

## Troubleshooting

### Common Issues

**Port already in use:**
```bash
# Find process using port
sudo lsof -i :8090

# Kill process
kill -9 <PID>
```

**Module not found:**
```bash
# Clean and reinstall
go clean -modcache
go mod download
```

**Database locked:**
```bash
# Stop all instances
pkill aevovop

# Remove lock file
rm pb_data/data.db-wal
```

### Getting Help

- Check [FAQ](docs/FAQ.md)
- Search [Issues](https://github.com/aevov/aevovop/issues)
- Ask on [Discord](https://discord.gg/aevovop)
- Email support@aevovop.com

---

**Happy coding with AevovOP!** 🚀
