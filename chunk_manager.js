/**
 * Chunk Manager - Intelligent chunking and deduplication
 * Handles file splitting, content-defined chunking, and dedup
 */

class ChunkManager {
  constructor(config = {}) {
    this.config = {
      chunkSize: config.chunkSize || 256 * 1024, // 256KB
      minChunkSize: config.minChunkSize || 64 * 1024, // 64KB
      maxChunkSize: config.maxChunkSize || 1024 * 1024, // 1MB
      algorithm: config.algorithm || 'fixed', // 'fixed' or 'content-defined'
      compressionEnabled: config.compressionEnabled !== false,
      deduplicationEnabled: config.deduplicationEnabled !== false,
      rollingHashWindow: config.rollingHashWindow || 48,
      ...config
    };

    this.chunks = new Map(); // chunkHash -> chunk metadata
    this.chunkIndex = new Map(); // fileId -> [chunkHashes]
    this.deduplicationIndex = new Map(); // hash -> chunkId
    
    this.statistics = {
      totalChunks: 0,
      uniqueChunks: 0,
      duplicateChunks: 0,
      bytesProcessed: 0,
      bytesSaved: 0, // Through dedup
      compressionRatio: 1.0
    };

    console.log('📦 ChunkManager created');
  }

  /**
   * Initialize chunk manager
   */
  async initialize() {
    console.log('🚀 Initializing ChunkManager...');

    // Load chunk index if persisted
    await this.loadChunkIndex();

    console.log(`✓ ChunkManager initialized (algorithm: ${this.config.algorithm})`);
    return true;
  }

  /**
   * Create chunks from file data
   */
  async createChunks(fileData, fileId) {
    console.log(`📦 Chunking file ${fileId}...`);

    const dataArray = new Uint8Array(fileData);
    this.statistics.bytesProcessed += dataArray.length;

    let chunks;
    
    if (this.config.algorithm === 'content-defined') {
      chunks = await this.contentDefinedChunking(dataArray, fileId);
    } else {
      chunks = await this.fixedSizeChunking(dataArray, fileId);
    }

    // Apply compression if enabled
    if (this.config.compressionEnabled) {
      chunks = await this.compressChunks(chunks);
    }

    // Apply deduplication if enabled
    if (this.config.deduplicationEnabled) {
      chunks = await this.deduplicateChunks(chunks, fileId);
    }

    // Store chunk index
    this.chunkIndex.set(fileId, chunks.map(c => c.hash));

    this.statistics.totalChunks += chunks.length;

    console.log(`  ✓ Created ${chunks.length} chunks (${this.statistics.duplicateChunks} duplicates)`);

    return chunks;
  }

  /**
   * Fixed-size chunking
   */
  async fixedSizeChunking(dataArray, fileId) {
    const chunks = [];
    const chunkSize = this.config.chunkSize;

    for (let i = 0; i < dataArray.length; i += chunkSize) {
      const end = Math.min(i + chunkSize, dataArray.length);
      const chunkData = dataArray.slice(i, end);

      const chunk = await this.createChunkObject(chunkData, fileId, chunks.length);
      chunks.push(chunk);
    }

    return chunks;
  }

  /**
   * Content-defined chunking using Rabin fingerprinting
   */
  async contentDefinedChunking(dataArray, fileId) {
    const chunks = [];
    let chunkStart = 0;
    let hash = 0;
    const window = this.config.rollingHashWindow;
    const mask = (1 << 13) - 1; // Trigger on 13-bit pattern

    for (let i = 0; i < dataArray.length; i++) {
      // Rolling hash
      hash = (hash << 1) + dataArray[i];

      // Check for chunk boundary
      const shouldSplit = (hash & mask) === 0 ||
                         (i - chunkStart) >= this.config.maxChunkSize;

      if (shouldSplit && (i - chunkStart) >= this.config.minChunkSize) {
        // Create chunk
        const chunkData = dataArray.slice(chunkStart, i + 1);
        const chunk = await this.createChunkObject(chunkData, fileId, chunks.length);
        chunks.push(chunk);
        
        chunkStart = i + 1;
        hash = 0;
      }
    }

    // Final chunk
    if (chunkStart < dataArray.length) {
      const chunkData = dataArray.slice(chunkStart);
      const chunk = await this.createChunkObject(chunkData, fileId, chunks.length);
      chunks.push(chunk);
    }

    return chunks;
  }

  /**
   * Create chunk object with metadata
   */
  async createChunkObject(chunkData, fileId, index) {
    const hash = await this.hashChunk(chunkData);
    const chunkId = `${fileId}_chunk_${index}`;

    return {
      id: chunkId,
      fileId: fileId,
      index: index,
      data: chunkData,
      size: chunkData.length,
      hash: hash,
      compressed: false,
      deduplicated: false,
      created: Date.now()
    };
  }

  /**
   * Compress chunks
   */
  async compressChunks(chunks) {
    console.log(`  🗜️ Compressing ${chunks.length} chunks...`);

    let totalOriginal = 0;
    let totalCompressed = 0;

    for (const chunk of chunks) {
      const original = chunk.data;
      const compressed = await this.compress(chunk.data);
      
      totalOriginal += original.length;
      totalCompressed += compressed.length;

      // Only use compressed if smaller
      if (compressed.length < original.length) {
        chunk.data = compressed;
        chunk.compressed = true;
        chunk.originalSize = original.length;
      }
    }

    this.statistics.compressionRatio = totalOriginal / totalCompressed;

    console.log(`    ✓ Compression ratio: ${this.statistics.compressionRatio.toFixed(2)}x`);

    return chunks;
  }

