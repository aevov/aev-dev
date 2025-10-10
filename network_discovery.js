/**
 * Network Discovery - Peer discovery and mesh networking
 * Implements WebRTC peer discovery and mesh network formation
 */

class NetworkDiscovery {
  constructor(config = {}) {
    this.config = {
      maxPeers: config.maxPeers || 50,
      discoveryInterval: config.discoveryInterval || 30000,
      peerTimeout: config.peerTimeout || 60000,
      enableWebRTC: config.enableWebRTC !== false,
      enableWebSocket: config.enableWebSocket !== false,
      signalServers: config.signalServers || [],
      ...config
    };

    this.peers = new Map(); // peerId -> peer info
    this.connections = new Map(); // connectionId -> connection
    this.topology = 'mesh'; // mesh, star, hybrid
    this.localPeerId = this.generatePeerId();
    
    this.statistics = {
      peersDiscovered: 0,
      connectionsEstablished: 0,
      connectionsFailed: 0,
      messagesReceived: 0,
      messagesSent: 0
    };

    console.log('🌐 NetworkDiscovery created');
  }

  /**
   * Initialize network discovery
   */
  async initialize(storage) {
    this.storage = storage;
    
    console.log('🚀 Initializing NetworkDiscovery...');
    console.log(`  Local peer ID: ${this.localPeerId}`);

    // Start discovery process
    await this.startDiscovery();

    // Setup connection handling
    this.setupConnectionHandlers();

    console.log('✓ NetworkDiscovery initialized');
    return true;
  }

  /**
   * Start peer discovery
   */
  async startDiscovery() {
    console.log('  🔍 Starting peer discovery...');

    // Start periodic discovery
    this.discoveryInterval = setInterval(async () => {
      await this.discoverPeers();
    }, this.config.discoveryInterval);

    // Initial discovery
    await this.discoverPeers();
  }

  /**
   * Discover peers on the network
   */
  async discoverPeers() {
    console.log('🔍 Discovering peers...');

    // Method 1: WebRTC with signaling server
    if (this.config.enableWebRTC && this.config.signalServers.length > 0) {
      await this.discoverViaWebRTC();
    }

    // Method 2: WebSocket signaling
    if (this.config.enableWebSocket) {
      await this.discoverViaWebSocket();
    }

    // Method 3: Local network broadcast
    await this.discoverViaLocalBroadcast();

    // Method 4: DHT discovery
    await this.discoverViaDHT();

    console.log(`  Found ${this.peers.size} peers`);
  }

  /**
   * Discover peers via WebRTC
   */
  async discoverViaWebRTC() {
    // In production, would connect to signaling servers
    // For now, simulate discovery
    console.log('    WebRTC discovery...');
  }

  /**
   * Discover peers via WebSocket
   */
  async discoverViaWebSocket() {
    console.log('    WebSocket discovery...');
    // Simulation
  }

  /**
   * Discover peers via local network broadcast
   */
  async discoverViaLocalBroadcast() {
    console.log('    Local broadcast...');
    
    // In production, would use mDNS/Bonjour
    // Simulate finding local peers
    const localPeers = this.simulateLocalPeers();
    
    for (const peer of localPeers) {
      await this.addPeer(peer);
    }
  }

  /**
   * Discover peers via DHT
   */
  async discoverViaDHT() {
    console.log('    DHT discovery...');
    
    // Would use DHTDiscovery component
    // For now, simulate
  }

  /**
   * Simulate discovering local peers
   */
  simulateLocalPeers() {
    // Simulate 0-3 local peers
    const count = Math.floor(Math.random() * 4);
    const peers = [];
    
    for (let i = 0; i < count; i++) {
      peers.push({
        id: this.generatePeerId(),
        address: `192.168.1.${100 + i}`,
        port: 8080 + i,
        distance: Math.random(),
        discovered: Date.now()
      });
    }
    
    return peers;
  }

  /**
   * Add peer to network
   */
  async addPeer(peerInfo) {
    if (this.peers.has(peerInfo.id)) {
      // Update existing peer
      const existing = this.peers.get(peerInfo.id);
      existing.lastSeen = Date.now();
      return existing;
    }

    if (this.peers.size >= this.config.maxPeers) {
      console.log(`    Max peers reached (${this.config.maxPeers})`);
      return null;
    }

    const peer = {
      id: peerInfo.id,
      address: peerInfo.address,
      port: peerInfo.port,
      distance: peerInfo.distance || 0,
      discovered: Date.now(),
      lastSeen: Date.now(),
      connected: false,
      connection: null,
      capabilities: []
    };

    this.peers.set(peer.id, peer);
    this.statistics.peersDiscovered++;

    console.log(`    ✓ Added peer: ${peer.id.substr(0, 8)}...`);

    // Attempt connection
    await this.connectToPeer(peer.id);

    return peer;
  }

  /**
   * Connect to peer
   */
  async connectToPeer(peerId) {
    const peer = this.peers.get(peerId);
    if (!peer) {
      throw new Error(`Peer ${peerId} not found`);
    }

    if (peer.connected) {
      return peer.connection;
    }

    console.log(`🔗 Connecting to peer ${peerId.substr(0, 8)}...`);

    try {
      // Create connection
      const connection = await this.createConnection(peer);

      peer.connected = true;
      peer.connection = connection;
      peer.lastSeen = Date.now();

      this.connections.set(connection.id, connection);
      this.statistics.connectionsEstablished++;

      console.log(`  ✓ Connected to ${peerId.substr(0, 8)}`);

      return connection;

    } catch (error) {
      console.error(`  ❌ Connection failed:`, error);
      this.statistics.connectionsFailed++;
      throw error;
    }
  }

