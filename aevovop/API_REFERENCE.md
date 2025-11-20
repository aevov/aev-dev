# AevovOP Complete API Reference

**Version**: 2.0.0
**Base URL**: `http://localhost:8090/api/aevovop`
**Total Endpoints**: 52

---

## Table of Contents

1. [Authentication](#authentication)
2. [Pattern Endpoints](#pattern-endpoints) (4)
3. [Inference Endpoints](#inference-endpoints) (4)
4. [Model Endpoints](#model-endpoints) (4)
5. [Storage Endpoints](#storage-endpoints) (6)
6. [Consensus Endpoints](#consensus-endpoints) (3)
7. [Network Endpoints](#network-endpoints) (4)
8. [Rewards Endpoints](#rewards-endpoints) (4)
9. [Wallet Endpoints](#wallet-endpoints) (4)
10. [Transaction Endpoints](#transaction-endpoints) (1)
11. [Staking Endpoints](#staking-endpoints) (5)
12. [Analytics Endpoints](#analytics-endpoints) (11)
13. [System Endpoints](#system-endpoints) (2)

---

## Authentication

Most endpoints require authentication. Include authentication headers in requests:

```bash
-H "Authorization: Bearer YOUR_TOKEN"
```

For node-specific operations, include node ID:

```bash
-H "X-Node-ID: node_abc123"
-H "X-Validator-ID: node_abc123"
```

---

## Pattern Endpoints

### 1. Extract Patterns

Extract AI patterns from text using various strategies.

**Endpoint**: `POST /patterns/extract`

**Request Body**:
```json
{
  "text": "Your input text here...",
  "strategy": "hybrid",
  "category": "nlp",
  "options": {
    "min_confidence": 0.7
  }
}
```

**Strategies**: `keyword`, `semantic`, `structural`, `hybrid`

**Response**:
```json
{
  "patterns": [
    {
      "id": "pattern_abc123",
      "category": "nlp",
      "confidence": 0.95,
      "data": {...}
    }
  ],
  "count": 1,
  "strategy_used": "hybrid"
}
```

### 2. Validate Pattern

Validate a pattern against quality criteria.

**Endpoint**: `POST /patterns/validate`

**Request Body**:
```json
{
  "pattern_id": "pattern_abc123",
  "pattern_data": {...},
  "validation_rules": ["structure", "quality", "uniqueness"]
}
```

**Response**:
```json
{
  "valid": true,
  "score": 0.92,
  "checks": {
    "structure": true,
    "quality": true,
    "uniqueness": true
  }
}
```

### 3. Compress Pattern

Compress pattern data for efficient storage.

**Endpoint**: `POST /patterns/compress`

**Request Body**:
```json
{
  "pattern_id": "pattern_abc123",
  "pattern_data": {...},
  "compression": "gzip",
  "level": 6
}
```

**Response**:
```json
{
  "compressed_size": 1024,
  "original_size": 4096,
  "ratio": 0.25,
  "compressed_data": "base64_encoded_data..."
}
```

### 4. Search Patterns

Search for patterns by criteria.

**Endpoint**: `GET /patterns/search`

**Query Parameters**:
- `query` - Search query
- `category` - Pattern category
- `min_confidence` - Minimum confidence (0-1)
- `limit` - Result limit (default: 20)
- `offset` - Pagination offset

**Response**:
```json
{
  "patterns": [...],
  "total": 150,
  "limit": 20,
  "offset": 0
}
```

---

## Inference Endpoints

### 1. Execute Inference

Run AI inference on input data.

**Endpoint**: `POST /inference/execute`

**Request Body**:
```json
{
  "model_id": "model_v1_nlp",
  "query": "What is the meaning of life?",
  "context": {
    "user_id": "user123",
    "session_id": "session456"
  },
  "options": {
    "max_tokens": 500,
    "temperature": 0.7
  }
}
```

**Response**:
```json
{
  "session_id": "inference_xyz789",
  "response": "The meaning of life...",
  "reasoning_trace": [...],
  "confidence": 0.88,
  "tokens_used": 324,
  "latency_ms": 450
}
```

### 2. Stream Inference

Stream inference results in real-time (SSE).

**Endpoint**: `POST /inference/stream`

**Request Body**: Same as Execute Inference

**Response**: Server-Sent Events stream

```
data: {"type": "start", "session_id": "inference_xyz"}
data: {"type": "token", "content": "The"}
data: {"type": "token", "content": " meaning"}
data: {"type": "complete", "confidence": 0.88}
```

### 3. Get Inference Session

Retrieve details of an inference session.

**Endpoint**: `GET /inference/sessions/:id`

**Response**:
```json
{
  "id": "inference_xyz789",
  "model_id": "model_v1_nlp",
  "query": "What is the meaning of life?",
  "response": "The meaning of life...",
  "status": "completed",
  "created_at": "2025-11-20T08:00:00Z",
  "completed_at": "2025-11-20T08:00:05Z"
}
```

### 4. Get Reasoning Trace

Get detailed reasoning trace for explainability.

**Endpoint**: `GET /inference/sessions/:id/reasoning`

**Response**:
```json
{
  "session_id": "inference_xyz789",
  "reasoning_steps": [
    {
      "step": 1,
      "type": "pattern_match",
      "description": "Matched philosophical query pattern",
      "confidence": 0.95
    }
  ],
  "total_steps": 5
}
```

---

## Model Endpoints

### 1. Compile Model

Compile a new AI model from patterns.

**Endpoint**: `POST /models/compile`

**Request Body**:
```json
{
  "name": "nlp_model_v2",
  "patterns": ["pattern1", "pattern2"],
  "architecture": "transformer",
  "hyperparameters": {...}
}
```

### 2. Evolve Model

Evolve an existing model with new patterns.

**Endpoint**: `POST /models/evolve`

**Request Body**:
```json
{
  "model_id": "model_v1_nlp",
  "new_patterns": ["pattern3", "pattern4"],
  "evolution_strategy": "incremental"
}
```

### 3. Download Model

Download a compiled model.

**Endpoint**: `GET /models/:id/download`

**Response**: Binary model file

### 4. Get Model Metadata

Get model information and statistics.

**Endpoint**: `GET /models/:id/metadata`

**Response**:
```json
{
  "id": "model_v1_nlp",
  "name": "NLP Model v1",
  "version": "1.0.0",
  "patterns_count": 500,
  "size_bytes": 104857600,
  "accuracy": 0.92
}
```

---

## Storage Endpoints

### 1. Upload Chunk

Upload a data chunk to distributed storage.

**Endpoint**: `POST /storage/chunks/upload`

**Content-Type**: `multipart/form-data`

**Form Data**:
- `chunk` (file) - File to upload
- `type` - Chunk type (user_data, ai_model, pattern, etc.)
- `encryption` - Enable encryption (true/false)
- `compression` - Compression algorithm (gzip, zlib, none)
- `public` - Public access (true/false)

**Response**:
```json
{
  "chunk_id": "chunk_abc123",
  "size": 1048576,
  "hash": "sha256_hash...",
  "locations": [
    {
      "provider": "s3",
      "url": "s3://bucket/key",
      "uploaded_at": "2025-11-20T08:00:00Z"
    }
  ],
  "encrypted": true,
  "compressed": true
}
```

### 2. Download Chunk

Download a stored chunk.

**Endpoint**: `GET /storage/chunks/:id/download`

**Response**: Binary data stream

### 3. Verify Chunk Integrity

Verify chunk integrity across all locations.

**Endpoint**: `GET /storage/chunks/:id/verify`

**Response**:
```json
{
  "chunk_id": "chunk_abc123",
  "all_valid": true,
  "locations_checked": 3,
  "invalid_locations": [],
  "verified_at": "2025-11-20T08:00:00Z"
}
```

### 4. Sync Storage

Synchronize chunk across providers.

**Endpoint**: `POST /storage/sync`

**Request Body**:
```json
{
  "chunk_id": "chunk_abc123",
  "target_providers": ["s3", "ipfs"],
  "force": false
}
```

**Response**:
```json
{
  "chunk_id": "chunk_abc123",
  "synced_to": ["s3", "ipfs"],
  "failed": []
}
```

### 5. Get Storage Stats

Get storage statistics.

**Endpoint**: `GET /storage/stats`

**Response**:
```json
{
  "total_chunks": 15000,
  "total_size": 32212254720,
  "providers": {
    "s3": {
      "chunks": 15000,
      "size": 32212254720,
      "healthy": true
    }
  }
}
```

### 6. Storage Health Check

Check health of all storage providers.

**Endpoint**: `GET /storage/health`

**Response**:
```json
{
  "providers": {
    "s3": true,
    "ipfs": true
  },
  "timestamp": "2025-11-20T08:00:00Z"
}
```

---

## Consensus Endpoints

### 1. Initiate Consensus

Start a new consensus round.

**Endpoint**: `POST /consensus/initiate`

**Request Body**:
```json
{
  "type": "pattern_validation",
  "subject": "pattern_abc123",
  "subject_type": "pattern",
  "subject_data": {...},
  "threshold": 0.66,
  "timeout": 300
}
```

**Types**: `pattern_validation`, `chunk_integrity`, `node_reputation`, `model_approval`, `reward_distribution`

**Response**:
```json
{
  "id": "round_xyz789",
  "type": "pattern_validation",
  "subject": "pattern_abc123",
  "status": "active",
  "validators": ["node1", "node2", "node3"],
  "threshold": 0.66,
  "expires_at": "2025-11-20T08:05:00Z"
}
```

### 2. Submit Vote

Submit a validator vote for a consensus round.

**Endpoint**: `POST /consensus/vote`

**Headers**: `X-Validator-ID: node_abc123`

**Request Body**:
```json
{
  "round_id": "round_xyz789",
  "decision": "approve",
  "confidence": 0.95,
  "reasoning": "Pattern matches expected structure"
}
```

**Decisions**: `approve`, `reject`, `abstain`

**Response**:
```json
{
  "round_id": "round_xyz789",
  "validator_id": "node_abc123",
  "decision": "approve",
  "confidence": 0.95,
  "weight": 1.2,
  "timestamp": "2025-11-20T08:01:00Z"
}
```

### 3. Get Consensus Round

Get details of a consensus round.

**Endpoint**: `GET /consensus/rounds/:id`

**Response**:
```json
{
  "id": "round_xyz789",
  "status": "completed",
  "result": {
    "decision": "approve",
    "confidence": 0.92,
    "total_votes": 3,
    "approve_votes": 3,
    "reject_votes": 0,
    "achieved": true,
    "unanimous": true
  },
  "completed_at": "2025-11-20T08:02:00Z"
}
```

---

## Network Endpoints

### 1. Register Node

Register a new node in the network.

**Endpoint**: `POST /network/nodes/register`

**Request Body**:
```json
{
  "public_key": "-----BEGIN PUBLIC KEY-----...",
  "endpoint": "node1.example.com:8090",
  "type": "validator",
  "capabilities": ["validation", "storage", "inference"],
  "version": "2.0.0",
  "metadata": {
    "region": "us-east",
    "provider": "aws"
  }
}
```

**Node Types**: `validator`, `storage`, `inference`, `coordinator`, `hybrid`, `client`

**Capabilities**: `validation`, `storage`, `inference`, `pattern_extraction`, `model_training`, `relay`

**Response**:
```json
{
  "id": "node_abc123",
  "type": "validator",
  "endpoint": "node1.example.com:8090",
  "capabilities": ["validation", "storage", "inference"],
  "status": "online",
  "reputation": {
    "score": 50.0,
    "rank": 0,
    "total_validations": 0
  },
  "registered_at": "2025-11-20T08:00:00Z"
}
```

### 2. Node Heartbeat

Send node heartbeat to maintain online status.

**Endpoint**: `POST /network/nodes/heartbeat`

**Request Body**:
```json
{
  "node_id": "node_abc123",
  "status": "online",
  "statistics": {
    "total_requests": 1250,
    "successful_requests": 1200,
    "average_latency": 45,
    "uptime": 99.8
  }
}
```

**Response**:
```json
{
  "acknowledged": true,
  "commands": [],
  "config": {},
  "timestamp": "2025-11-20T08:00:00Z"
}
```

### 3. List Nodes

List all registered nodes with optional filtering.

**Endpoint**: `GET /network/nodes`

**Query Parameters**:
- `filter` - Filter expression (e.g., `status='online'`)
- `type` - Node type filter
- `limit` - Result limit
- `offset` - Pagination offset

**Response**:
```json
{
  "nodes": [
    {
      "id": "node_abc123",
      "type": "validator",
      "status": "online",
      "reputation": {"score": 85.5},
      "last_seen": "2025-11-20T08:00:00Z"
    }
  ],
  "total": 42
}
```

### 4. Get Network Health

Get overall network health statistics.

**Endpoint**: `GET /network/health`

**Response**:
```json
{
  "total_nodes": 42,
  "online_nodes": 40,
  "offline_nodes": 1,
  "suspended_nodes": 1,
  "average_reputation": 72.4,
  "network_uptime": 92.0,
  "last_updated": "2025-11-20T08:00:00Z"
}
```

---

## Rewards Endpoints

### 1. Calculate Reward

Calculate reward for a node contribution.

**Endpoint**: `POST /rewards/calculate`

**Request Body**:
```json
{
  "node_id": "node_abc123",
  "type": "validation",
  "metadata": {
    "quality": "high",
    "difficulty": 0.8,
    "urgent": false
  }
}
```

**Reward Types**: `validation`, `pattern_submission`, `storage_provision`, `inference_execution`, `uptime`, `referral`, `bonus`

**Response**:
```json
{
  "eligible": true,
  "reward": {
    "id": "reward_xyz789",
    "node_id": "node_abc123",
    "type": "validation",
    "amount": 19.5,
    "currency": "AEV",
    "factors": {
      "reputation": 1.5,
      "quality": 1.3,
      "stake_bonus": 0.15
    },
    "calculated_at": "2025-11-20T08:00:00Z"
  }
}
```

### 2. Distribute Rewards

Distribute calculated rewards to nodes.

**Endpoint**: `POST /rewards/distribute`

**Request Body**:
```json
{
  "reward_ids": ["reward1", "reward2"],
  "node_ids": ["node1", "node2"],
  "batch_id": "batch_abc123"
}
```

**Response**:
```json
{
  "batch_id": "batch_abc123",
  "total_amount": 35.5,
  "total_rewards": 2,
  "successful_rewards": 2,
  "failed_rewards": 0,
  "transactions": [...]
}
```

### 3. Auto-Distribute Rewards

Automatically distribute all pending rewards.

**Endpoint**: `POST /rewards/distribute/auto`

**Response**: Same as Distribute Rewards

### 4. Get Reward History

Get reward history for a node.

**Endpoint**: `GET /rewards/history/:nodeID`

**Query Parameters**:
- `period` - Time period (day, week, month, year)

**Response**:
```json
{
  "node_id": "node_abc123",
  "total_rewards": 550.0,
  "reward_count": 42,
  "rewards_by_type": {
    "validation": 300.0,
    "pattern_submission": 150.0,
    "storage_provision": 100.0
  },
  "period": "month"
}
```

---

## Wallet Endpoints

### 1. Create Wallet

Create a new AevCoin wallet.

**Endpoint**: `POST /wallets/create`

**Request Body**:
```json
{
  "node_id": "node_abc123",
  "public_key": "-----BEGIN PUBLIC KEY-----..."
}
```

**Response**:
```json
{
  "id": "wallet_ghi789",
  "address": "AEVabcd1234567890abcdef1234567890abcdef12",
  "node_id": "node_abc123",
  "balance": 0.0,
  "currency": "AEV",
  "created_at": "2025-11-20T08:00:00Z"
}
```

### 2. Get Balance

Get wallet balance.

**Endpoint**: `GET /wallets/:address/balance`

**Response**:
```json
{
  "address": "AEVabcd...",
  "balance": 500.0,
  "locked_balance": 100.0,
  "staked_balance": 200.0,
  "available_balance": 400.0,
  "currency": "AEV"
}
```

### 3. Transfer AevCoin

Transfer AevCoin between wallets.

**Endpoint**: `POST /wallets/transfer`

**Request Body**:
```json
{
  "from": "AEVabcd...",
  "to": "AEVefgh...",
  "amount": 50.0,
  "metadata": {
    "note": "Payment for services"
  }
}
```

**Response**:
```json
{
  "id": "tx_transfer123",
  "type": "transfer",
  "from": "AEVabcd...",
  "to": "AEVefgh...",
  "amount": 50.0,
  "fee": 0.5,
  "status": "confirmed"
}
```

### 4. Get Transaction History

Get transaction history for a wallet.

**Endpoint**: `GET /wallets/:address/transactions`

**Query Parameters**:
- `limit` - Result limit (default: 50)
- `offset` - Pagination offset

**Response**:
```json
{
  "transactions": [...],
  "limit": 50,
  "offset": 0
}
```

---

## Transaction Endpoints

### 1. Get Transaction

Get transaction details by ID.

**Endpoint**: `GET /transactions/:id`

**Response**:
```json
{
  "id": "tx_123",
  "type": "reward",
  "to": "AEVabcd...",
  "amount": 19.5,
  "currency": "AEV",
  "status": "confirmed",
  "hash": "abc123def456...",
  "fee": 0.0,
  "created_at": "2025-11-20T08:00:00Z",
  "confirmed_at": "2025-11-20T08:00:05Z"
}
```

---

## Staking Endpoints

### 1. Create Stake

Create a new stake.

**Endpoint**: `POST /stakes/create`

**Request Body**:
```json
{
  "node_id": "node_abc123",
  "wallet_address": "AEVabcd...",
  "amount": 500.0,
  "lock_days": 30
}
```

**Response**:
```json
{
  "id": "stake_jkl012",
  "node_id": "node_abc123",
  "wallet_address": "AEVabcd...",
  "amount": 500.0,
  "currency": "AEV",
  "locked_until": "2025-12-20T08:00:00Z",
  "started_at": "2025-11-20T08:00:00Z",
  "slashed": false
}
```

### 2. Unstake

Remove a stake (with potential penalty).

**Endpoint**: `POST /stakes/unstake`

**Request Body**:
```json
{
  "stake_id": "stake_jkl012",
  "node_id": "node_abc123"
}
```

**Response**:
```json
{
  "id": "tx_unstake789",
  "type": "unstake",
  "amount": 450.0,
  "status": "confirmed",
  "metadata": {
    "penalty": 50.0,
    "early_unstake": true
  }
}
```

### 3. Get Stake

Get stake details.

**Endpoint**: `GET /stakes/:id`

**Response**:
```json
{
  "id": "stake_jkl012",
  "node_id": "node_abc123",
  "amount": 500.0,
  "locked_until": "2025-12-20T08:00:00Z",
  "slashed": false
}
```

### 4. Get Node Stakes

Get all stakes for a node.

**Endpoint**: `GET /stakes/node/:nodeID`

**Query Parameters**:
- `include_unstaked` - Include unstaked positions (default: false)

**Response**:
```json
{
  "stakes": [...],
  "total_staked": 500.0
}
```

### 5. Slash Stake

Slash a stake for violations.

**Endpoint**: `POST /stakes/:id/slash`

**Request Body**:
```json
{
  "slash_percent": 0.25,
  "reason": "Byzantine behavior detected"
}
```

**Response**:
```json
{
  "message": "Stake slashed successfully",
  "stake_id": "stake_jkl012",
  "slash_percent": 0.25
}
```

---

## Analytics Endpoints

### 1. Get Metrics

Get current metrics by category.

**Endpoint**: `GET /analytics/metrics`

**Query Parameters**:
- `category` - Metric category (system, consensus, storage, reward, network, inference, pattern)

### 2. Get Dashboard

Get comprehensive dashboard data.

**Endpoint**: `GET /analytics/dashboard`

### 3. Query Metrics

Execute custom analytics query.

**Endpoint**: `POST /analytics/query`

**Request Body**:
```json
{
  "metric": "request_latency",
  "category": "system",
  "start_time": "2025-11-20T00:00:00Z",
  "end_time": "2025-11-20T23:59:59Z",
  "interval": "1h",
  "aggregation": "avg"
}
```

### 4. Get Node Metrics

Get metrics for specific node.

**Endpoint**: `GET /analytics/nodes/:nodeID/metrics`

### 5. Get Node Performance

Get performance trends for node.

**Endpoint**: `GET /analytics/nodes/:nodeID/performance`

**Query Parameters**:
- `period` - Time period (1h, 6h, 12h, 24h, 7d, 30d)
- `interval` - Data interval (1m, 5m, 1h, 6h, 1d)

### 6. Get System Trends

Get system-wide trends.

**Endpoint**: `GET /analytics/trends`

### 7. Get Top Performers

Get top performing nodes.

**Endpoint**: `GET /analytics/top-performers`

**Query Parameters**:
- `metric` - Metric to rank by (default: reputation_score)
- `limit` - Number of results (default: 10)

### 8. Compare Metrics

Compare metrics across entities.

**Endpoint**: `POST /analytics/compare`

**Request Body**:
```json
{
  "metric": "average_latency",
  "category": "node",
  "entities": ["node1", "node2", "node3"]
}
```

### 9. Get Time Series

Get time-series data.

**Endpoint**: `GET /analytics/time-series`

**Query Parameters**:
- `metric` - Metric name
- `interval` - Time interval
- `period` - Time period

### 10. Record Metric

Manually record a metric.

**Endpoint**: `POST /analytics/record`

**Request Body**:
```json
{
  "name": "custom_metric",
  "type": "gauge",
  "category": "system",
  "value": 123.45,
  "unit": "ms",
  "labels": {...}
}
```

### 11. Analytics Health

Check analytics system health.

**Endpoint**: `GET /analytics/health`

---

## System Endpoints

### 1. Health Check

Get system health status.

**Endpoint**: `GET /api/health`

**Response**:
```json
{
  "status": "healthy",
  "version": "2.0.0",
  "name": "AevovOP - Aevov Optimized Platform"
}
```

### 2. API Documentation

Get API documentation (this document).

**Endpoint**: `GET /api/docs`

---

## Error Responses

All endpoints return consistent error responses:

```json
{
  "code": 400,
  "message": "Bad Request",
  "data": {
    "error": "Invalid parameter",
    "details": "..."
  }
}
```

**Common Status Codes**:
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `500` - Internal Server Error
- `501` - Not Implemented

---

## Rate Limiting

API endpoints are rate-limited:
- **Public endpoints**: 100 requests/minute
- **Authenticated endpoints**: 1000 requests/minute
- **Node endpoints**: 10000 requests/minute

Rate limit headers:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1637337600
```

---

## Webhooks

Configure webhooks for event notifications:

**Events**:
- `consensus.completed`
- `node.registered`
- `reward.distributed`
- `transaction.confirmed`
- `stake.created`
- `stake.slashed`

---

**For detailed documentation on specific systems, see:**
- [Storage System](STORAGE_SYSTEM.md)
- [Consensus & Network](CONSENSUS_NETWORK.md)
- [Rewards & Blockchain](REWARDS_BLOCKCHAIN.md)
- [Analytics System](ANALYTICS_SYSTEM.md)
