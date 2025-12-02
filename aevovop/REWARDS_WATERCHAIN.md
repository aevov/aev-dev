# AevovOP Rewards & WaterChain System Documentation

## Phase 4: Rewards & WaterChain - Complete Implementation

**Note**: WaterChain integration is pending. Current implementation provides the reward infrastructure that will be integrated with WaterChain.

**Status**: ✅ Fully Implemented
**Version**: 2.0.0
**Date**: November 20, 2025

---

## 📊 Overview

The AevovOP Rewards & WaterChain System provides a comprehensive cryptocurrency-based reward mechanism for incentivizing network participants. AevCoin (AEV) is the native cryptocurrency used to reward nodes for validation, storage, inference, and other contributions. Full WaterChain integration is pending.

### Key Features

- **AevCoin Cryptocurrency**: Native token for the AevovOP ecosystem
- **Multi-Factor Rewards**: Reputation, quality, difficulty, urgency-based calculations
- **Wallet Management**: Secure AevCoin wallets with balance tracking
- **Transaction System**: Complete transaction lifecycle with fees
- **Staking Mechanism**: Lock AevCoin for reputation boost and bonuses
- **Slashing Protection**: Penalize malicious actors
- **Auto-Distribution**: Automated reward distribution

---

## 🏗️ Architecture

```
┌────────────────────────────────────────────────────────────┐
│             Rewards & WaterChain Layer                     │
│                                                            │
│  ┌──────────────────────────────────────────────────┐     │
│  │           Reward Calculator                      │     │
│  │  • Multi-factor reward computation               │     │
│  │  • Reputation-based multipliers                  │     │
│  │  • Quality & difficulty bonuses                  │     │
│  │  • Eligibility & cooldown checks                 │     │
│  └──────────────────────────────────────────────────┘     │
│                         ↕                                  │
│  ┌──────────────────────────────────────────────────┐     │
│  │           Distributor                            │     │
│  │  • Batch reward distribution                     │     │
│  │  • Auto-distribution scheduling                  │     │
│  │  • Transaction creation & confirmation           │     │
│  └──────────────────────────────────────────────────┘     │
│                         ↕                                  │
│  ┌──────────────┬──────────────┬────────────────────┐    │
│  │              │              │                    │    │
│  │ Wallet Mgr   │    TX Mgr    │  Staking Manager   │    │
│  │              │              │                    │    │
│  └──────────────┴──────────────┴────────────────────┘    │
└────────────────────────────────────────────────────────────┘
```

---

## 💰 AevCoin (AEV) Overview

### Token Economics

- **Symbol**: AEV
- **Name**: AevCoin
- **Decimals**: 8
- **Initial Supply**: Determined by reward distribution
- **Supply Model**: Inflationary (rewards-based)

### Use Cases

- **Validator Rewards**: Earn AEV for consensus validation
- **Storage Rewards**: Earn AEV for providing storage
- **Inference Rewards**: Earn AEV for running inference
- **Pattern Rewards**: Earn AEV for submitting quality patterns
- **Staking**: Lock AEV to boost reputation and earn bonuses
- **Transfers**: Send AEV between wallets

---

## 🎁 Reward System

### Reward Types

| Type | Base Reward | Description |
|------|-------------|-------------|
| Validation | 10 AEV | Participating in consensus validation |
| Pattern Submission | 5 AEV | Submitting AI patterns |
| Storage Provision | 2 AEV | Providing storage capacity |
| Inference Execution | 1 AEV | Running inference requests |
| Uptime | 0.5 AEV | Maintaining high uptime (99%+) |
| Referral | 20 AEV | Referring new nodes |
| Bonus | Variable | Special bonuses |

### Reward Calculation Formula

```
Final Reward = Base Reward × Reputation Multiplier × Quality Multiplier
               × Difficulty Multiplier × Urgency Multiplier + Stake Bonus
```

### Multiplier Factors

**Reputation Multipliers:**
- **0-39 reputation**: 0.5× (50% penalty)
- **40-79 reputation**: 1.0× (normal)
- **80-100 reputation**: 1.5× (50% bonus)