  /**
   * Create connection to peer
   */
  async createConnection(peer) {
    // In production, would use WebRTC or WebSocket
    // For now, create simulated connection
    
    const connection = {
      id: this.generateConnectionId(),
      peerId: peer.id,
      localPeerId: this.localPeerId,
      established: Date.now(),
      latency: Math.random() * 100, // ms
      bandwidth: Math.random() * 10000000, // bytes/s
      state: 'connected',
      
      // Methods
      send: async (data) => {
        this.statistics.messagesSent++;
        // Simulate send
        return true;
      },
      
      close: async () => {
        connection.state = 'closed';
        this.connections.delete(connection.id);
      }
    };

    return connection;
  }

  /**
   * Setup connection handlers
   */
  setupConnectionHandlers() {
    // Handle incoming connections
    // Handle disconnections
    // Handle peer timeouts

    // Peer timeout check
    setInterval(() => {
      this.checkPeerTimeouts();
    }, 10000);
  }

  /**
   * Check for timed out peers
   */
  checkPeerTimeouts() {
    const now = Date.now();
    const timeout = this.config.peerTimeout;
    let timedOut = 0;

    for (const [peerId, peer] of this.peers.entries()) {
      if (now - peer.lastSeen > timeout) {
        console.log(`⏱️ Peer ${peerId.substr(0, 8)} timed out`);
        this.removePeer(peerId);
        timedOut++;
      }
    }

    if (timedOut > 0) {
      console.log(`  Removed ${timedOut} timed out peers`);
    }
  }

  /**
   * Remove peer
   */
  async removePeer(peerId) {
    const peer = this.peers.get(peerId);
    if (!peer) return;

    // Close connection
    if (peer.connection) {
      await peer.connection.close();
    }

    this.peers.delete(peerId);
  }

  /**
   * Send message to peer
   */
  async sendToPeer(peerId, message) {
    const peer = this.peers.get(peerId);
    if (!peer || !peer.connected) {
      throw new Error(`Not connected to peer ${peerId}`);
    }

    await peer.connection.send(message);
  }

  /**
   * Broadcast message to all peers
   */
  async broadcast(message) {
    const promises = [];

    for (const [peerId, peer] of this.peers.entries()) {
      if (peer.connected) {
        promises.push(
          this.sendToPeer(peerId, message).catch(err => {
            console.warn(`Failed to send to ${peerId}:`, err);
          })
        );
      }
    }

    await Promise.allSettled(promises);
  }

  /**
   * Find closest peers to a target
   */
  findClosestPeers(targetId, count = 10) {
    const peers = Array.from(this.peers.values());
    
    // Sort by distance (XOR metric)
    peers.sort((a, b) => {
      const distA = this.calculateDistance(a.id, targetId);
      const distB = this.calculateDistance(b.id, targetId);
      return distA - distB;
    });

    return peers.slice(0, count);
  }

  /**
   * Calculate distance between peer IDs
   */
  calculateDistance(id1, id2) {
    // Simple XOR distance
    let distance = 0;
    for (let i = 0; i < Math.min(id1.length, id2.length); i++) {
      distance += (id1.charCodeAt(i) ^ id2.charCodeAt(i));
    }
    return distance;
  }

  /**
   * Get connected peers
   */
  getConnectedPeers() {
    return Array.from(this.peers.values()).filter(p => p.connected);
  }

  /**
   * Get peer count
   */
  getPeerCount() {
    return {
      total: this.peers.size,
      connected: this.getConnectedPeers().length
    };
  }

  /**
   * Get network topology info
   */
  getTopology() {
    return {
      type: this.topology,
      localPeerId: this.localPeerId,
      peers: this.peers.size,
      connections: this.connections.size,
      avgLatency: this.calculateAverageLatency()
    };
  }

  /**
   * Calculate average latency
   */
  calculateAverageLatency() {
    const connections = Array.from(this.connections.values());
    if (connections.length === 0) return 0;

    const total = connections.reduce((sum, conn) => sum + conn.latency, 0);
    return total / connections.length;
  }

  /**
   * Generate peer ID
   */
  generatePeerId() {
    return `peer_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
  }

  /**
   * Generate connection ID
   */
  generateConnectionId() {
    return `conn_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
  }

  /**
   * Pause discovery
   */
  pause() {
    if (this.discoveryInterval) {
      clearInterval(this.discoveryInterval);
      this.discoveryInterval = null;
    }
    console.log('⏸️ Network discovery paused');
  }

  /**
   * Resume discovery
   */
  resume() {
    if (!this.discoveryInterval) {
      this.startDiscovery();
    }
    console.log('▶️ Network discovery resumed');
  }

  /**
   * Get statistics
   */
  getStatistics() {
    return {
      ...this.statistics,
      peers: this.peers.size,
      connectedPeers: this.getConnectedPeers().length,
      connections: this.connections.size,
      avgLatency: this.calculateAverageLatency().toFixed(2) + 'ms'
    };
  }

  /**
   * Shutdown
   */
  async shutdown() {
    console.log('🛑 Shutting down NetworkDiscovery...');
    
    // Stop discovery
    this.pause();

    // Close all connections
    for (const connection of this.connections.values()) {
      await connection.close();
    }

    this.peers.clear();
    this.connections.clear();

    console.log('✓ NetworkDiscovery shutdown complete');
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.NetworkDiscovery = NetworkDiscovery;
}

export default NetworkDiscovery;
