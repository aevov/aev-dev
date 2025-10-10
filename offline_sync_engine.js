/**
 * Offline Sync Engine - Eventual consistency and offline-first synchronization
 * Enables full offline operation with automatic sync when online
 */

class OfflineSyncEngine {
  constructor(config = {}) {
    this.config = {
      syncInterval: config.syncInterval || 30000, // 30 seconds
      conflictResolution: config.conflictResolution || 'last-write-wins',
      maxQueueSize: config.maxQueueSize || 10000,
      enableCompression: config.enableCompression !== false,
      ...config
    };

    this.syncQueue = [];
    this.conflictQueue = [];
    this.pendingOperations = new Map();
    this.versionVectors = new Map(); // For conflict resolution
    this.operationLog = [];
    
    this.state = {
      online: navigator.onLine,
      syncing: false,
      lastSync: null,
      pendingOps: 0
    };

    this.statistics = {
      totalSyncs: 0,
      successfulSyncs: 0,
      failedSyncs: 0,
      conflictsResolved: 0,
      bytesQueued: 0,
      bytesSynced: 0
    };

    console.log('🔄 OfflineSyncEngine created');
  }

  /**
   * Initialize sync engine
   */
  async initialize(storage) {
    this.storage = storage;
    
    console.log('🚀 Initializing OfflineSyncEngine...');

    // Setup online/offline detection
    this.setupConnectivityMonitoring();

    // Load pending operations from storage
    await this.loadPendingOperations();

    // Start sync process
    this.startSyncProcess();

    console.log('✓ OfflineSyncEngine initialized');

    return true;
  }

  /**
   * Setup connectivity monitoring
   */
  setupConnectivityMonitoring() {
    window.addEventListener('online', () => {
      console.log('🌐 Connection restored');
      this.state.online = true;
      this.onConnectionRestored();
    });

    window.addEventListener('offline', () => {
      console.log('📴 Connection lost');
      this.state.online = false;
      this.onConnectionLost();
    });
  }

  /**
   * Queue operation for sync
   */
  async queueOperation(operation) {
    const op = {
      id: this.generateOperationId(),
      type: operation.type, // 'create', 'update', 'delete'
      resource: operation.resource, // 'file', 'chunk', 'identity'
      resourceId: operation.resourceId,
      data: operation.data,
      timestamp: Date.now(),
      version: this.getNextVersion(operation.resourceId),
      status: 'pending'
    };

    this.syncQueue.push(op);
    this.pendingOperations.set(op.id, op);
    this.state.pendingOps = this.syncQueue.length;

    // Update statistics
    if (op.data) {
      const size = this.estimateSize(op.data);
      this.statistics.bytesQueued += size;
    }

    // Persist queue
    await this.persistQueue();

    console.log(`📝 Operation queued: ${op.type} ${op.resource} ${op.resourceId}`);

    // Try immediate sync if online
    if (this.state.online && !this.state.syncing) {
      await this.sync();
    }

    return op.id;
  }

  /**
   * Perform synchronization
   */
  async sync() {
    if (!this.state.online) {
      console.log('📴 Cannot sync while offline');
      return false;
    }

    if (this.state.syncing) {
      console.log('🔄 Sync already in progress');
      return false;
    }

    if (this.syncQueue.length === 0) {
      return true;
    }

    console.log(`🔄 Syncing ${this.syncQueue.length} operations...`);

    this.state.syncing = true;
    this.statistics.totalSyncs++;

    try {
      // Process operations in order
      const operations = [...this.syncQueue];
      let successCount = 0;
      let failCount = 0;

      for (const op of operations) {
        try {
          await this.syncOperation(op);
          
          // Remove from queue on success
          const index = this.syncQueue.findIndex(o => o.id === op.id);
          if (index !== -1) {
            this.syncQueue.splice(index, 1);
          }
          this.pendingOperations.delete(op.id);
          
          successCount++;

          // Update statistics
          if (op.data) {
            const size = this.estimateSize(op.data);
            this.statistics.bytesSynced += size;
          }

        } catch (error) {
          console.error(`Failed to sync operation ${op.id}:`, error);
          
          // Check if it's a conflict
          if (error.type === 'conflict') {
            this.conflictQueue.push({ op, error });
            await this.resolveConflict(op, error);
          } else {
            // Retry later
            op.retries = (op.retries || 0) + 1;
            op.lastError = error.message;
            
            // Remove if too many retries
            if (op.retries > 5) {
              const index = this.syncQueue.findIndex(o => o.id === op.id);
              if (index !== -1) {
                this.syncQueue.splice(index, 1);
              }
            }
            
            failCount++;
          }
        }
      }

      this.state.lastSync = Date.now();
      this.state.pendingOps = this.syncQueue.length;

      if (failCount === 0) {
        this.statistics.successfulSyncs++;
      } else {
        this.statistics.failedSyncs++;
      }

      console.log(`✓ Sync complete: ${successCount} succeeded, ${failCount} failed`);

      // Persist updated queue
      await this.persistQueue();

      return true;

    } catch (error) {
      console.error('Sync failed:', error);
      this.statistics.failedSyncs++;
      return false;
      
    } finally {
      this.state.syncing = false;
    }
  }

