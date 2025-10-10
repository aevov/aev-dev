/**
 * DHT Discovery - Distributed Hash Table for peer and chunk discovery
 * Implements Kademlia-style DHT for efficient chunk location
 */

class DHTDiscovery {
  constructor(config = {}) {
    this.config = {
      k: config.k || 20, // Bucket size (Kademlia K)
      alpha: config.alpha || 3, // Concurrency parameter
      refreshInterval: config.refreshInterval || 3600000, // 1 hour
      replicateInterval: config.replicateInterval || 3600000,
      ...config
    };

    this.nodeId = this.generateNodeId();
    this.routingTable = new Map(); // bucket -> [nodes]
    this.storage = new Map(); // key -> value
    this.pendingQueries = new Map();
    this.peerInfo = new Map(); // peerId -> peer metadata
    
    this.statistics = {
      queriesProcessed: 0,
      chunksDiscovered: 0,
      peersDiscovered: 0,
      routingTableSize: 0
    };

    console.log('🔍 DHTDiscovery created');
  }

  /**
   * Initialize DHT
   */
  async initialize(storage) {
    this.storage = storage;
    
    console.log('🚀 Initializing DHT...');

    // Initialize routing table
    this.initializeRoutingTable();

    // Start bootstrap process
    await this.bootstrap();

    // Start background tasks
    this.startBackgroundTasks();

    console.log('✓ DHT initialized with node ID:', this.nodeId);

    return true;
  }

  /**
   * Initialize routing table (Kademlia buckets)
   */
  initializeRoutingTable() {
    // Create 160 buckets (for 160-bit node IDs)
    for (let i = 0; i < 160; i++) {
      this.routingTable.set(i, []);
    }
  }

  /**
   * Bootstrap DHT by connecting to known peers
   */
  async bootstrap() {
    console.log('  🔗 Bootstrapping DHT...');

    // Try to find initial peers
    const bootstrapNodes = this.getBootstrapNodes();
    
    for (const node of bootstrapNodes) {
      try {
        await this.ping(node);
        await this.addNode(node);
        console.log(`    ✓ Connected to bootstrap node: ${node.id.substr(0, 8)}...`);
      } catch (error) {
        console.warn(`    ⚠️ Failed to connect to ${node.id}:`, error.message);
      }
    }

    // Perform node lookup to populate routing table
    await this.lookupNode(this.nodeId);
  }

  /**
   * Get bootstrap nodes
   */
  getBootstrapNodes() {
    // In production, would connect to known bootstrap servers
    // For now, return empty array for local operation
    return [];
  }

  /**
   * Find node responsible for a key (chunk ID)
   */
  async findNode(key) {
    console.log(`🔍 Finding node for key: ${key.substr(0, 8)}...`);

    const targetId = this.hashKey(key);
    const closestNodes = this.getClosestNodes(targetId, this.config.k);

    if (closestNodes.length === 0) {
      // No nodes in routing table, store locally
      return { nodeId: this.nodeId, local: true };
    }

    // Iterative lookup
    const result = await this.iterativeFindNode(targetId, closestNodes);
    
    this.statistics.queriesProcessed++;

    return result;
  }

  /**
   * Iterative node lookup (Kademlia algorithm)
   */
  async iterativeFindNode(targetId, initialNodes) {
    let shortlist = [...initialNodes];
    let queried = new Set();
    let closest = initialNodes[0];

    while (true) {
      // Select alpha unqueried nodes
      const toQuery = shortlist
        .filter(node => !queried.has(node.id))
        .slice(0, this.config.alpha);

      if (toQuery.length === 0) break;

      // Query nodes in parallel
      const results = await Promise.allSettled(
        toQuery.map(node => this.findNodeRPC(node, targetId))
      );

      // Process results
      for (let i = 0; i < results.length; i++) {
        queried.add(toQuery[i].id);

        if (results[i].status === 'fulfilled') {
          const newNodes = results[i].value;
          
          // Add new nodes to shortlist
          for (const node of newNodes) {
            if (!shortlist.find(n => n.id === node.id)) {
              shortlist.push(node);
            }
          }
        }
      }

      // Sort by distance to target
      shortlist.sort((a, b) => {
        const distA = this.xorDistance(a.id, targetId);
        const distB = this.xorDistance(b.id, targetId);
        return distA - distB;
      });

      // Keep only k closest
      shortlist = shortlist.slice(0, this.config.k);

      // Check if we found closer nodes
      const newClosest = shortlist[0];
      if (newClosest.id === closest.id) {
        // No closer nodes found
        break;
      }

      closest = newClosest;
    }

    return closest;
  }