**Quality Multipliers:**
- **Low quality**: 0.7×
- **Medium quality**: 1.0×
- **High quality**: 1.3×

**Difficulty Multipliers:**
- Based on task difficulty (0-1 scale)
- Up to 50% bonus for difficult tasks

**Urgency Multipliers:**
- Urgent tasks: 1.2×
- Normal tasks: 1.0×

**Stake Bonus:**
- Up to 20% bonus based on staked amount
- Calculated as: (staked_amount / 1000) × 10%
- Capped at 20%

### Eligibility Requirements

1. **Minimum Reputation**: 30.0
2. **Node Status**: Not suspended or quarantined
3. **Cooldown Periods**:
   - Validation: No cooldown
   - Pattern Submission: 1 hour
   - Storage Provision: 1 day
   - Inference: No cooldown
   - Uptime: 1 day

---

## 💳 Wallet System

### Wallet Structure

```go
type Wallet struct {
    ID             string    // Unique wallet ID
    Address        string    // AEV address (e.g., "AEVabcd...")
    NodeID         string    // Associated node (optional)
    Balance        float64   // Total balance
    LockedBalance  float64   // Locked balance
    StakedBalance  float64   // Staked balance
    Currency       string    // "AEV"
    PublicKey      string    // Public key
    CreatedAt      time.Time
    LastActivityAt time.Time
}
```

### Available Balance

```
Available Balance = Balance - Locked Balance
```

### Address Generation

Wallet addresses are generated using SHA-256 hash of the public key:

```
Address = "AEV" + first_40_chars(SHA256(public_key))
```

---

## 💸 Transaction System

### Transaction Types

| Type | Description | Fee |
|------|-------------|-----|
| Reward | Reward distribution | 0% |
| Transfer | User-to-user transfer | 1% (min 0.1 AEV) |
| Stake | Locking for staking | 0% |
| Unstake | Unlocking stake | 0% (+ early penalty) |
| Penalty | Deducting for violations | 0% |
| Bonus | Special bonuses | 0% |

### Transaction Status

- **Pending**: Created but not confirmed
- **Confirmed**: Successfully executed
- **Failed**: Execution failed
- **Cancelled**: Cancelled by user

### Transaction Lifecycle

```
1. Create Transaction
   ↓
2. Validate (check balance, etc.)
   ↓
3. Execute (move funds)
   ↓
4. Confirm (update status)
   ↓
5. Record (store permanently)
```

### Transfer Fees

```
Fee = max(Amount × 0.01, 0.1 AEV)
```

**Examples:**
- Transfer 100 AEV → Fee = 1 AEV
- Transfer 5 AEV → Fee = 0.1 AEV (minimum)

---

## 🔒 Staking System

### Stake Parameters

- **Minimum Stake**: 100 AEV
- **Minimum Lock Period**: 7 days
- **Maximum Lock Period**: 365 days
- **Early Unstake Penalty**: 10%

### Staking Benefits

1. **Reputation Boost**: Higher reputation weighting in consensus
2. **Reward Bonus**: Up to 20% bonus on rewards
3. **Priority Selection**: Preferred for validation rounds
4. **Network Trust**: Demonstrates commitment

### Stake Lifecycle

```
Create Stake
   ↓
Lock Balance (amount locked in wallet)
   ↓
Update Staked Balance
   ↓
[Wait for lock period]
   ↓
Unstake Request
   ↓
Check Lock Period
   ↓
Apply Penalty (if early)
   ↓
Unlock Balance
   ↓
Return AEV to wallet
```

### Slashing Mechanism

Malicious behavior can result in stake slashing:

- **Maximum Slash**: 50% of stake
- **Slash Conditions**:
  - Byzantine behavior in consensus
  - Data corruption
  - Prolonged downtime
  - Fraud attempts

---

## 📡 API Endpoints

### Reward Endpoints

#### Calculate Reward

