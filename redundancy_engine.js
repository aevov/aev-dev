/**
 * Redundancy Engine - RAID-like redundancy and self-healing
 * Ensures data durability through erasure coding and replication
 */

class RedundancyEngine {
  constructor(config = {}) {
    this.config = {
      redundancyLevel: config.redundancyLevel || 3, // Number of replicas
      parityShards: config.parityShards || 2, // Parity shards for erasure coding
      dataShards: config.dataShards || 4, // Data shards for erasure coding
      healingInterval: config.healingInterval || 60000, // 1 minute
      minReplicas: config.minReplicas || 2,
      strategy: config.strategy || 'replication', // 'replication' or 'erasure'
      ...config
    };

    this.chunks = new Map(); // chunkId -> chunk replicas
    this.replicaLocations = new Map(); // chunkId -> [locations]
    this.failedNodes = new Set();
    this.healingQueue = [];
    
    this.statistics = {
      chunksStored: 0,
      replicasCreated: 0,
      replicasLost: 0,
      healingOperations: 0,
      dataRecovered: 0
    };

    console.log('🛡️ RedundancyEngine created');
  }

  /**
   * Initialize redundancy engine
   */
  async initialize(storage) {
    this.storage = storage;
    
    console.log('🚀 Initializing RedundancyEngine...');

    // Start self-healing process
    this.startSelfHealing();

    console.log(`✓ RedundancyEngine initialized (strategy: ${this.config.strategy})`);
    return true;
  }

  /**
   * Create redundant copies of chunk
   */
  async createRedundancy(chunkId, chunkData) {
    console.log(`🛡️ Creating redundancy for chunk ${chunkId.substr(0, 8)}...`);

    if (this.config.strategy === 'erasure') {
      return await this.createErasureCoding(chunkId, chunkData);
    } else {
      return await this.createReplication(chunkId, chunkData);
    }
  }

  /**
   * Create replicas through replication
   */
  async createReplication(chunkId, chunkData) {
    const replicas = [];

    for (let i = 0; i < this.config.redundancyLevel; i++) {
      const replicaId = `${chunkId}_replica_${i}`;
      
      // Create replica
      const replica = {
        id: replicaId,
        chunkId: chunkId,
        data: chunkData,
        index: i,
        created: Date.now(),
        location: null // Will be set when stored
      };

      replicas.push(replica);
      this.statistics.replicasCreated++;
    }

    // Store replica locations
    this.chunks.set(chunkId, replicas);
    
    console.log(`  ✓ Created ${replicas.length} replicas`);

    return replicas;
  }

  /**
   * Create shards using erasure coding
   */
  async createErasureCoding(chunkId, chunkData) {
    console.log(`  📊 Using erasure coding (${this.config.dataShards}+${this.config.parityShards})...`);

    const dataArray = new Uint8Array(chunkData);
    const shardSize = Math.ceil(dataArray.length / this.config.dataShards);
    const shards = [];

    // Create data shards
    for (let i = 0; i < this.config.dataShards; i++) {
      const start = i * shardSize;
      const end = Math.min(start + shardSize, dataArray.length);
      const shardData = dataArray.slice(start, end);

      shards.push({
        id: `${chunkId}_shard_${i}`,
        chunkId: chunkId,
        type: 'data',
        index: i,
        data: shardData,
        created: Date.now()
      });
    }

    // Create parity shards
    const parityShards = this.calculateParity(shards);
    shards.push(...parityShards);

    this.chunks.set(chunkId, shards);
    this.statistics.replicasCreated += shards.length;

    console.log(`  ✓ Created ${this.config.dataShards} data + ${this.config.parityShards} parity shards`);

    return shards;
  }

  /**
   * Calculate parity shards using XOR
   */
  calculateParity(dataShards) {
    const parityShards = [];
    const maxLength = Math.max(...dataShards.map(s => s.data.length));

    for (let p = 0; p < this.config.parityShards; p++) {
      const parityData = new Uint8Array(maxLength);

      // XOR all data shards
      for (const shard of dataShards) {
        for (let i = 0; i < shard.data.length; i++) {
          parityData[i] ^= shard.data[i];
        }
      }

      parityShards.push({
        id: `${dataShards[0].chunkId}_parity_${p}`,
        chunkId: dataShards[0].chunkId,
        type: 'parity',
        index: p,
        data: parityData,
        created: Date.now()
      });
    }

    return parityShards;
  }