  /**
   * Sync single operation
   */
  async syncOperation(operation) {
    console.log(`  Syncing: ${operation.type} ${operation.resource} ${operation.resourceId}`);

    // Check for conflicts using version vectors
    const conflict = await this.checkConflict(operation);
    if (conflict) {
      throw { type: 'conflict', operation, remoteVersion: conflict };
    }

    // Execute operation based on type
    switch (operation.type) {
      case 'create':
        await this.syncCreate(operation);
        break;
      case 'update':
        await this.syncUpdate(operation);
        break;
      case 'delete':
        await this.syncDelete(operation);
        break;
      default:
        throw new Error(`Unknown operation type: ${operation.type}`);
    }

    // Update version vector
    this.updateVersionVector(operation.resourceId, operation.version);

    // Add to operation log
    this.operationLog.push({
      ...operation,
      synced: Date.now()
    });

    // Keep log size manageable
    if (this.operationLog.length > 1000) {
      this.operationLog.shift();
    }
  }

  /**
   * Sync create operation
   */
  async syncCreate(operation) {
    // In production, would send to network/peers
    console.log(`    ✓ Created ${operation.resource} ${operation.resourceId}`);
  }

  /**
   * Sync update operation
   */
  async syncUpdate(operation) {
    console.log(`    ✓ Updated ${operation.resource} ${operation.resourceId}`);
  }

  /**
   * Sync delete operation
   */
  async syncDelete(operation) {
    console.log(`    ✓ Deleted ${operation.resource} ${operation.resourceId}`);
  }

  /**
   * Check for conflicts
   */
  async checkConflict(operation) {
    const localVersion = this.versionVectors.get(operation.resourceId);
    
    if (!localVersion) {
      return null; // No conflict for new resource
    }

    // In production, would check against remote version
    // For now, simulate no conflicts
    return null;
  }

  /**
   * Resolve conflict
   */
  async resolveConflict(operation, conflict) {
    console.log(`⚠️ Resolving conflict for ${operation.resourceId}...`);

    let resolution;

    switch (this.config.conflictResolution) {
      case 'last-write-wins':
        resolution = await this.lastWriteWins(operation, conflict);
        break;
      case 'first-write-wins':
        resolution = await this.firstWriteWins(operation, conflict);
        break;
      case 'manual':
        resolution = await this.manualResolve(operation, conflict);
        break;
      case 'merge':
        resolution = await this.mergeConflict(operation, conflict);
        break;
      default:
        resolution = await this.lastWriteWins(operation, conflict);
    }

    this.statistics.conflictsResolved++;

    console.log(`  ✓ Conflict resolved using ${this.config.conflictResolution}`);

    return resolution;
  }

  /**
   * Last-write-wins conflict resolution
   */
  async lastWriteWins(operation, conflict) {
    if (operation.timestamp > conflict.remoteVersion.timestamp) {
      // Our version is newer
      return operation;
    } else {
      // Remote version is newer
      return conflict.remoteVersion;
    }
  }

  /**
   * First-write-wins conflict resolution
   */
  async firstWriteWins(operation, conflict) {
    if (operation.timestamp < conflict.remoteVersion.timestamp) {
      return operation;
    } else {
      return conflict.remoteVersion;
    }
  }