```bash
POST /api/aevovop/rewards/calculate

curl -X POST http://localhost:8090/api/aevovop/rewards/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": "node_abc123",
    "type": "validation",
    "metadata": {
      "quality": "high",
      "difficulty": 0.8,
      "urgent": false
    }
  }'
```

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
      "difficulty": 1.4,
      "urgency": 1.0,
      "stake_bonus": 0.15
    },
    "multiplier": 2.73,
    "base_amount": 10.0,
    "bonus_amount": 2.925,
    "calculated_at": "2025-11-20T08:00:00Z"
  }
}
```

#### Distribute Rewards

```bash
POST /api/aevovop/rewards/distribute

curl -X POST http://localhost:8090/api/aevovop/rewards/distribute \
  -H "Content-Type: application/json" \
  -d '{
    "reward_ids": ["reward_xyz789", "reward_abc456"]
  }'
```

**Response**:
```json
{
  "batch_id": "batch_def321",
  "total_amount": 35.5,
  "total_rewards": 2,
  "successful_rewards": 2,
  "failed_rewards": 0,
  "transactions": [
    {
      "id": "tx_aaa111",
      "type": "reward",
      "to": "AEVabcd1234...",
      "amount": 19.5,
      "status": "confirmed"
    }
  ]
}
```

#### Auto-Distribute Rewards

```bash
POST /api/aevovop/rewards/distribute/auto

curl -X POST http://localhost:8090/api/aevovop/rewards/distribute/auto
```

#### Get Reward History

```bash
GET /api/aevovop/rewards/history/:nodeID?period=month

curl http://localhost:8090/api/aevovop/rewards/history/node_abc123?period=month
```

**Response**:
```json
{
  "node_id": "node_abc123",
  "total_rewards": 250.5,
  "reward_count": 42,
  "last_reward": {
    "id": "reward_xyz789",
    "type": "validation",
    "amount": 19.5,
    "calculated_at": "2025-11-20T08:00:00Z",
    "distributed_at": "2025-11-20T08:05:00Z"
  },
  "rewards_by_type": {
    "validation": 150.0,
    "pattern_submission": 75.5,
    "storage_provision": 25.0
  },
  "period": "month",
  "start_date": "2025-10-20T00:00:00Z",
  "end_date": "2025-11-20T00:00:00Z"
}
```

### Wallet Endpoints

#### Create Wallet

```bash
POST /api/aevovop/wallets/create

curl -X POST http://localhost:8090/api/aevovop/wallets/create \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": "node_abc123",
    "public_key": "-----BEGIN PUBLIC KEY-----..."
  }'
```

**Response**:
```json
{
  "id": "wallet_ghi789",
  "address": "AEVabcd1234567890abcdef1234567890abcdef12",
  "node_id": "node_abc123",
  "balance": 0.0,
  "locked_balance": 0.0,
  "staked_balance": 0.0,
  "currency": "AEV",
  "created_at": "2025-11-20T08:00:00Z"
}
```

#### Get Balance

```bash
GET /api/aevovop/wallets/:address/balance

curl http://localhost:8090/api/aevovop/wallets/AEVabcd.../balance
```

**Response**:
```json
{
  "address": "AEVabcd1234567890abcdef1234567890abcdef12",
  "balance": 500.0,
  "locked_balance": 100.0,
  "staked_balance": 200.0,
  "available_balance": 400.0,
  "currency": "AEV",
  "last_updated": "2025-11-20T08:00:00Z"
}
```

#### Transfer AevCoin

```bash
POST /api/aevovop/wallets/transfer

curl -X POST http://localhost:8090/api/aevovop/wallets/transfer \
  -H "Content-Type: application/json" \
  -d '{
    "from": "AEVabcd...",
    "to": "AEVefgh...",
    "amount": 50.0,
    "metadata": {
      "note": "Payment for services"
    }
  }'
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
  "status": "confirmed",
  "hash": "abc123def456...",
  "created_at": "2025-11-20T08:00:00Z",
  "confirmed_at": "2025-11-20T08:00:05Z"
}
```

#### Get Transaction History

```bash
GET /api/aevovop/wallets/:address/transactions?limit=50&offset=0