  /**
   * Reconstruct chunk from available replicas/shards
   */
  async reconstructChunk(chunkId) {
    console.log(`🔧 Reconstructing chunk ${chunkId.substr(0, 8)}...`);

    const replicas = this.chunks.get(chunkId);
    if (!replicas || replicas.length === 0) {
      throw new Error(`No replicas found for chunk ${chunkId}`);
    }

    if (this.config.strategy === 'erasure') {
      return await this.reconstructFromErasureCoding(chunkId, replicas);
    } else {
      return await this.reconstructFromReplication(chunkId, replicas);
    }
  }

  /**
   * Reconstruct from replicas
   */
  async reconstructFromReplication(chunkId, replicas) {
    // Find first available replica
    for (const replica of replicas) {
      if (replica.data) {
        console.log(`  ✓ Using replica ${replica.index}`);
        return replica.data;
      }
    }

    throw new Error(`No valid replicas available for ${chunkId}`);
  }

  /**
   * Reconstruct from erasure coded shards
   */
  async reconstructFromErasureCoding(chunkId, shards) {
    const dataShards = shards.filter(s => s.type === 'data' && s.data);
    const parityShards = shards.filter(s => s.type === 'parity' && s.data);

    // Check if we have enough shards
    if (dataShards.length >= this.config.dataShards) {
      // All data shards available, simply concatenate
      console.log(`  ✓ All data shards available`);
      return this.concatenateShards(dataShards);
    }

    // Some data shards missing, use parity to reconstruct
    if (dataShards.length + parityShards.length >= this.config.dataShards) {
      console.log(`  🔧 Reconstructing from ${dataShards.length} data + ${parityShards.length} parity shards`);
      const reconstructed = await this.reconstructMissingShards(dataShards, parityShards);
      this.statistics.dataRecovered++;
      return this.concatenateShards(reconstructed);
    }

    throw new Error(`Insufficient shards to reconstruct ${chunkId}`);
  }

  /**
   * Reconstruct missing shards using parity
   */
  async reconstructMissingShards(dataShards, parityShards) {
    // Simplified reconstruction using XOR
    // In production, would use Reed-Solomon codes
    
    const allShards = [...dataShards];
    const maxLength = Math.max(...[...dataShards, ...parityShards].map(s => s.data.length));

    // Find missing indices
    const missingIndices = [];
    for (let i = 0; i < this.config.dataShards; i++) {
      if (!dataShards.find(s => s.index === i)) {
        missingIndices.push(i);
      }
    }

    // Reconstruct missing shards
    for (const missingIndex of missingIndices) {
      const reconstructedData = new Uint8Array(maxLength);

      // XOR all available shards with parity
      for (const shard of [...dataShards, ...parityShards.slice(0, 1)]) {
        for (let i = 0; i < shard.data.length; i++) {
          reconstructedData[i] ^= shard.data[i];
        }
      }

      allShards.push({
        index: missingIndex,
        data: reconstructedData,
        reconstructed: true
      });
    }

    return allShards.sort((a, b) => a.index - b.index);
  }

  /**
   * Concatenate data shards
   */
  concatenateShards(shards) {
    const totalSize = shards.reduce((sum, s) => sum + s.data.length, 0);
    const result = new Uint8Array(totalSize);
    
    let offset = 0;
    for (const shard of shards.sort((a, b) => a.index - b.index)) {
      result.set(shard.data, offset);
      offset += shard.data.length;
    }

    return result.buffer;
  }

  /**
   * Check chunk health
   */
  async checkChunkHealth(chunkId) {
    const replicas = this.chunks.get(chunkId);
    if (!replicas) {
      return { healthy: false, available: 0, required: this.config.minReplicas };
    }

    const available = replicas.filter(r => r.data && !this.isNodeFailed(r.location)).length;
    const healthy = available >= this.config.minReplicas;

    return {
      healthy,
      available,
      required: this.config.minReplicas,
      total: replicas.length
    };
  }