  /**
   * FIND_NODE RPC
   */
  async findNodeRPC(node, targetId) {
    // Simulate RPC call
    // In production, would use actual network communication
    return this.getClosestNodes(targetId, this.config.k);
  }

  /**
   * Store key-value pair in DHT
   */
  async store(key, value) {
    console.log(`💾 Storing in DHT: ${key.substr(0, 8)}...`);

    const targetNode = await this.findNode(key);

    if (targetNode.local) {
      // Store locally
      this.storage.set(key, {
        value,
        stored: Date.now(),
        replicas: []
      });
    } else {
      // Store on remote node
      await this.storeRPC(targetNode, key, value);
    }

    // Replicate to k closest nodes
    await this.replicateKey(key, value);

    return true;
  }

  /**
   * Retrieve value from DHT
   */
  async get(key) {
    console.log(`📥 Retrieving from DHT: ${key.substr(0, 8)}...`);

    // Check local storage first
    const local = this.storage.get(key);
    if (local) {
      this.statistics.chunksDiscovered++;
      return local.value;
    }

    // Find node that should have it
    const targetNode = await this.findNode(key);

    if (targetNode.local) {
      return null; // Not found
    }

    // Retrieve from remote node
    const value = await this.getRPC(targetNode, key);
    
    if (value) {
      this.statistics.chunksDiscovered++;
    }

    return value;
  }

  /**
   * Replicate key to k closest nodes
   */
  async replicateKey(key, value) {
    const targetId = this.hashKey(key);
    const nodes = this.getClosestNodes(targetId, this.config.k);

    const replicationPromises = nodes.map(node => 
      this.storeRPC(node, key, value).catch(err => {
        console.warn(`Failed to replicate to ${node.id}:`, err.message);
      })
    );

    await Promise.allSettled(replicationPromises);
  }

  /**
   * STORE RPC
   */
  async storeRPC(node, key, value) {
    // Simulate RPC
    return true;
  }

  /**
   * GET RPC
   */
  async getRPC(node, key) {
    // Simulate RPC
    return null;
  }

  /**
   * Ping a node to check if it's alive
   */
  async ping(node) {
    // Simulate ping
    return true;
  }

  /**
   * Add node to routing table
   */
  async addNode(node) {
    const bucket = this.getBucketIndex(node.id);
    const bucketNodes = this.routingTable.get(bucket);

    // Check if node already exists
    const exists = bucketNodes.find(n => n.id === node.id);
    if (exists) {
      // Move to end (most recently seen)
      bucketNodes.splice(bucketNodes.indexOf(exists), 1);
      bucketNodes.push(node);
      return;
    }

    // Add if bucket not full
    if (bucketNodes.length < this.config.k) {
      bucketNodes.push(node);
      this.statistics.peersDiscovered++;
      this.statistics.routingTableSize++;
      return;
    }

    // Bucket full - ping least recently seen
    const leastRecent = bucketNodes[0];
    try {
      await this.ping(leastRecent);
      // Still alive, move to end
      bucketNodes.shift();
      bucketNodes.push(leastRecent);
    } catch (error) {
      // Dead node, replace with new
      bucketNodes.shift();
      bucketNodes.push(node);
    }
  }

  /**
   * Remove node from routing table
   */
  removeNode(nodeId) {
    for (const [bucket, nodes] of this.routingTable.entries()) {
      const index = nodes.findIndex(n => n.id === nodeId);
      if (index !== -1) {
        nodes.splice(index, 1);
        this.statistics.routingTableSize--;
        return true;
      }
    }
    return false;
  }

