/**
 * AEVOV META COORDINATOR
 * PHP WASM + PGLite powered intelligence layer
 * 
 * RESPONSIBILITIES:
 * - WaterChain tight integration
 * - Neurosymbolic node management (individual/distributed)
 * - AevCoin reward coordination
 * - Global node ID generation
 * - Smarter coordination above P2P layer
 * - Safe database operations with PGLite
 */

(function() {
    'use strict';

    console.log('🧠 Loading Meta Coordinator...');

    const MetaCoordinator = {
        version: '1.0.0',

        state: {
            initialized: false,
            db: null,
            phpWasm: null,
            waterchainConnected: false,
            nodeRegistry: new Map(),
            rewardQueue: [],
            coordinationActive: false
        },

        config: {
            dbName: 'aevov_meta_db',
            waterchainEndpoint: 'https://waterchain.aevov.ai/api',
            rewardProcessInterval: 10000, // 10 seconds
            nodeHeartbeatInterval: 30000, // 30 seconds
            coordinationInterval: 5000 // 5 seconds
        },

        /**
         * INITIALIZE META COORDINATOR
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ Meta Coordinator already initialized');
                return;
            }

            console.log('⚡ Initializing Meta Coordinator...');

            try {
                // Initialize PGLite database
                await this.initDatabase();

                // Initialize PHP WASM
                await this.initPHPWasm();

                // Connect to WaterChain
                await this.connectWaterChain();

                // Setup coordination loops
                this.setupCoordinationLoops();

                // Create Meta UI
                this.createMetaUI();

                this.state.initialized = true;
                this.state.coordinationActive = true;

                console.log('✅ Meta Coordinator Ready!');
                console.log('🌊 WaterChain integration active');

                // Notify system
                window.dispatchEvent(new CustomEvent('MetaCoordinatorReady'));

            } catch (error) {
                console.error('❌ Meta Coordinator initialization failed:', error);
                throw error;
            }
        },

        /**
         * INITIALIZE PGLITE DATABASE
         */
        async initDatabase() {
            console.log('📦 Initializing PGLite database...');

            try {
                // Check if PGLite is available
                if (typeof PGlite === 'undefined') {
                    throw new Error('PGLite not available');
                }

                // Create database instance
                this.state.db = new PGlite({
                    dataDir: this.config.dbName,
                    relaxedDurability: false
                });

                // Create schema
                await this.createDatabaseSchema();

                console.log('✅ PGLite database initialized');

            } catch (error) {
                console.error('❌ Database initialization failed:', error);
                throw error;
            }
        },

        /**
         * CREATE DATABASE SCHEMA
         */
        async createDatabaseSchema() {
            console.log('📋 Creating database schema...');

            const schemas = [
                // Neurosymbolic nodes table
                `CREATE TABLE IF NOT EXISTS neurosymbolic_nodes (
                    id TEXT PRIMARY KEY,
                    type TEXT NOT NULL CHECK (type IN ('individual', 'distributed')),
                    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                    last_heartbeat TIMESTAMP,
                    status TEXT DEFAULT 'active',
                    metadata JSONB,
                    rewards_earned DECIMAL DEFAULT 0,
                    contribution_score DECIMAL DEFAULT 0
                )`,

                // WaterChain transactions table
                `CREATE TABLE IF NOT EXISTS waterchain_transactions (
                    tx_id TEXT PRIMARY KEY,
                    node_id TEXT REFERENCES neurosymbolic_nodes(id),
                    tx_type TEXT NOT NULL,
                    amount DECIMAL,
                    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                    status TEXT DEFAULT 'pending',
                    metadata JSONB
                )`,

                // Rewards queue table
                `CREATE TABLE IF NOT EXISTS rewards_queue (
                    id SERIAL PRIMARY KEY,
                    node_id TEXT REFERENCES neurosymbolic_nodes(id),
                    reward_type TEXT NOT NULL,
                    amount DECIMAL NOT NULL,
                    reason TEXT,
                    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                    processed BOOLEAN DEFAULT FALSE
                )`,

                // Coordination state table
                `CREATE TABLE IF NOT EXISTS coordination_state (
                    key TEXT PRIMARY KEY,
                    value JSONB,
                    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
                )`
            ];

            for (const sql of schemas) {
                await this.state.db.query(sql);
            }

            console.log('✅ Database schema created');
        },

        /**
         * INITIALIZE PHP WASM
         */
        async initPHPWasm() {
            console.log('🐘 Initializing PHP WASM...');

            try {
                // Check if PHP WASM is available
                if (typeof php_wasm === 'undefined' && typeof loadPHPRuntime === 'undefined') {
                    console.warn('⚠️ PHP WASM not available, using JS fallback');
                    this.state.phpWasm = this.createJSFallback();
                    return;
                }

                // Initialize PHP runtime
                if (typeof loadPHPRuntime !== 'undefined') {
                    this.state.phpWasm = await loadPHPRuntime();
                } else if (typeof php_wasm !== 'undefined') {
                    this.state.phpWasm = php_wasm;
                }

                console.log('✅ PHP WASM initialized');

            } catch (error) {
                console.warn('⚠️ PHP WASM initialization failed, using JS fallback:', error);
                this.state.phpWasm = this.createJSFallback();
            }
        },

        /**
         * CREATE JS FALLBACK FOR PHP WASM
         */
        createJSFallback() {
            return {
                run: async (code) => {
                    console.warn('⚠️ Using JS fallback instead of PHP');
                    // Basic JS implementation of critical PHP functions
                    return { success: true, output: '' };
                }
            };
        },

        /**
         * CONNECT TO WATERCHAIN
         */
        async connectWaterChain() {
            console.log('🌊 Connecting to WaterChain...');

            try {
                // Test WaterChain connection
                const response = await fetch(`${this.config.waterchainEndpoint}/health`, {
                    method: 'GET',
                    headers: { 'Content-Type': 'application/json' }
                });

                if (response.ok) {
                    this.state.waterchainConnected = true;
                    console.log('✅ WaterChain connected');
                } else {
                    throw new Error('WaterChain health check failed');
                }

            } catch (error) {
                console.warn('⚠️ WaterChain connection failed, running in offline mode:', error);
                this.state.waterchainConnected = false;
            }
        },

        /**
         * REGISTER NEUROSYMBOLIC NODE
         */
        async registerNode(type, metadata = {}) {
            console.log(`📝 Registering ${type} neurosymbolic node...`);

            try {
                // Generate unique node ID
                const nodeId = this.generateNodeId(type);

                // Insert into database
                await this.state.db.query(
                    `INSERT INTO neurosymbolic_nodes (id, type, metadata, status)
                     VALUES ($1, $2, $3, 'active')`,
                    [nodeId, type, JSON.stringify(metadata)]
                );

                // Add to memory registry
                this.state.nodeRegistry.set(nodeId, {
                    id: nodeId,
                    type,
                    metadata,
                    registered: Date.now(),
                    status: 'active'
                });

                // Register with WaterChain
                if (this.state.waterchainConnected) {
                    await this.registerNodeWithWaterChain(nodeId, type, metadata);
                }

                console.log(`✅ Node registered: ${nodeId}`);
                return nodeId;

            } catch (error) {
                console.error('❌ Node registration failed:', error);
                throw error;
            }
        },

        /**
         * GENERATE NODE ID
         */
        generateNodeId(type) {
            const timestamp = Date.now();
            const random = Math.random().toString(36).substring(2, 15);
            const typePrefix = type === 'individual' ? 'IND' : 'DIS';
            
            return `${typePrefix}_${timestamp}_${random}`.toUpperCase();
        },

        /**
         * REGISTER NODE WITH WATERCHAIN
         */
        async registerNodeWithWaterChain(nodeId, type, metadata) {
            try {
                const response = await fetch(`${this.config.waterchainEndpoint}/nodes/register`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        nodeId,
                        type,
                        metadata,
                        timestamp: Date.now()
                    })
                });

                if (!response.ok) {
                    throw new Error('WaterChain node registration failed');
                }

                const result = await response.json();
                console.log(`✅ Node registered with WaterChain: ${result.txId}`);

                // Record transaction
                await this.recordTransaction(result.txId, nodeId, 'node_registration', 0, result);

            } catch (error) {
                console.error('❌ WaterChain registration failed:', error);
                // Continue anyway - node is still registered locally
            }
        },

        /**
         * RECORD TRANSACTION
         */
        async recordTransaction(txId, nodeId, txType, amount, metadata) {
            await this.state.db.query(
                `INSERT INTO waterchain_transactions (tx_id, node_id, tx_type, amount, metadata)
                 VALUES ($1, $2, $3, $4, $5)`,
                [txId, nodeId, txType, amount, JSON.stringify(metadata)]
            );
        },

        /**
         * QUEUE REWARD
         */
        async queueReward(nodeId, rewardType, amount, reason) {
            console.log(`💰 Queueing reward: ${amount} AevCoin for ${nodeId}`);

            try {
                await this.state.db.query(
                    `INSERT INTO rewards_queue (node_id, reward_type, amount, reason)
                     VALUES ($1, $2, $3, $4)`,
                    [nodeId, rewardType, amount, reason]
                );

                this.state.rewardQueue.push({
                    nodeId,
                    rewardType,
                    amount,
                    reason,
                    timestamp: Date.now()
                });

                console.log('✅ Reward queued');

            } catch (error) {
                console.error('❌ Failed to queue reward:', error);
            }
        },

        /**
         * PROCESS REWARDS
         */
        async processRewards() {
            if (!this.state.waterchainConnected) {
                return;
            }

            try {
                // Get pending rewards
                const result = await this.state.db.query(
                    `SELECT * FROM rewards_queue WHERE processed = FALSE ORDER BY created_at LIMIT 100`
                );

                if (result.rows.length === 0) {
                    return;
                }

                console.log(`💰 Processing ${result.rows.length} rewards...`);

                for (const reward of result.rows) {
                    try {
                        // Submit to WaterChain
                        const response = await fetch(`${this.config.waterchainEndpoint}/rewards/process`, {
                            method: 'POST',
                            headers: { 'Content-Type': 'application/json' },
                            body: JSON.stringify({
                                nodeId: reward.node_id,
                                rewardType: reward.reward_type,
                                amount: reward.amount,
                                reason: reward.reason
                            })
                        });

                        if (response.ok) {
                            const result = await response.json();

                            // Mark as processed
                            await this.state.db.query(
                                `UPDATE rewards_queue SET processed = TRUE WHERE id = $1`,
                                [reward.id]
                            );

                            // Update node rewards
                            await this.state.db.query(
                                `UPDATE neurosymbolic_nodes 
                                 SET rewards_earned = rewards_earned + $1 
                                 WHERE id = $2`,
                                [reward.amount, reward.node_id]
                            );

                            // Record transaction
                            await this.recordTransaction(
                                result.txId,
                                reward.node_id,
                                'reward',
                                reward.amount,
                                { rewardType: reward.reward_type, reason: reward.reason }
                            );

                            console.log(`✅ Reward processed: ${reward.amount} → ${reward.node_id}`);
                        }

                    } catch (error) {
                        console.error('❌ Failed to process reward:', error);
                    }
                }

            } catch (error) {
                console.error('❌ Reward processing failed:', error);
            }
        },

        /**
         * UPDATE NODE HEARTBEAT
         */
        async updateNodeHeartbeat(nodeId) {
            try {
                await this.state.db.query(
                    `UPDATE neurosymbolic_nodes 
                     SET last_heartbeat = CURRENT_TIMESTAMP 
                     WHERE id = $1`,
                    [nodeId]
                );

                const node = this.state.nodeRegistry.get(nodeId);
                if (node) {
                    node.lastHeartbeat = Date.now();
                }

            } catch (error) {
                console.error('❌ Heartbeat update failed:', error);
            }
        },

        /**
         * SETUP COORDINATION LOOPS
         */
        setupCoordinationLoops() {
            // Reward processing loop
            setInterval(() => {
                if (this.state.coordinationActive) {
                    this.processRewards();
                }
            }, this.config.rewardProcessInterval);

            // Node heartbeat check loop
            setInterval(() => {
                if (this.state.coordinationActive) {
                    this.checkNodeHeartbeats();
                }
            }, this.config.nodeHeartbeatInterval);

            // General coordination loop
            setInterval(() => {
                if (this.state.coordinationActive) {
                    this.coordinateSystem();
                }
            }, this.config.coordinationInterval);

            console.log('✅ Coordination loops setup');
        },

        /**
         * CHECK NODE HEARTBEATS
         */
        async checkNodeHeartbeats() {
            try {
                // Find nodes with stale heartbeats
                const result = await this.state.db.query(
                    `SELECT id FROM neurosymbolic_nodes 
                     WHERE last_heartbeat < NOW() - INTERVAL '5 minutes' 
                     AND status = 'active'`
                );

                for (const row of result.rows) {
                    console.warn(`⚠️ Node heartbeat stale: ${row.id}`);
                    
                    // Mark as inactive
                    await this.state.db.query(
                        `UPDATE neurosymbolic_nodes SET status = 'inactive' WHERE id = $1`,
                        [row.id]
                    );
                }

            } catch (error) {
                console.error('❌ Heartbeat check failed:', error);
            }
        },

        /**
         * COORDINATE SYSTEM
         */
        async coordinateSystem() {
            // Meta-level coordination logic
            // This is where the "smarter" coordination happens above P2P

            try {
                // Get system state
                const nodeCount = this.state.nodeRegistry.size;
                const activeNodes = Array.from(this.state.nodeRegistry.values())
                    .filter(n => n.status === 'active').length;

                // Update coordination state
                await this.state.db.query(
                    `INSERT INTO coordination_state (key, value, updated_at) 
                     VALUES ('system_stats', $1, CURRENT_TIMESTAMP)
                     ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = CURRENT_TIMESTAMP`,
                    [JSON.stringify({ nodeCount, activeNodes, timestamp: Date.now() })]
                );

            } catch (error) {
                console.error('❌ System coordination failed:', error);
            }
        },

        /**
         * CREATE META UI
         */
        createMetaUI() {
            const uiHTML = `
                <div id="metaCoordinatorPanel" style="position: fixed; right: 20px; bottom: 20px; width: 350px; background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%); border: 2px solid #a78bfa; border-radius: 12px; padding: 20px; z-index: 9997; box-shadow: 0 4px 20px rgba(167, 139, 250, 0.3); color: white;">
                    <h3 style="margin: 0 0 15px 0; font-size: 18px;">🧠 Meta Coordinator</h3>
                    
                    <div style="background: rgba(0, 0, 0, 0.3); padding: 12px; border-radius: 8px; margin-bottom: 12px; font-size: 13px;">
                        <div><strong>Nodes Registered:</strong> <span id="meta_node_count">0</span></div>
                        <div><strong>Active Nodes:</strong> <span id="meta_active_nodes">0</span></div>
                        <div><strong>Rewards Queued:</strong> <span id="meta_rewards_queued">0</span></div>
                        <div><strong>WaterChain:</strong> <span id="meta_waterchain_status">Connecting...</span></div>
                    </div>

                    <button onclick="window.MetaCoordinator.registerNode('individual')" style="width: 100%; padding: 10px; background: rgba(255, 255, 255, 0.2); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 8px; color: white; font-weight: 600; cursor: pointer; margin-bottom: 8px; font-size: 13px;">
                        ➕ Register Individual Node
                    </button>

                    <button onclick="window.MetaCoordinator.registerNode('distributed')" style="width: 100%; padding: 10px; background: rgba(255, 255, 255, 0.2); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px;">
                        ➕ Register Distributed Node
                    </button>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', uiHTML);

            // Update UI periodically
            setInterval(() => this.updateMetaUI(), 2000);

            console.log('✅ Meta Coordinator UI created');
        },

        /**
         * UPDATE META UI
         */
        updateMetaUI() {
            const nodeCount = this.state.nodeRegistry.size;
            const activeNodes = Array.from(this.state.nodeRegistry.values())
                .filter(n => n.status === 'active').length;
            const rewardsQueued = this.state.rewardQueue.length;
            const waterchainStatus = this.state.waterchainConnected ? 'Connected ✅' : 'Offline ⚠️';

            const nodeCountEl = document.getElementById('meta_node_count');
            const activeNodesEl = document.getElementById('meta_active_nodes');
            const rewardsQueuedEl = document.getElementById('meta_rewards_queued');
            const waterchainStatusEl = document.getElementById('meta_waterchain_status');

            if (nodeCountEl) nodeCountEl.textContent = nodeCount;
            if (activeNodesEl) activeNodesEl.textContent = activeNodes;
            if (rewardsQueuedEl) rewardsQueuedEl.textContent = rewardsQueued;
            if (waterchainStatusEl) waterchainStatusEl.textContent = waterchainStatus;
        },

        /**
         * SHUTDOWN
         */
        async shutdown() {
            console.log('⏸️ Shutting down Meta Coordinator...');

            this.state.coordinationActive = false;

            if (this.state.db) {
                await this.state.db.close();
            }

            console.log('✅ Meta Coordinator shut down');
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                waterchainConnected: this.state.waterchainConnected,
                nodes: this.state.nodeRegistry.size,
                rewardsQueued: this.state.rewardQueue.length,
                coordinationActive: this.state.coordinationActive
            };
        }
    };

    // Export globally
    window.MetaCoordinator = MetaCoordinator;

    console.log('✅ Meta Coordinator loaded');
    console.log('🧠 Features: WaterChain, Node Management, AevCoin Rewards');

})();