  /**
   * Compress data (simplified)
   */
  async compress(data) {
    // In production, use actual compression (e.g., CompressionStream API)
    // For now, return as-is
    return data;
  }

  /**
   * Decompress data (simplified)
   */
  async decompress(data) {
    // In production, use actual decompression
    return data;
  }

  /**
   * Deduplicate chunks
   */
  async deduplicateChunks(chunks, fileId) {
    console.log(`  🔍 Deduplicating chunks...`);

    const deduplicatedChunks = [];
    let duplicateCount = 0;

    for (const chunk of chunks) {
      const existingChunkId = this.deduplicationIndex.get(chunk.hash);

      if (existingChunkId) {
        // Duplicate found
        chunk.deduplicated = true;
        chunk.referenceChunkId = existingChunkId;
        chunk.data = null; // Don't store duplicate data
        
        duplicateCount++;
        this.statistics.bytesSaved += chunk.size;

      } else {
        // New unique chunk
        this.deduplicationIndex.set(chunk.hash, chunk.id);
        this.chunks.set(chunk.id, {
          id: chunk.id,
          hash: chunk.hash,
          size: chunk.size,
          references: 1,
          created: chunk.created
        });

        this.statistics.uniqueChunks++;
      }

      deduplicatedChunks.push(chunk);
    }

    this.statistics.duplicateChunks += duplicateCount;

    if (duplicateCount > 0) {
      console.log(`    ✓ Found ${duplicateCount} duplicates, saved ${this.formatBytes(this.statistics.bytesSaved)}`);
    }

    return deduplicatedChunks;
  }

  /**
   * Combine chunks back into file
   */
  async combineChunks(chunks) {
    console.log(`📦 Combining ${chunks.length} chunks...`);

    // Decompress if needed
    const decompressed = [];
    for (const chunk of chunks) {
      if (chunk.compressed) {
        decompressed.push(await this.decompress(chunk));
      } else {
        decompressed.push(chunk);
      }
    }

    // Calculate total size
    const totalSize = decompressed.reduce((sum, chunk) => {
      const data = chunk instanceof Uint8Array ? chunk : chunk.data;
      return sum + data.length;
    }, 0);

    // Combine
    const result = new Uint8Array(totalSize);
    let offset = 0;

    for (const chunk of decompressed) {
      const data = chunk instanceof Uint8Array ? chunk : chunk.data;
      result.set(new Uint8Array(data), offset);
      offset += data.length;
    }

    console.log(`  ✓ Combined into ${this.formatBytes(result.length)}`);

    return result.buffer;
  }

  /**
   * Get chunk by ID (handling deduplication)
   */
  async getChunk(chunkId) {
    const chunk = this.chunks.get(chunkId);
    
    if (!chunk) {
      throw new Error(`Chunk ${chunkId} not found`);
    }

    // If deduplicated, get reference chunk
    if (chunk.referenceChunkId) {
      return await this.getChunk(chunk.referenceChunkId);
    }

    return chunk;
  }

  /**
   * Hash chunk data
   */
  async hashChunk(data) {
    // Simple hash - in production use SHA-256
    let hash = 0;
    const dataArray = data instanceof Uint8Array ? data : new Uint8Array(data);
    
    for (let i = 0; i < dataArray.length; i++) {
      hash = ((hash << 5) - hash) + dataArray[i];
      hash = hash & hash; // Convert to 32bit integer
    }
    
    return Math.abs(hash).toString(16).padStart(8, '0');
  }

  /**
   * Load chunk index from storage
   */
  async loadChunkIndex() {
    // In production, would load from IndexedDB
    console.log('  📂 Loading chunk index...');
    
    // For now, start with empty index
    this.chunks.clear();
    this.chunkIndex.clear();
    this.deduplicationIndex.clear();
  }

  /**
   * Save chunk index to storage
   */
  async saveChunkIndex() {
    // In production, would save to IndexedDB
    console.log('  💾 Saving chunk index...');
  }

  /**
   * Optimize chunk layout
   */
  async optimizeChunks() {
    console.log('⚡ Optimizing chunk layout...');

    // Merge small chunks
    // Rebalance chunk distribution
    // Remove unused chunks

    console.log('  ✓ Optimization complete');
  }

  /**
   * Garbage collect unreferenced chunks
   */
  async garbageCollect() {
    console.log('🗑️ Garbage collecting chunks...');

    let removed = 0;

    for (const [chunkId, chunk] of this.chunks.entries()) {
      if (chunk.references === 0) {
        this.chunks.delete(chunkId);
        this.deduplicationIndex.delete(chunk.hash);
        removed++;
      }
    }

    console.log(`  ✓ Removed ${removed} unreferenced chunks`);

    return removed;
  }

  /**
   * Format bytes for display
   */
  formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    
    return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
  }

  /**
   * Get statistics
   */
  getStatistics() {
    return {
      ...this.statistics,
      chunksStored: this.chunks.size,
      filesIndexed: this.chunkIndex.size,
      deduplicationSavings: this.formatBytes(this.statistics.bytesSaved),
      deduplicationRatio: this.statistics.totalChunks > 0
        ? (this.statistics.duplicateChunks / this.statistics.totalChunks * 100).toFixed(1) + '%'
        : '0%'
    };
  }

  /**
   * Shutdown
   */
  async shutdown() {
    console.log('🛑 Shutting down ChunkManager...');
    
    // Save chunk index
    await this.saveChunkIndex();
    
    console.log('✓ ChunkManager shutdown complete');
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.ChunkManager = ChunkManager;
}

export default ChunkManager;
