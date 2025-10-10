/**
 * AEVOV COMPREHENSIVE INTEGRATION
 * Master integration file that coordinates all system components
 * 
 * INTEGRATES:
 * - Mode Switcher (Meta/Master/Client)
 * - MeshCore Client
 * - Multi-Storage (13 providers)
 * - Local Inference Engine
 * - AevCoin Rewards
 * - NLP Enhancement
 * - Context Buttons
 * - All existing systems
 */

(function() {
    'use strict';

    console.log('🌐 Loading Comprehensive Integration System...');

    const ComprehensiveIntegration = {
        version: '2.0.0',

        state: {
            initialized: false,
            components: new Map(),
            integrationStatus: {},
            healthCheck: {
                lastCheck: null,
                healthy: false,
                issues: []
            }
        },

        // Component registry
        componentRegistry: {
            // Core systems
            'ModeSwitcher': { required: true, dependency: null },
            'MetaCoordinator': { required: false, dependency: 'ModeSwitcher' },
            'MasterOrchestrator': { required: true, dependency: null },
            'ClientEngine': { required: false, dependency: 'ModeSwitcher' },
            'APIGateway': { required: false, dependency: 'ClientEngine' },
            
            // MeshCore
            'MeshCoreClient': { required: false, dependency: null },
            
            // Storage
            'MultiStorageManager': { required: true, dependency: null },
            'CubbitManager': { required: false, dependency: 'MultiStorageManager' },
            'CloudProvidersUI': { required: false, dependency: 'MultiStorageManager' },
            
            // AI/ML
            'LocalInferenceEngine': { required: false, dependency: null },
            'NeuroArchitect': { required: false, dependency: null },
            'NeuralInterfaceNLP': { required: false, dependency: null },
            
            // Rewards
            'AevCoinIntegration': { required: false, dependency: null },
            
            // UI Enhancements
            'ContextButtonsSystem': { required: false, dependency: null },
            'UnifiedDragDrop': { required: true, dependency: null }
        },

        /**
         * INITIALIZE COMPREHENSIVE INTEGRATION
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ Comprehensive Integration already initialized');
                return;
            }

            console.log('⚡ Initializing Comprehensive Integration...');
            console.log('═'.repeat(60));

            try {
                // Phase 1: Detect components
                await this.detectComponents();

                // Phase 2: Validate dependencies
                await this.validateDependencies();

                // Phase 3: Initialize integration bridges
                await this.initializeIntegrationBridges();

                // Phase 4: Setup cross-component communication
                await this.setupCommunication();

                // Phase 5: Health check
                await this.performHealthCheck();

                // Phase 6: Create master control panel
                this.createMasterControlPanel();

                this.state.initialized = true;
                console.log('═'.repeat(60));
                console.log('✅ Comprehensive Integration Ready!');
                console.log(`📊 Components integrated: ${this.state.components.size}`);

                // Notify system
                window.dispatchEvent(new CustomEvent('ComprehensiveIntegrationReady'));

            } catch (error) {
                console.error('❌ Comprehensive Integration failed:', error);
                throw error;
            }
        },

        /**
         * DETECT COMPONENTS
         */
        async detectComponents() {
            console.log('🔍 Phase 1: Detecting Components...');

            for (const [name, config] of Object.entries(this.componentRegistry)) {
                if (window[name]) {
                    this.state.components.set(name, {
                        name,
                        instance: window[name],
                        status: 'detected',
                        required: config.required,
                        dependency: config.dependency
                    });
                    console.log(`  ✓ ${name} detected`);
                } else if (config.required) {
                    console.error(`  ✗ ${name} REQUIRED but not found!`);
                    this.state.healthCheck.issues.push(`Required component ${name} missing`);
                } else {
                    console.log(`  ⊘ ${name} not available (optional)`);
                }
            }

            console.log(`✅ Detection complete: ${this.state.components.size} components found`);
        },

        /**
         * VALIDATE DEPENDENCIES
         */
        async validateDependencies() {
            console.log('🔗 Phase 2: Validating Dependencies...');

            for (const [name, component] of this.state.components) {
                if (component.dependency) {
                    if (!this.state.components.has(component.dependency)) {
                        console.warn(`  ⚠️ ${name} depends on ${component.dependency} (missing)`);
                        component.status = 'dependency_missing';
                    } else {
                        console.log(`  ✓ ${name} → ${component.dependency}`);
                        component.status = 'dependencies_met';
                    }
                } else {
                    component.status = 'independent';
                }
            }

            console.log('✅ Dependency validation complete');
        },

        /**
         * INITIALIZE INTEGRATION BRIDGES
         */
        async initializeIntegrationBridges() {
            console.log('🌉 Phase 3: Initializing Integration Bridges...');

            // Bridge 1: MeshCore ↔ Multi-Storage
            if (this.hasComponents('MeshCoreClient', 'MultiStorageManager')) {
                this.bridgeMeshCoreStorage();
            }

            // Bridge 2: Local Inference ↔ NLP
            if (this.hasComponents('LocalInferenceEngine', 'NeuralInterfaceNLP')) {
                this.bridgeInferenceNLP();
            }

            // Bridge 3: AevCoin ↔ All reward-generating components
            if (this.has('AevCoinIntegration')) {
                this.bridgeAevCoinRewards();
            }

            // Bridge 4: Mode Switcher ↔ All coordinators
            if (this.has('ModeSwitcher')) {
                this.bridgeModeCoordinators();
            }

            // Bridge 5: API Gateway ↔ Master/Meta systems
            if (this.has('APIGateway')) {
                this.bridgeAPIGateway();
            }

            console.log('✅ Integration bridges initialized');
        },

        /**
         * BRIDGE: MeshCore ↔ Multi-Storage
         */
        bridgeMeshCoreStorage() {
            console.log('  🌉 MeshCore ↔ Multi-Storage bridge');

            const meshcore = this.get('MeshCoreClient');
            const storage = this.get('MultiStorageManager');

            if (!meshcore || !storage) return;

            // Listen for MeshCore data transfers
            window.addEventListener('MeshCoreDataTransfer', (event) => {
                // Coordinate with storage system
                storage.instance.handleMeshCoreData(event.detail);
            });

            // Register MeshCore as storage participant
            if (storage.instance.registerStorageProvider) {
                storage.instance.registerStorageProvider('meshcore', {
                    provider: meshcore.instance,
                    capabilities: ['distributed', 'p2p']
                });
            }
        },

        /**
         * BRIDGE: Inference ↔ NLP
         */
        bridgeInferenceNLP() {
            console.log('  🌉 Inference ↔ NLP bridge');

            const inference = this.get('LocalInferenceEngine');
            const nlp = this.get('NeuralInterfaceNLP');

            if (!inference || !nlp) return;

            // NLP preprocessing for inference
            const originalExecute = inference.instance.execute;
            inference.instance.execute = async function(modelPath, input, options) {
                // Preprocess with NLP if text input
                if (typeof input === 'string' && nlp.instance.state.initialized) {
                    const nlpResult = await nlp.instance.processText(input);
                    options = options || {};
                    options.nlpContext = nlpResult;
                }

                return originalExecute.call(this, modelPath, input, options);
            };
        },

        /**
         * BRIDGE: AevCoin ↔ Rewards
         */
        bridgeAevCoinRewards() {
            console.log('  🌉 AevCoin ↔ Rewards bridge');

            const aevcoin = this.get('AevCoinIntegration');
            if (!aevcoin) return;

            // Bridge with MeshCore rewards
            if (this.has('MeshCoreClient')) {
                window.addEventListener('MeshCoreReward', (event) => {
                    aevcoin.instance.addReward({
                        type: 'meshcore_contribution',
                        amount: event.detail.amount,
                        description: event.detail.description,
                        timestamp: Date.now()
                    });
                });
            }

            // Bridge with Neuro Architect
            if (this.has('NeuroArchitect')) {
                window.addEventListener('ModelEvolved', (event) => {
                    window.dispatchEvent(new CustomEvent('ModelImproved', {
                        detail: { modelName: event.detail.modelName }
                    }));
                });
            }

            // Bridge with Meta Coordinator
            if (this.has('MetaCoordinator')) {
                const meta = this.get('MetaCoordinator');
                // Sync rewards with WaterChain
                setInterval(async () => {
                    if (meta.instance.state.waterchainConnected && aevcoin.instance.state.pendingRewards.length > 0) {
                        await aevcoin.instance.processPendingRewards();
                    }
                }, 30000); // Every 30 seconds
            }
        },

        /**
         * BRIDGE: Mode Coordinators
         */
        bridgeModeCoordinators() {
            console.log('  🌉 Mode Coordinators bridge');

            const modeSwitcher = this.get('ModeSwitcher');
            if (!modeSwitcher) return;

            // Listen for mode changes
            window.addEventListener('AevovModeChanged', (event) => {
                console.log(`🔄 Mode changed to: ${event.detail.mode}`);

                // Notify all components of mode change
                for (const [name, component] of this.state.components) {
                    if (component.instance.onModeChange) {
                        component.instance.onModeChange(event.detail.mode);
                    }
                }
            });
        },

        /**
         * BRIDGE: API Gateway
         */
        bridgeAPIGateway() {
            console.log('  🌉 API Gateway bridge');

            const api = this.get('APIGateway');
            if (!api) return;

            // Register all available systems with API
            this.state.components.forEach((component, name) => {
                if (component.instance.registerWithAPI) {
                    component.instance.registerWithAPI(api.instance);
                }
            });
        },

        /**
         * SETUP CROSS-COMPONENT COMMUNICATION
         */
        async setupCommunication() {
            console.log('📡 Phase 4: Setting up Cross-Component Communication...');

            // Central event bus
            window.AevovEventBus = {
                emit: (event, data) => {
                    window.dispatchEvent(new CustomEvent(event, { detail: data }));
                },
                on: (event, handler) => {
                    window.addEventListener(event, handler);
                },
                off: (event, handler) => {
                    window.removeEventListener(event, handler);
                }
            };

            console.log('✅ Event bus ready');
        },

        /**
         * PERFORM HEALTH CHECK
         */
        async performHealthCheck() {
            console.log('🏥 Phase 5: Performing Health Check...');

            this.state.healthCheck.lastCheck = Date.now();
            this.state.healthCheck.issues = [];

            // Check each component
            for (const [name, component] of this.state.components) {
                try {
                    if (component.instance.getStatus) {
                        const status = component.instance.getStatus();
                        
                        if (status.initialized === false) {
                            this.state.healthCheck.issues.push(`${name} not initialized`);
                        }

                        console.log(`  ✓ ${name}: ${JSON.stringify(status)}`);
                    } else {
                        console.log(`  ⊘ ${name}: no status method`);
                    }
                } catch (error) {
                    this.state.healthCheck.issues.push(`${name}: ${error.message}`);
                    console.error(`  ✗ ${name}:`, error);
                }
            }

            this.state.healthCheck.healthy = this.state.healthCheck.issues.length === 0;

            if (this.state.healthCheck.healthy) {
                console.log('✅ Health check passed');
            } else {
                console.warn(`⚠️ Health check found ${this.state.healthCheck.issues.length} issue(s)`);
                this.state.healthCheck.issues.forEach(issue => console.warn(`  - ${issue}`));
            }
        },

        /**
         * CREATE MASTER CONTROL PANEL
         */
        createMasterControlPanel() {
            const panelHTML = `
                <div id="masterControlPanel" style="position: fixed; left: 50%; top: 20px; transform: translateX(-50%); background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #00d4ff; border-radius: 15px; padding: 15px 25px; z-index: 99999; box-shadow: 0 10px 50px rgba(0, 212, 255, 0.5); display: flex; align-items: center; gap: 20px;">
                    
                    <div style="color: white; font-weight: 700; font-size: 16px;">
                        🌐 AEVOV System
                    </div>

                    <div style="height: 30px; width: 1px; background: rgba(255,255,255,0.2);"></div>

                    <div style="display: flex; align-items: center; gap: 10px;">
                        <div style="width: 10px; height: 10px; border-radius: 50%; background: ${this.state.healthCheck.healthy ? '#00ff88' : '#ff6b6b'}; box-shadow: 0 0 10px ${this.state.healthCheck.healthy ? '#00ff88' : '#ff6b6b'};"></div>
                        <span style="color: white; font-size: 13px; font-weight: 600;" id="masterStatus">${this.state.healthCheck.healthy ? 'Healthy' : 'Issues Detected'}</span>
                    </div>

                    <div style="height: 30px; width: 1px; background: rgba(255,255,255,0.2);"></div>

                    <div style="color: rgba(255,255,255,0.7); font-size: 12px;">
                        <span id="masterComponents">${this.state.components.size}</span> Components
                    </div>

                    <button onclick="window.ComprehensiveIntegration.showSystemDashboard()" style="padding: 8px 16px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: none; border-radius: 6px; color: white; font-weight: 600; cursor: pointer; font-size: 12px;">
                        📊 Dashboard
                    </button>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', panelHTML);

            // Update periodically
            setInterval(() => this.updateMasterControlPanel(), 5000);

            console.log('✅ Master control panel created');
        },

        /**
         * UPDATE MASTER CONTROL PANEL
         */
        updateMasterControlPanel() {
            const statusEl = document.getElementById('masterStatus');
            const componentsEl = document.getElementById('masterComponents');

            if (statusEl) statusEl.textContent = this.state.healthCheck.healthy ? 'Healthy' : 'Issues Detected';
            if (componentsEl) componentsEl.textContent = this.state.components.size;
        },

        /**
         * SHOW SYSTEM DASHBOARD
         */
        showSystemDashboard() {
            let dashboard = '';

            dashboard += '═'.repeat(60) + '\n';
            dashboard += 'AEVOV SYSTEM DASHBOARD\n';
            dashboard += '═'.repeat(60) + '\n\n';

            dashboard += `Status: ${this.state.healthCheck.healthy ? '✅ Healthy' : '⚠️ Issues Detected'}\n`;
            dashboard += `Components: ${this.state.components.size} integrated\n`;
            dashboard += `Last Check: ${new Date(this.state.healthCheck.lastCheck).toLocaleTimeString()}\n\n`;

            dashboard += 'COMPONENTS:\n';
            dashboard += '─'.repeat(60) + '\n';

            for (const [name, component] of this.state.components) {
                const status = component.instance.getStatus ? component.instance.getStatus() : { initialized: 'unknown' };
                dashboard += `${name}:\n`;
                dashboard += `  Status: ${component.status}\n`;
                dashboard += `  Initialized: ${status.initialized}\n`;
                dashboard += `  Required: ${component.required}\n\n`;
            }

            if (this.state.healthCheck.issues.length > 0) {
                dashboard += '\nISSUES:\n';
                dashboard += '─'.repeat(60) + '\n';
                this.state.healthCheck.issues.forEach(issue => {
                    dashboard += `  • ${issue}\n`;
                });
            }

            console.log(dashboard);
            alert('System dashboard logged to console (F12)');
        },

        /**
         * HELPER: Has components
         */
        hasComponents(...names) {
            return names.every(name => this.state.components.has(name));
        },

        /**
         * HELPER: Has component
         */
        has(name) {
            return this.state.components.has(name);
        },

        /**
         * HELPER: Get component
         */
        get(name) {
            return this.state.components.get(name);
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                components: this.state.components.size,
                healthy: this.state.healthCheck.healthy,
                issues: this.state.healthCheck.issues.length
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            // Give other components time to load
            setTimeout(() => {
                ComprehensiveIntegration.init();
            }, 2000);
        });
    } else {
        setTimeout(() => {
            ComprehensiveIntegration.init();
        }, 2000);
    }

    // Export globally
    window.ComprehensiveIntegration = ComprehensiveIntegration;

    console.log('✅ Comprehensive Integration System loaded');
    console.log('🌐 Features: Cross-component bridges, Health checks, Event bus, Master control');

})();