curl http://localhost:8090/api/aevovop/wallets/AEVabcd.../transactions
```

**Response**:
```json
{
  "transactions": [
    {
      "id": "tx_123",
      "type": "reward",
      "to": "AEVabcd...",
      "amount": 19.5,
      "status": "confirmed",
      "created_at": "2025-11-20T08:00:00Z"
    },
    {
      "id": "tx_456",
      "type": "transfer",
      "from": "AEVabcd...",
      "to": "AEVefgh...",
      "amount": 50.0,
      "fee": 0.5,
      "status": "confirmed",
      "created_at": "2025-11-19T15:00:00Z"
    }
  ],
  "limit": 50,
  "offset": 0
}
```

### Transaction Endpoints

#### Get Transaction

```bash
GET /api/aevovop/transactions/:id

curl http://localhost:8090/api/aevovop/transactions/tx_123
```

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
  "confirmed_at": "2025-11-20T08:00:05Z",
  "metadata": {
    "batch_id": "batch_def321",
    "reward_id": "reward_xyz789",
    "reward_type": "validation"
  }
}
```

### Staking Endpoints

#### Create Stake

```bash
POST /api/aevovop/stakes/create

curl -X POST http://localhost:8090/api/aevovop/stakes/create \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": "node_abc123",
    "wallet_address": "AEVabcd...",
    "amount": 500.0,
    "lock_days": 30
  }'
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

#### Unstake

```bash
POST /api/aevovop/stakes/unstake

curl -X POST http://localhost:8090/api/aevovop/stakes/unstake \
  -H "Content-Type: application/json" \
  -d '{
    "stake_id": "stake_jkl012",
    "node_id": "node_abc123"
  }'
```

**Response**:
```json
{
  "id": "tx_unstake789",
  "type": "unstake",
  "from": "AEVabcd...",
  "to": "AEVabcd...",
  "amount": 450.0,
  "status": "confirmed",
  "metadata": {
    "stake_id": "stake_jkl012",
    "penalty": 50.0,
    "early_unstake": true
  }
}
```

#### Get Stakes

```bash
GET /api/aevovop/stakes/node/:nodeID?include_unstaked=false

curl http://localhost:8090/api/aevovop/stakes/node/node_abc123
```

**Response**:
```json
{
  "stakes": [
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
  ],
  "total_staked": 500.0
}
```

#### Get Stake

```bash
GET /api/aevovop/stakes/:id

curl http://localhost:8090/api/aevovop/stakes/stake_jkl012
```

#### Slash Stake

```bash
POST /api/aevovop/stakes/:id/slash

curl -X POST http://localhost:8090/api/aevovop/stakes/stake_jkl012/slash \
  -H "Content-Type: application/json" \
  -d '{
    "slash_percent": 0.25,
    "reason": "Byzantine behavior detected"
  }'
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

## 🎯 Configuration

### Reward Configuration

```go
config := &rewards.RewardConfig{
    BaseRewards: map[RewardType]float64{
        RewardTypeValidation:        10.0,
        RewardTypePatternSubmission: 5.0,
        RewardTypeStorageProvision:  2.0,
        RewardTypeInferenceExecution: 1.0,
        RewardTypeUptime:            0.5,
        RewardTypeReferral:          20.0,
    },
    ReputationMultipliers: map[string]float64{
        "0-39":   0.5,
        "40-79":  1.0,
        "80-100": 1.5,
    },
    QualityMultipliers: map[string]float64{
        "low":    0.7,
        "medium": 1.0,
        "high":   1.3,
    },
    MinimumStake:       100.0,
    MinimumReputation:  30.0,
    TransferFeePercent: 0.01,     // 1%
    MinimumTransferFee: 0.1,
    MinStakeLockDays:   7,
    MaxStakeLockDays:   365,
    EarlyUnstakePenalty: 0.1,     // 10%
    SlashingEnabled:     true,
    MaxSlashPercent:     0.5,     // 50%
}
```

---

## 📈 Economics & Incentives

### Earning Potential

**High-Reputation Validator Node:**
- Validation rewards: ~300 AEV/month
- Pattern submissions: ~100 AEV/month
- Storage provision: ~50 AEV/month
- Staking bonus: +20%
- **Total: ~540 AEV/month**

**Medium-Reputation Storage Node:**
- Storage provision: ~100 AEV/month
- Uptime rewards: ~15 AEV/month
- **Total: ~115 AEV/month**

