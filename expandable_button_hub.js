/**
 * EXPANDABLE BUTTON HUB SYSTEM
 * Central hub for all new features with expandable UI
 * 
 * FEATURES:
 * - Expandable button that shows all feature buttons
 * - Each button opens its respective modal
 * - Smooth animations
 * - Categorized by feature type
 * - Quick access to all new components
 */

(function() {
    'use strict';

    console.log('🎛️ Loading Expandable Button Hub System...');

    const ExpandableButtonHub = {
        version: '1.0.0',

        state: {
            initialized: false,
            expanded: false,
            buttons: []
        },

        /**
         * INITIALIZE
         */
        init() {
            if (this.state.initialized) {
                console.warn('⚠️ Button Hub already initialized');
                return;
            }

            console.log('⚡ Initializing Expandable Button Hub...');

            try {
                // Create main hub button
                this.createMainButton();

                // Create expandable panel
                this.createExpandablePanel();

                // Register all features
                this.registerFeatures();

                this.state.initialized = true;
                console.log('✅ Expandable Button Hub Ready!');

            } catch (error) {
                console.error('❌ Button Hub initialization failed:', error);
                throw error;
            }
        },

        /**
         * CREATE MAIN BUTTON
         */
        createMainButton() {
            const buttonHTML = `
                <button id="mainFeatureHubBtn" onclick="window.ExpandableButtonHub.toggle()" style="position: fixed; right: 20px; top: 50%; transform: translateY(-50%); width: 60px; height: 60px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: 3px solid rgba(0, 212, 255, 0.5); border-radius: 50%; color: white; font-size: 24px; cursor: pointer; z-index: 99998; box-shadow: 0 4px 15px rgba(0, 212, 255, 0.4); transition: all 0.3s; display: flex; align-items: center; justify-content: center;">
                    <div style="position: relative;">
                        <div style="font-size: 28px;" id="hubIcon">⚡</div>
                        <div style="position: absolute; top: -5px; right: -5px; width: 20px; height: 20px; background: #ff6b6b; border-radius: 50%; font-size: 10px; display: flex; align-items: center; justify-content: center; font-weight: 700; border: 2px solid white;" id="hubBadge">9</div>
                    </div>
                </button>
            `;

            document.body.insertAdjacentHTML('beforeend', buttonHTML);

            // Pulse animation
            const btn = document.getElementById('mainFeatureHubBtn');
            btn.onmouseenter = () => {
                btn.style.transform = 'translateY(-50%) scale(1.1)';
                btn.style.boxShadow = '0 6px 20px rgba(0, 212, 255, 0.6)';
            };
            btn.onmouseleave = () => {
                btn.style.transform = 'translateY(-50%) scale(1)';
                btn.style.boxShadow = '0 4px 15px rgba(0, 212, 255, 0.4)';
            };

            console.log('✅ Main hub button created');
        },

        /**
         * CREATE EXPANDABLE PANEL
         */
        createExpandablePanel() {
            const panelHTML = `
                <div id="featureHubPanel" style="display: none; position: fixed; right: 100px; top: 50%; transform: translateY(-50%); width: 400px; max-height: 80vh; overflow-y: auto; background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #00d4ff; border-radius: 15px; padding: 20px; z-index: 99997; box-shadow: 0 10px 50px rgba(0, 212, 255, 0.3); opacity: 0; transition: opacity 0.3s;">
                    
                    <div style="margin-bottom: 20px;">
                        <h3 style="margin: 0; color: white; font-size: 20px; text-align: center;">⚡ Feature Hub</h3>
                        <p style="margin: 5px 0 0 0; color: rgba(255,255,255,0.7); font-size: 12px; text-align: center;">Access all new features</p>
                    </div>

                    <!-- CATEGORY: Core Systems -->
                    <div style="margin-bottom: 20px;">
                        <h4 style="color: #00d4ff; font-size: 14px; margin-bottom: 12px; text-transform: uppercase; letter-spacing: 1px;">🔧 Core Systems</h4>
                        <div id="coreSystems" style="display: flex; flex-direction: column; gap: 10px;"></div>
                    </div>

                    <!-- CATEGORY: AI/ML Systems -->
                    <div style="margin-bottom: 20px;">
                        <h4 style="color: #a78bfa; font-size: 14px; margin-bottom: 12px; text-transform: uppercase; letter-spacing: 1px;">🤖 AI/ML Systems</h4>
                        <div id="aimlSystems" style="display: flex; flex-direction: column; gap: 10px;"></div>
                    </div>

                    <!-- CATEGORY: Storage & Network -->
                    <div style="margin-bottom: 20px;">
                        <h4 style="color: #00ff88; font-size: 14px; margin-bottom: 12px; text-transform: uppercase; letter-spacing: 1px;">☁️ Storage & Network</h4>
                        <div id="storageSystems" style="display: flex; flex-direction: column; gap: 10px;"></div>
                    </div>

                    <!-- CATEGORY: Rewards & Economy -->
                    <div style="margin-bottom: 20px;">
                        <h4 style="color: #ff9f0a; font-size: 14px; margin-bottom: 12px; text-transform: uppercase; letter-spacing: 1px;">💰 Rewards & Economy</h4>
                        <div id="economySystems" style="display: flex; flex-direction: column; gap: 10px;"></div>
                    </div>

                    <!-- CATEGORY: 3D & Visualization -->
                    <div>
                        <h4 style="color: #ff6b6b; font-size: 14px; margin-bottom: 12px; text-transform: uppercase; letter-spacing: 1px;">🎨 3D & Visualization</h4>
                        <div id="visualizationSystems" style="display: flex; flex-direction: column; gap: 10px;"></div>
                    </div>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', panelHTML);

            console.log('✅ Expandable panel created');
        },

        /**
         * REGISTER FEATURES
         */
        registerFeatures() {
            // Core Systems
            this.registerFeature('coreSystems', {
                id: 'mode-switcher',
                name: 'Mode Switcher',
                icon: '🔄',
                description: 'Switch between Meta, Master, and Client modes',
                action: () => this.openModal('modeSwitch')
            });

            this.registerFeature('coreSystems', {
                id: 'meta-coordinator',
                name: 'Meta Coordinator',
                icon: '🧠',
                description: 'PHP WASM + PGLite powered coordination',
                action: () => this.showComponent('metaCoordinatorPanel')
            });

            this.registerFeature('coreSystems', {
                id: 'api-gateway',
                name: 'API Gateway',
                icon: '🌐',
                description: 'RESTful API endpoints and management',
                action: () => this.openModal('apiGateway')
            });

            // AI/ML Systems
            this.registerFeature('aimlSystems', {
                id: 'rl-training',
                name: 'RL Training',
                icon: '🤖',
                description: 'Comprehensive reinforcement learning',
                action: () => this.showComponent('rlSystemPanel')
            });

            this.registerFeature('aimlSystems', {
                id: 'local-inference',
                name: 'Local Inference',
                icon: '🔍',
                description: 'Explainable AI inference engine',
                action: () => this.showComponent('explainabilityPanel')
            });

            this.registerFeature('aimlSystems', {
                id: 'nlp-config',
                name: 'NLP Configuration',
                icon: '💬',
                description: 'Advanced NLP settings and controls',
                action: () => this.showComponent('nlpConfigPanel')
            });

            // Storage & Network
            this.registerFeature('storageSystems', {
                id: 'multi-storage',
                name: 'Multi-Cloud Storage',
                icon: '☁️',
                description: '13 cloud providers integration',
                action: () => this.showComponent('multiStorageInterface')
            });

            this.registerFeature('storageSystems', {
                id: 'meshcore',
                name: 'MeshCore Client',
                icon: '📡',
                description: 'Distributed mesh network node',
                action: () => this.showComponent('meshcorePanel')
            });

            this.registerFeature('storageSystems', {
                id: 'distributed-storage',
                name: 'Distributed Storage',
                icon: '🗄️',
                description: 'P2P distributed storage protocol',
                action: () => this.openModal('distributedStorage')
            });

            // Rewards & Economy
            this.registerFeature('economySystems', {
                id: 'aevcoin',
                name: 'AevCoin Rewards',
                icon: '💰',
                description: 'Adaptive reward system integration',
                action: () => this.showComponent('aevcoinIntegrationPanel')
            });

            this.registerFeature('economySystems', {
                id: 'adaptive-rewards',
                name: 'Adaptive Rewards',
                icon: '📈',
                description: 'Anti-whale reward mechanics',
                action: () => this.openModal('adaptiveRewards')
            });

            // 3D & Visualization
            this.registerFeature('visualizationSystems', {
                id: 'babylon-3d',
                name: 'Babylon.js 3D',
                icon: '🎨',
                description: '3D visualization and streaming',
                action: () => this.openModal('babylon3D')
            });

            this.registerFeature('visualizationSystems', {
                id: '3d-repos',
                name: '3D Repositories',
                icon: '📦',
                description: 'Integration with 3D content repos',
                action: () => this.openModal('3dRepos')
            });

            console.log(`✅ Registered ${this.state.buttons.length} features`);
        },

        /**
         * REGISTER FEATURE
         */
        registerFeature(category, feature) {
            this.state.buttons.push(feature);

            const container = document.getElementById(category);
            if (!container) return;

            const buttonHTML = `
                <button onclick="window.ExpandableButtonHub.executeFeature('${feature.id}')" style="padding: 15px; background: linear-gradient(135deg, rgba(0, 212, 255, 0.1) 0%, rgba(0, 153, 255, 0.1) 100%); border: 2px solid rgba(0, 212, 255, 0.3); border-radius: 10px; color: white; cursor: pointer; text-align: left; transition: all 0.3s; display: flex; align-items: center; gap: 15px;">
                    <div style="font-size: 32px;">${feature.icon}</div>
                    <div style="flex: 1;">
                        <div style="font-size: 14px; font-weight: 600; margin-bottom: 3px;">${feature.name}</div>
                        <div style="font-size: 11px; color: rgba(255,255,255,0.7);">${feature.description}</div>
                    </div>
                    <div style="font-size: 20px; opacity: 0.5;">→</div>
                </button>
            `;

            container.insertAdjacentHTML('beforeend', buttonHTML);

            // Add hover effect
            const lastButton = container.lastElementChild;
            lastButton.onmouseenter = () => {
                lastButton.style.borderColor = '#00d4ff';
                lastButton.style.transform = 'translateX(-5px)';
                lastButton.style.boxShadow = '0 5px 20px rgba(0, 212, 255, 0.3)';
            };
            lastButton.onmouseleave = () => {
                lastButton.style.borderColor = 'rgba(0, 212, 255, 0.3)';
                lastButton.style.transform = 'translateX(0)';
                lastButton.style.boxShadow = 'none';
            };
        },

        /**
         * EXECUTE FEATURE
         */
        executeFeature(featureId) {
            const feature = this.state.buttons.find(f => f.id === featureId);
            
            if (feature) {
                console.log(`🎯 Executing feature: ${feature.name}`);
                feature.action();
                
                // Close hub panel
                this.toggle();
            }
        },

        /**
         * SHOW COMPONENT
         */
        showComponent(componentId) {
            const component = document.getElementById(componentId);
            
            if (component) {
                component.style.display = 'block';
                console.log(`✅ Opened: ${componentId}`);
            } else {
                console.warn(`⚠️ Component not found: ${componentId}`);
                alert(`Component "${componentId}" will be available when the corresponding system loads.`);
            }
        },

        /**
         * OPEN MODAL
         */
        openModal(modalType) {
            console.log(`📦 Opening modal: ${modalType}`);
            
            // Create modal based on type
            switch (modalType) {
                case 'modeSwitch':
                    this.createModeSwitchModal();
                    break;
                case 'apiGateway':
                    this.createAPIGatewayModal();
                    break;
                case 'distributedStorage':
                    this.createDistributedStorageModal();
                    break;
                case 'adaptiveRewards':
                    this.createAdaptiveRewardsModal();
                    break;
                case 'babylon3D':
                    this.createBabylon3DModal();
                    break;
                case '3dRepos':
                    this.create3DReposModal();
                    break;
                default:
                    alert(`Modal type "${modalType}" coming soon!`);
            }
        },

        /**
         * CREATE MODE SWITCH MODAL
         */
        createModeSwitchModal() {
            const existing = document.getElementById('modeSwitchModal');
            if (existing) {
                existing.style.display = 'flex';
                return;
            }

            const modalHTML = `
                <div id="modeSwitchModal" style="display: flex; position: fixed; left: 0; top: 0; width: 100%; height: 100%; background: rgba(0,0,0,0.8); z-index: 999999; align-items: center; justify-content: center;">
                    <div style="background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #00d4ff; border-radius: 15px; padding: 30px; max-width: 600px; width: 90%;">
                        <h2 style="margin: 0 0 20px 0; color: white;">🔄 Mode Switcher</h2>
                        
                        <div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 15px; margin-bottom: 20px;">
                            <button onclick="window.AevovModeSwitcher.switchMode('meta_coordinator')" style="padding: 20px; background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%); border: none; border-radius: 10px; color: white; cursor: pointer; font-weight: 600;">
                                <div style="font-size: 40px; margin-bottom: 10px;">🧠</div>
                                <div>Meta Coordinator</div>
                            </button>
                            <button onclick="window.AevovModeSwitcher.switchMode('master_coordinator')" style="padding: 20px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: none; border-radius: 10px; color: white; cursor: pointer; font-weight: 600;">
                                <div style="font-size: 40px; margin-bottom: 10px;">⚡</div>
                                <div>Master Coordinator</div>
                            </button>
                            <button onclick="window.AevovModeSwitcher.switchMode('client_engine')" style="padding: 20px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: none; border-radius: 10px; color: white; cursor: pointer; font-weight: 600;">
                                <div style="font-size: 40px; margin-bottom: 10px;">🏢</div>
                                <div>Client Engine</div>
                            </button>
                        </div>

                        <button onclick="document.getElementById('modeSwitchModal').style.display='none'" style="width: 100%; padding: 12px; background: rgba(255,255,255,0.1); border: 1px solid rgba(255,255,255,0.3); border-radius: 8px; color: white; cursor: pointer; font-weight: 600;">
                            Close
                        </button>
                    </div>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', modalHTML);
        },

        /**
         * CREATE API GATEWAY MODAL
         */
        createAPIGatewayModal() {
            alert('API Gateway modal - showing available endpoints and documentation');
        },

        /**
         * CREATE DISTRIBUTED STORAGE MODAL
         */
        createDistributedStorageModal() {
            alert('Distributed Storage Protocol configuration modal');
        },

        /**
         * CREATE ADAPTIVE REWARDS MODAL
         */
        createAdaptiveRewardsModal() {
            alert('Adaptive Rewards configuration - anti-whale mechanics');
        },

        /**
         * CREATE BABYLON 3D MODAL
         */
        createBabylon3DModal() {
            alert('Babylon.js 3D visualization and streaming controls');
        },

        /**
         * CREATE 3D REPOS MODAL
         */
        create3DReposModal() {
            alert('3D Repository integration - GitHub, Sketchfab, Poly');
        },

        /**
         * TOGGLE HUB
         */
        toggle() {
            this.state.expanded = !this.state.expanded;

            const panel = document.getElementById('featureHubPanel');
            const icon = document.getElementById('hubIcon');

            if (this.state.expanded) {
                panel.style.display = 'block';
                setTimeout(() => panel.style.opacity = '1', 10);
                icon.textContent = '✕';
            } else {
                panel.style.opacity = '0';
                setTimeout(() => panel.style.display = 'none', 300);
                icon.textContent = '⚡';
            }
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                expanded: this.state.expanded,
                features: this.state.buttons.length
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            ExpandableButtonHub.init();
        });
    } else {
        ExpandableButtonHub.init();
    }

    // Export globally
    window.ExpandableButtonHub = ExpandableButtonHub;

    console.log('✅ Expandable Button Hub System loaded');
    console.log('🎛️ Features: Categorized access, Modal system, Smooth animations');

})();