  /**
   * Heal chunk by creating missing replicas
   */
  async healChunk(chunkId) {
    console.log(`🩹 Healing chunk ${chunkId.substr(0, 8)}...`);

    const health = await this.checkChunkHealth(chunkId);
    
    if (health.healthy) {
      console.log(`  ✓ Chunk already healthy`);
      return;
    }

    try {
      // Reconstruct chunk data
      const chunkData = await this.reconstructChunk(chunkId);

      // Create missing replicas
      const needed = this.config.redundancyLevel - health.available;
      console.log(`  Creating ${needed} new replicas...`);

      const newReplicas = await this.createReplication(chunkId, chunkData);

      // Store new replicas
      // In production, would distribute to different nodes

      this.statistics.healingOperations++;
      console.log(`  ✓ Chunk healed successfully`);

    } catch (error) {
      console.error(`  ❌ Failed to heal chunk:`, error);
      throw error;
    }
  }

  /**
   * Mark node as failed
   */
  markNodeFailed(nodeId) {
    this.failedNodes.add(nodeId);
    console.log(`⚠️ Node ${nodeId} marked as failed`);

    // Queue chunks on failed node for healing
    this.queueHealingForNode(nodeId);
  }

  /**
   * Check if node is failed
   */
  isNodeFailed(nodeId) {
    return this.failedNodes.has(nodeId);
  }

  /**
   * Queue healing for all chunks on a node
   */
  queueHealingForNode(nodeId) {
    for (const [chunkId, replicas] of this.chunks.entries()) {
      const hasReplicaOnNode = replicas.some(r => r.location === nodeId);
      
      if (hasReplicaOnNode && !this.healingQueue.includes(chunkId)) {
        this.healingQueue.push(chunkId);
        this.statistics.replicasLost++;
      }
    }

    console.log(`  Queued ${this.healingQueue.length} chunks for healing`);
  }

  /**
   * Start self-healing process
   */
  startSelfHealing() {
    this.healingInterval = setInterval(async () => {
      await this.performSelfHealing();
    }, this.config.healingInterval);

    console.log(`  🩹 Self-healing started (interval: ${this.config.healingInterval}ms)`);
  }

  /**
   * Perform self-healing
   */
  async performSelfHealing() {
    if (this.healingQueue.length === 0) return;

    console.log(`🩹 Self-healing ${this.healingQueue.length} chunks...`);

    const toHeal = this.healingQueue.splice(0, 10); // Process 10 at a time

    for (const chunkId of toHeal) {
      try {
        await this.healChunk(chunkId);
      } catch (error) {
        console.error(`Failed to heal ${chunkId}:`, error);
        // Re-queue for later
        this.healingQueue.push(chunkId);
      }
    }
  }

  /**
   * Verify chunk integrity
   */
  async verifyChunkIntegrity(chunkId, expectedHash = null) {
    const replicas = this.chunks.get(chunkId);
    if (!replicas || replicas.length === 0) {
      return { valid: false, reason: 'No replicas found' };
    }

    // Compare all replicas
    const hashes = new Set();
    
    for (const replica of replicas) {
      if (!replica.data) continue;
      
      // Calculate hash
      const hash = await this.hashData(replica.data);
      hashes.add(hash);
    }

    if (hashes.size > 1) {
      return { valid: false, reason: 'Replicas have different hashes' };
    }

    if (expectedHash && !hashes.has(expectedHash)) {
      return { valid: false, reason: 'Hash mismatch' };
    }

    return { valid: true, hash: Array.from(hashes)[0] };
  }

  /**
   * Hash data for integrity check
   */
  async hashData(data) {
    // Simple hash - in production use SHA-256
    let hash = 0;
    const dataArray = new Uint8Array(data);
    
    for (let i = 0; i < dataArray.length; i++) {
      hash = ((hash << 5) - hash) + dataArray[i];
      hash = hash & hash;
    }
    
    return hash.toString(16);
  }

  /**
   * Get redundancy statistics
   */
  getStatistics() {
    return {
      ...this.statistics,
      chunksTracked: this.chunks.size,
      failedNodes: this.failedNodes.size,
      healingQueueSize: this.healingQueue.length,
      redundancyLevel: this.config.redundancyLevel,
      strategy: this.config.strategy
    };
  }

  /**
   * Shutdown
   */
  async shutdown() {
    console.log('🛑 Shutting down RedundancyEngine...');
    
    clearInterval(this.healingInterval);

    // Perform final healing if needed
    if (this.healingQueue.length > 0) {
      console.log(`  Healing ${this.healingQueue.length} chunks before shutdown...`);
      await this.performSelfHealing();
    }

    console.log('✓ RedundancyEngine shutdown complete');
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.RedundancyEngine = RedundancyEngine;
}

export default RedundancyEngine;