  /**
   * Manual conflict resolution
   */
  async manualResolve(operation, conflict) {
    // Would present UI for user to choose
    // For now, default to last-write-wins
    return await this.lastWriteWins(operation, conflict);
  }

  /**
   * Merge conflict resolution
   */
  async mergeConflict(operation, conflict) {
    // Attempt to merge changes
    const merged = {
      ...conflict.remoteVersion.data,
      ...operation.data,
      _merged: true,
      _mergedAt: Date.now()
    };

    return {
      ...operation,
      data: merged
    };
  }

  /**
   * Handle connection restored
   */
  async onConnectionRestored() {
    console.log('🌐 Connection restored, starting sync...');
    await this.sync();
  }

  /**
   * Handle connection lost
   */
  onConnectionLost() {
    console.log('📴 Connection lost, operations will be queued');
    this.state.syncing = false;
  }

  /**
   * Get next version for resource
   */
  getNextVersion(resourceId) {
    const current = this.versionVectors.get(resourceId) || 0;
    return current + 1;
  }

  /**
   * Update version vector
   */
  updateVersionVector(resourceId, version) {
    this.versionVectors.set(resourceId, version);
  }

  /**
   * Load pending operations from storage
   */
  async loadPendingOperations() {
    try {
      // In production, would load from IndexedDB
      console.log('  Loading pending operations...');
      
      // For now, start with empty queue
      this.syncQueue = [];
      this.pendingOperations.clear();
      
    } catch (error) {
      console.error('Failed to load pending operations:', error);
    }
  }

  /**
   * Persist queue to storage
   */
  async persistQueue() {
    try {
      // In production, would save to IndexedDB
      // For now, just track in memory
      
    } catch (error) {
      console.error('Failed to persist queue:', error);
    }
  }

  /**
   * Start sync process
   */
  startSyncProcess() {
    // Periodic sync
    this.syncInterval = setInterval(async () => {
      if (this.state.online && this.syncQueue.length > 0) {
        await this.sync();
      }
    }, this.config.syncInterval);

    console.log(`  ✓ Sync process started (interval: ${this.config.syncInterval}ms)`);
  }

  /**
   * Generate operation ID
   */
  generateOperationId() {
    return `op_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
  }

  /**
   * Estimate data size
   */
  estimateSize(data) {
    if (!data) return 0;
    
    if (data instanceof ArrayBuffer || data instanceof Uint8Array) {
      return data.byteLength || data.length;
    }
    
    if (typeof data === 'string') {
      return data.length * 2; // UTF-16
    }
    
    return JSON.stringify(data).length * 2;
  }

  /**
   * Get sync statistics
   */
  getStatistics() {
    return {
      ...this.statistics,
      pendingOperations: this.syncQueue.length,
      conflicts: this.conflictQueue.length,
      online: this.state.online,
      lastSync: this.state.lastSync,
      avgSyncSuccess: this.statistics.totalSyncs > 0
        ? (this.statistics.successfulSyncs / this.statistics.totalSyncs * 100).toFixed(1) + '%'
        : 'N/A'
    };
  }

  /**
   * Get sync status
   */
  getStatus() {
    return {
      ...this.state,
      queueSize: this.syncQueue.length,
      conflictCount: this.conflictQueue.length
    };
  }

  /**
   * Clear sync queue
   */
  async clearQueue() {
    this.syncQueue = [];
    this.pendingOperations.clear();
    this.state.pendingOps = 0;
    await this.persistQueue();
    console.log('✓ Sync queue cleared');
  }

  /**
   * Force immediate sync
   */
  async forceSync() {
    console.log('🔄 Forcing immediate sync...');
    return await this.sync();
  }

  /**
   * Shutdown sync engine
   */
  async shutdown() {
    console.log('🛑 Shutting down OfflineSyncEngine...');
    
    clearInterval(this.syncInterval);
    
    // Try final sync
    if (this.state.online && this.syncQueue.length > 0) {
      console.log('  Performing final sync...');
      await this.sync();
    }

    // Persist state
    await this.persistQueue();

    console.log('✓ OfflineSyncEngine shutdown complete');
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.OfflineSyncEngine = OfflineSyncEngine;
}

export default OfflineSyncEngine;
