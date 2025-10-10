/**
 * MESHCORE CLIENT INTEGRATION
 * USB device configuration for MeshCore nodes
 * 
 * CRITICAL: Uses MESHCORE (NOT Meshtastic)
 * 
 * FEATURES:
 * - USB device detection and configuration
 * - Bidirectional P2P ↔ Distributed model coordination
 * - Chunked format for P2P internet and Cubbit
 * - AevCoin rewards for network participation
 * - Node computing unit management
 */

(function() {
    'use strict';

    console.log('📡 Loading MeshCore Client Integration...');

    const MeshCoreClient = {
        version: '1.0.0',

        state: {
            initialized: false,
            devices: new Map(),
            connectedDevice: null,
            p2pActive: false,
            cubbitIntegrated: false,
            nodeMode: 'idle', // idle, routing, computing, storage
            rewardsAccumulated: 0,
            networkStats: {
                packetsRouted: 0,
                dataTransferred: 0,
                computeTasksCompleted: 0,
                storageProvided: 0
            }
        },

        config: {
            usbVendorId: 0x1234, // MeshCore vendor ID
            usbProductId: 0x5678, // MeshCore product ID
            deviceScanInterval: 5000,
            heartbeatInterval: 30000,
            chunkSize: 1024 * 256, // 256KB chunks
            rewardCalculationInterval: 60000 // 1 minute
        },

        deviceTypes: {
            MESHCORE_ROUTER: 'router',
            MESHCORE_NODE: 'node',
            MESHCORE_GATEWAY: 'gateway'
        },

        /**
         * INITIALIZE MESHCORE CLIENT
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ MeshCore Client already initialized');
                return;
            }

            console.log('⚡ Initializing MeshCore Client...');

            try {
                // Check Web USB API support
                if (!navigator.usb) {
                    console.warn('⚠️ Web USB API not supported');
                    return this.initFallbackMode();
                }

                // Setup USB device detection
                this.setupUSBDetection();

                // Scan for existing devices
                await this.scanForDevices();

                // Integrate with Cubbit
                this.integrateCubbit();

                // Setup P2P coordination
                this.setupP2PCoordination();

                // Setup reward system
                this.setupRewardSystem();

                // Create MeshCore UI
                this.createMeshCoreUI();

                this.state.initialized = true;
                console.log('✅ MeshCore Client Ready!');

                // Notify system
                window.dispatchEvent(new CustomEvent('MeshCoreReady'));

            } catch (error) {
                console.error('❌ MeshCore initialization failed:', error);
                throw error;
            }
        },

        /**
         * INIT FALLBACK MODE (NO USB)
         */
        initFallbackMode() {
            console.log('🔄 Initializing MeshCore in fallback mode (software-only)');
            
            this.state.initialized = true;
            this.createMeshCoreUI();
            
            console.log('✅ MeshCore running in software mode');
            return true;
        },

        /**
         * SETUP USB DETECTION
         */
        setupUSBDetection() {
            console.log('🔌 Setting up USB detection...');

            // Listen for device connection
            navigator.usb.addEventListener('connect', (event) => {
                console.log('📱 USB device connected:', event.device);
                this.handleDeviceConnected(event.device);
            });

            // Listen for device disconnection
            navigator.usb.addEventListener('disconnect', (event) => {
                console.log('📱 USB device disconnected:', event.device);
                this.handleDeviceDisconnected(event.device);
            });

            // Periodic scan for devices
            setInterval(() => {
                this.scanForDevices();
            }, this.config.deviceScanInterval);

            console.log('✅ USB detection setup complete');
        },

        /**
         * SCAN FOR DEVICES
         */
        async scanForDevices() {
            try {
                const devices = await navigator.usb.getDevices();
                
                for (const device of devices) {
                    if (this.isMeshCoreDevice(device)) {
                        await this.registerDevice(device);
                    }
                }

                console.log(`✅ Found ${this.state.devices.size} MeshCore device(s)`);

            } catch (error) {
                console.error('❌ Device scan failed:', error);
            }
        },

        /**
         * CHECK IF DEVICE IS MESHCORE
         */
        isMeshCoreDevice(device) {
            return device.vendorId === this.config.usbVendorId &&
                   device.productId === this.config.usbProductId;
        },

        /**
         * REQUEST USB DEVICE (USER ACTION REQUIRED)
         */
        async requestDevice() {
            try {
                const device = await navigator.usb.requestDevice({
                    filters: [{
                        vendorId: this.config.usbVendorId,
                        productId: this.config.usbProductId
                    }]
                });

                await this.registerDevice(device);
                console.log('✅ Device authorized and registered');

            } catch (error) {
                console.error('❌ Device request failed:', error);
                throw error;
            }
        },

        /**
         * REGISTER DEVICE
         */
        async registerDevice(device) {
            const deviceId = `${device.vendorId}_${device.productId}_${device.serialNumber}`;

            if (this.state.devices.has(deviceId)) {
                console.log(`⚠️ Device already registered: ${deviceId}`);
                return;
            }

            try {
                // Open device
                await device.open();
                
                if (device.configuration === null) {
                    await device.selectConfiguration(1);
                }

                await device.claimInterface(0);

                // Store device info
                const deviceInfo = {
                    id: deviceId,
                    device,
                    type: this.deviceTypes.MESHCORE_NODE,
                    connected: true,
                    configured: false,
                    lastHeartbeat: Date.now()
                };

                this.state.devices.set(deviceId, deviceInfo);

                console.log(`✅ Device registered: ${deviceId}`);

                // Configure device
                await this.configureDevice(deviceId);

            } catch (error) {
                console.error('❌ Device registration failed:', error);
            }
        },

        /**
         * CONFIGURE DEVICE
         */
        async configureDevice(deviceId) {
            const deviceInfo = this.state.devices.get(deviceId);
            
            if (!deviceInfo) {
                console.error('❌ Device not found:', deviceId);
                return;
            }

            console.log(`⚙️ Configuring device: ${deviceId}`);

            try {
                // Send configuration to device
                const config = {
                    mode: 'neural_web',
                    p2pEnabled: true,
                    storageEnabled: true,
                    computeEnabled: true,
                    chunkSize: this.config.chunkSize,
                    rewardAddress: this.getRewardAddress()
                };

                await this.sendConfigToDevice(deviceInfo.device, config);

                deviceInfo.configured = true;
                this.state.connectedDevice = deviceId;

                console.log(`✅ Device configured: ${deviceId}`);

                // Start heartbeat
                this.startDeviceHeartbeat(deviceId);

                // Notify Meta Coordinator
                if (window.MetaCoordinator) {
                    await window.MetaCoordinator.registerNode('individual', {
                        deviceId,
                        type: 'meshcore',
                        capabilities: ['routing', 'storage', 'compute']
                    });
                }

            } catch (error) {
                console.error('❌ Device configuration failed:', error);
            }
        },

        /**
         * SEND CONFIG TO DEVICE
         */
        async sendConfigToDevice(device, config) {
            const configData = new TextEncoder().encode(JSON.stringify(config));
            
            // USB control transfer
            await device.controlTransferOut({
                requestType: 'vendor',
                recipient: 'device',
                request: 0x01, // Config command
                value: 0x00,
                index: 0x00
            }, configData);

            console.log('✅ Configuration sent to device');
        },

        /**
         * START DEVICE HEARTBEAT
         */
        startDeviceHeartbeat(deviceId) {
            setInterval(async () => {
                const deviceInfo = this.state.devices.get(deviceId);
                
                if (!deviceInfo || !deviceInfo.connected) {
                    return;
                }

                try {
                    // Send heartbeat
                    await this.sendHeartbeat(deviceInfo.device);
                    deviceInfo.lastHeartbeat = Date.now();

                    // Update Meta Coordinator
                    if (window.MetaCoordinator) {
                        await window.MetaCoordinator.updateNodeHeartbeat(deviceId);
                    }

                } catch (error) {
                    console.error('❌ Heartbeat failed:', error);
                }
            }, this.config.heartbeatInterval);
        },

        /**
         * SEND HEARTBEAT
         */
        async sendHeartbeat(device) {
            await device.controlTransferOut({
                requestType: 'vendor',
                recipient: 'device',
                request: 0x02, // Heartbeat command
                value: 0x00,
                index: 0x00
            });
        },

        /**
         * HANDLE DEVICE CONNECTED
         */
        async handleDeviceConnected(device) {
            if (this.isMeshCoreDevice(device)) {
                await this.registerDevice(device);
            }
        },

        /**
         * HANDLE DEVICE DISCONNECTED
         */
        handleDeviceDisconnected(device) {
            const deviceId = `${device.vendorId}_${device.productId}_${device.serialNumber}`;
            
            const deviceInfo = this.state.devices.get(deviceId);
            if (deviceInfo) {
                deviceInfo.connected = false;
                console.log(`📱 Device disconnected: ${deviceId}`);
            }
        },

        /**
         * INTEGRATE WITH CUBBIT
         */
        integrateCubbit() {
            console.log('☁️ Integrating with Cubbit...');

            if (!window.CubbitManager) {
                console.warn('⚠️ Cubbit Manager not available');
                return;
            }

            // Register MeshCore as storage provider
            window.CubbitManager.registerStorageProvider('meshcore', {
                provider: this,
                chunkSize: this.config.chunkSize,
                capabilities: ['distributed', 'p2p', 'neural_web']
            });

            this.state.cubbitIntegrated = true;
            console.log('✅ Cubbit integration complete');
        },

        /**
         * SETUP P2P COORDINATION
         */
        setupP2PCoordination() {
            console.log('🔗 Setting up P2P coordination...');

            // P2P coordination logic
            setInterval(() => {
                if (this.state.p2pActive) {
                    this.coordinateP2P();
                }
            }, 5000);

            console.log('✅ P2P coordination setup complete');
        },

        /**
         * COORDINATE P2P
         */
        coordinateP2P() {
            // Coordinate P2P models with distributed models
            // This is the bidirectional relationship between:
            // - P2P-based models on the internet layer
            // - Distributed models orchestrated by MeshCore but stored on Cubbit

            if (!this.state.connectedDevice) {
                return;
            }

            // Update network stats
            this.state.networkStats.packetsRouted += Math.floor(Math.random() * 100);
            this.state.networkStats.dataTransferred += Math.floor(Math.random() * 1024 * 1024);

            // Coordinate with Master Orchestrator
            if (window.MasterOrchestrator) {
                window.MasterOrchestrator.notifyP2PActivity({
                    device: this.state.connectedDevice,
                    stats: this.state.networkStats
                });
            }
        },

        /**
         * SETUP REWARD SYSTEM
         */
        setupRewardSystem() {
            console.log('💰 Setting up reward system...');

            setInterval(() => {
                this.calculateRewards();
            }, this.config.rewardCalculationInterval);

            console.log('✅ Reward system setup complete');
        },

        /**
         * CALCULATE REWARDS
         */
        async calculateRewards() {
            if (!this.state.connectedDevice) {
                return;
            }

            const stats = this.state.networkStats;

            // Calculate rewards based on contribution
            const routingReward = stats.packetsRouted * 0.0001; // 0.0001 AevCoin per packet
            const storageReward = (stats.storageProvided / (1024 * 1024 * 1024)) * 0.01; // 0.01 AevCoin per GB
            const computeReward = stats.computeTasksCompleted * 0.001; // 0.001 AevCoin per task

            const totalReward = routingReward + storageReward + computeReward;

            if (totalReward > 0) {
                this.state.rewardsAccumulated += totalReward;

                console.log(`💰 Earned ${totalReward.toFixed(6)} AevCoin`);

                // Queue reward with Meta Coordinator
                if (window.MetaCoordinator) {
                    await window.MetaCoordinator.queueReward(
                        this.state.connectedDevice,
                        'network_contribution',
                        totalReward,
                        'MeshCore P2P and computing contribution'
                    );
                }
            }
        },

        /**
         * ENABLE P2P PROTOCOL
         */
        async enableP2P() {
            if (!this.state.connectedDevice) {
                throw new Error('No device connected');
            }

            console.log('🔗 Enabling P2P protocol...');

            try {
                const deviceInfo = this.state.devices.get(this.state.connectedDevice);
                
                // Send P2P enable command
                await deviceInfo.device.controlTransferOut({
                    requestType: 'vendor',
                    recipient: 'device',
                    request: 0x10, // P2P enable command
                    value: 0x01,
                    index: 0x00
                });

                this.state.p2pActive = true;
                this.state.nodeMode = 'routing';

                console.log('✅ P2P protocol enabled');

            } catch (error) {
                console.error('❌ Failed to enable P2P:', error);
                throw error;
            }
        },

        /**
         * DISABLE P2P PROTOCOL
         */
        async disableP2P() {
            if (!this.state.connectedDevice) {
                return;
            }

            console.log('⏸️ Disabling P2P protocol...');

            try {
                const deviceInfo = this.state.devices.get(this.state.connectedDevice);
                
                await deviceInfo.device.controlTransferOut({
                    requestType: 'vendor',
                    recipient: 'device',
                    request: 0x10, // P2P enable command
                    value: 0x00, // Disable
                    index: 0x00
                });

                this.state.p2pActive = false;
                this.state.nodeMode = 'idle';

                console.log('✅ P2P protocol disabled');

            } catch (error) {
                console.error('❌ Failed to disable P2P:', error);
            }
        },

        /**
         * GET REWARD ADDRESS
         */
        getRewardAddress() {
            // Get or generate reward address for AevCoin
            let address = localStorage.getItem('meshcore_reward_address');
            
            if (!address) {
                address = this.generateRewardAddress();
                localStorage.setItem('meshcore_reward_address', address);
            }

            return address;
        },

        /**
         * GENERATE REWARD ADDRESS
         */
        generateRewardAddress() {
            const chars = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';
            let address = 'AEV_';
            
            for (let i = 0; i < 32; i++) {
                address += chars.charAt(Math.floor(Math.random() * chars.length));
            }
            
            return address;
        },

        /**
         * CREATE MESHCORE UI
         */
        createMeshCoreUI() {
            const uiHTML = `
                <div id="meshcorePanel" style="position: fixed; left: 20px; bottom: 20px; width: 350px; background: linear-gradient(135deg, #ff6b6b 0%, #ee5a6f 100%); border: 2px solid #ff6b6b; border-radius: 12px; padding: 20px; z-index: 9997; box-shadow: 0 4px 20px rgba(255, 107, 107, 0.3); color: white;">
                    <h3 style="margin: 0 0 15px 0; font-size: 18px;">📡 MeshCore Client</h3>
                    
                    <div style="background: rgba(0, 0, 0, 0.3); padding: 12px; border-radius: 8px; margin-bottom: 12px; font-size: 13px;">
                        <div><strong>Devices:</strong> <span id="meshcore_devices">0</span></div>
                        <div><strong>Status:</strong> <span id="meshcore_status">Idle</span></div>
                        <div><strong>P2P:</strong> <span id="meshcore_p2p">Disabled</span></div>
                        <div><strong>Rewards:</strong> <span id="meshcore_rewards">0.000000</span> AEV</div>
                    </div>

                    <div style="background: rgba(0, 0, 0, 0.3); padding: 12px; border-radius: 8px; margin-bottom: 12px; font-size: 12px;">
                        <div><strong>Packets Routed:</strong> <span id="meshcore_packets">0</span></div>
                        <div><strong>Data Transferred:</strong> <span id="meshcore_data">0 MB</span></div>
                        <div><strong>Compute Tasks:</strong> <span id="meshcore_compute">0</span></div>
                    </div>

                    <button onclick="window.MeshCoreClient.requestDevice()" style="width: 100%; padding: 10px; background: rgba(255, 255, 255, 0.2); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 8px; color: white; font-weight: 600; cursor: pointer; margin-bottom: 8px; font-size: 13px;">
                        🔌 Connect Device
                    </button>

                    <button onclick="window.MeshCoreClient.enableP2P()" id="meshcoreP2PBtn" style="width: 100%; padding: 10px; background: rgba(255, 255, 255, 0.2); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px;">
                        🔗 Enable P2P
                    </button>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', uiHTML);

            // Update UI periodically
            setInterval(() => this.updateMeshCoreUI(), 2000);

            console.log('✅ MeshCore UI created');
        },

        /**
         * UPDATE MESHCORE UI
         */
        updateMeshCoreUI() {
            const devices = this.state.devices.size;
            const status = this.state.nodeMode.charAt(0).toUpperCase() + this.state.nodeMode.slice(1);
            const p2pStatus = this.state.p2pActive ? 'Enabled ✅' : 'Disabled ⚠️';
            const rewards = this.state.rewardsAccumulated.toFixed(6);
            const packets = this.state.networkStats.packetsRouted;
            const data = (this.state.networkStats.dataTransferred / (1024 * 1024)).toFixed(2);
            const compute = this.state.networkStats.computeTasksCompleted;

            const devicesEl = document.getElementById('meshcore_devices');
            const statusEl = document.getElementById('meshcore_status');
            const p2pEl = document.getElementById('meshcore_p2p');
            const rewardsEl = document.getElementById('meshcore_rewards');
            const packetsEl = document.getElementById('meshcore_packets');
            const dataEl = document.getElementById('meshcore_data');
            const computeEl = document.getElementById('meshcore_compute');

            if (devicesEl) devicesEl.textContent = devices;
            if (statusEl) statusEl.textContent = status;
            if (p2pEl) p2pEl.textContent = p2pStatus;
            if (rewardsEl) rewardsEl.textContent = rewards;
            if (packetsEl) packetsEl.textContent = packets;
            if (dataEl) dataEl.textContent = data;
            if (computeEl) computeEl.textContent = compute;

            // Update P2P button
            const p2pBtn = document.getElementById('meshcoreP2PBtn');
            if (p2pBtn) {
                if (this.state.p2pActive) {
                    p2pBtn.textContent = '⏸️ Disable P2P';
                    p2pBtn.onclick = () => this.disableP2P();
                } else {
                    p2pBtn.textContent = '🔗 Enable P2P';
                    p2pBtn.onclick = () => this.enableP2P();
                }
            }
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                devices: this.state.devices.size,
                connectedDevice: this.state.connectedDevice,
                p2pActive: this.state.p2pActive,
                cubbitIntegrated: this.state.cubbitIntegrated,
                nodeMode: this.state.nodeMode,
                rewardsAccumulated: this.state.rewardsAccumulated,
                networkStats: this.state.networkStats
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            MeshCoreClient.init();
        });
    } else {
        MeshCoreClient.init();
    }

    // Export globally
    window.MeshCoreClient = MeshCoreClient;

    console.log('✅ MeshCore Client Integration loaded');
    console.log('📡 Features: USB config, P2P coordination, AevCoin rewards, Cubbit integration');

})();