**Low-Reputation New Node:**
- Validation rewards: ~75 AEV/month (with 0.5× penalty)
- **Total: ~75 AEV/month**

### Incentive Alignment

1. **High Uptime**: Earn consistent uptime rewards
2. **Quality Contributions**: Higher quality = higher rewards
3. **Staking**: Lock AEV for bonus rewards
4. **Reputation Building**: Higher reputation = higher multipliers
5. **Network Security**: Validators rewarded for consensus participation

---

## 🔧 Developer Guide

### Calculating a Reward

```go
calculator := rewards.NewCalculator(app, config)

req := &rewards.RewardCalculationRequest{
    NodeID: "node_abc123",
    Type:   rewards.RewardTypeValidation,
    Metadata: map[string]interface{}{
        "quality":    "high",
        "difficulty": 0.8,
        "urgent":     false,
    },
}

resp, err := calculator.Calculate(ctx, req)
if resp.Eligible && resp.Reward != nil {
    // Store reward
    calculator.StoreReward(ctx, resp.Reward)
}
```

### Creating a Wallet

```go
walletManager := rewards.NewWalletManager(app)

wallet, err := walletManager.CreateWallet(
    ctx,
    "node_abc123",
    publicKey,
)
```

### Transferring AevCoin

```go
transactionManager := rewards.NewTransactionManager(app, walletManager, config)

tx, err := transactionManager.CreateTransaction(
    ctx,
    rewards.TransactionTypeTransfer,
    "AEVfrom...",
    "AEVto...",
    50.0,
    metadata,
)

err = transactionManager.ConfirmTransaction(ctx, tx.ID)
```

### Creating a Stake

```go
stakingManager := rewards.NewStakingManager(app, walletManager, transactionManager, config)

stake, err := stakingManager.CreateStake(ctx, &rewards.StakeRequest{
    NodeID:        "node_abc123",
    WalletAddress: "AEVabcd...",
    Amount:        500.0,
    LockDays:      30,
})
```

### Distributing Rewards

```go
distributor := rewards.NewDistributor(app, calculator, walletManager, transactionManager)

// Auto-distribute all pending rewards
resp, err := distributor.AutoDistribute(ctx)
```

---

## 🛡️ Security Considerations

### Transaction Security

- **Hash Verification**: All transactions have SHA-256 hashes
- **Balance Checks**: Prevent insufficient balance transfers
- **Atomic Operations**: Transactions are atomic (all-or-nothing)
- **Fee Enforcement**: Fees deducted before transfer execution

### Wallet Security

- **Address Generation**: Derived from public key (SHA-256)
- **Balance Tracking**: Separate locked, staked, and available balances
- **Access Control**: Wallet operations require node verification

### Staking Security

- **Lock Periods**: Enforced minimum/maximum lock periods
- **Slashing Mechanism**: Penalize malicious behavior
- **Early Unstake Penalty**: Discourage premature unstaking

---

## 🔍 Troubleshooting

### Common Issues

#### Reward Not Eligible

**Problem**: Node doesn't receive reward

**Solutions**:
1. Check reputation score (minimum 30.0)
2. Verify node is not suspended
3. Check cooldown period
4. Ensure sufficient network contribution

#### Insufficient Balance

**Problem**: Transfer fails due to insufficient balance

**Solutions**:
1. Check available balance (balance - locked)
2. Account for transfer fees
3. Wait for pending rewards to distribute

#### Early Unstake Penalty

**Problem**: Lose 10% when unstaking early

**Solutions**:
1. Wait for lock period to expire
2. Accept penalty if urgently needed
3. Plan stakes carefully with lock periods

---

## 🎯 Next Steps

Phase 5 will add:

- **Frontend UI**: React-based dashboard for rewards and wallets
- **Mobile Wallet**: Native mobile app for AevCoin management
- **DEX Integration**: Decentralized exchange for AEV trading
- **WaterChain Integration**: Full integration with WaterChain distributed ledger
- **Smart Contracts**: Advanced programmable rewards

---

**Built with ❤️ for AevovOP Rewards & WaterChain System**