  /**
   * Get closest nodes to a target ID
   */
  getClosestNodes(targetId, count = this.config.k) {
    const allNodes = [];
    
    for (const nodes of this.routingTable.values()) {
      allNodes.push(...nodes);
    }

    // Sort by XOR distance
    allNodes.sort((a, b) => {
      const distA = this.xorDistance(a.id, targetId);
      const distB = this.xorDistance(b.id, targetId);
      return distA - distB;
    });

    return allNodes.slice(0, count);
  }

  /**
   * Get bucket index for a node ID
   */
  getBucketIndex(nodeId) {
    const distance = this.xorDistance(this.nodeId, nodeId);
    
    // Find position of first 1 bit (bucket index)
    for (let i = 159; i >= 0; i--) {
      if (distance & (BigInt(1) << BigInt(i))) {
        return i;
      }
    }
    
    return 0;
  }

  /**
   * Calculate XOR distance between two IDs
   */
  xorDistance(id1, id2) {
    // Convert IDs to BigInt and XOR
    const a = BigInt('0x' + id1);
    const b = BigInt('0x' + id2);
    return a ^ b;
  }

  /**
   * Hash key to node ID space
   */
  hashKey(key) {
    // Simple hash - in production use SHA-1
    let hash = 0;
    for (let i = 0; i < key.length; i++) {
      hash = ((hash << 5) - hash) + key.charCodeAt(i);
      hash = hash & hash;
    }
    return Math.abs(hash).toString(16).padStart(40, '0');
  }

  /**
   * Generate random node ID
   */
  generateNodeId() {
    const bytes = new Uint8Array(20); // 160 bits
    crypto.getRandomValues(bytes);
    return Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('');
  }

  /**
   * Perform node lookup
   */
  async lookupNode(nodeId) {
    const closest = await this.findNode(nodeId);
    return closest;
  }

  /**
   * Start background maintenance tasks
   */
  startBackgroundTasks() {
    // Refresh routing table
    this.refreshInterval = setInterval(() => {
      this.refreshRoutingTable();
    }, this.config.refreshInterval);

    // Replicate stored data
    this.replicateInterval = setInterval(() => {
      this.replicateStoredData();
    }, this.config.replicateInterval);
  }

  /**
   * Refresh routing table
   */
  async refreshRoutingTable() {
    console.log('🔄 Refreshing routing table...');

    // Refresh buckets that haven't been accessed recently
    for (let i = 0; i < 160; i++) {
      const bucket = this.routingTable.get(i);
      if (bucket.length === 0) {
        // Empty bucket - try to find nodes for it
        const randomId = this.generateRandomIdInBucket(i);
        await this.lookupNode(randomId);
      }
    }
  }

  /**
   * Replicate stored data periodically
   */
  async replicateStoredData() {
    console.log('🔄 Replicating stored data...');

    for (const [key, data] of this.storage.entries()) {
      await this.replicateKey(key, data.value);
    }
  }

  /**
   * Generate random ID in specific bucket
   */
  generateRandomIdInBucket(bucket) {
    // Generate random ID at specific distance from our ID
    const randomBytes = new Uint8Array(20);
    crypto.getRandomValues(randomBytes);
    return Array.from(randomBytes, b => b.toString(16).padStart(2, '0')).join('');
  }

  /**
   * Get DHT statistics
   */
  getStatistics() {
    return {
      ...this.statistics,
      nodeId: this.nodeId.substr(0, 8) + '...',
      bucketsPopulated: Array.from(this.routingTable.values())
        .filter(bucket => bucket.length > 0).length
    };
  }

  /**
   * Shutdown DHT
   */
  async shutdown() {
    console.log('🛑 Shutting down DHT...');
    
    clearInterval(this.refreshInterval);
    clearInterval(this.replicateInterval);

    // Save state if needed
    // Disconnect from peers

    console.log('✓ DHT shutdown complete');
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.DHTDiscovery = DHTDiscovery;
}

export default DHTDiscovery;
