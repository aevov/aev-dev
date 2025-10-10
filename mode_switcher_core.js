/**
 * AEVOV MODE SWITCHER
 * Three operational modes for Aevov system
 * 
 * MODES:
 * 1. Meta Coordinator (PHP WASM + PGLite) - WaterChain integration
 * 2. Master Coordinator - Full P2P network coordination
 * 3. Client Engine - Limited enterprise client with API access
 * 
 * Integration with:
 * - MeshCore (NOT Meshtastic)
 * - WaterChain
 * - AevCoin rewards
 * - Neurosymbolic nodes
 */

(function() {
    'use strict';

    console.log('🔄 Loading Aevov Mode Switcher...');

    const AevovModeSwitcher = {
        version: '1.0.0',

        modes: {
            META: 'meta_coordinator',
            MASTER: 'master_coordinator',
            CLIENT: 'client_engine'
        },

        state: {
            initialized: false,
            currentMode: null,
            availableModes: [],
            modeInstances: {
                meta: null,
                master: null,
                client: null
            },
            switching: false
        },

        config: {
            defaultMode: 'master_coordinator',
            allowHotSwitch: true,
            persistMode: true
        },

        /**
         * INITIALIZE MODE SWITCHER
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ Mode Switcher already initialized');
                return;
            }

            console.log('⚡ Initializing Mode Switcher...');

            try {
                // Detect available modes
                this.detectAvailableModes();

                // Load saved mode preference
                const savedMode = this.loadModePreference();

                // Create mode switcher UI
                this.createModeSwitcherUI();

                // Initialize default mode
                await this.switchMode(savedMode || this.config.defaultMode);

                this.state.initialized = true;
                console.log('✅ Mode Switcher Ready!');
                console.log(`📍 Current Mode: ${this.state.currentMode}`);

            } catch (error) {
                console.error('❌ Mode Switcher initialization failed:', error);
                throw error;
            }
        },

        /**
         * DETECT AVAILABLE MODES
         */
        detectAvailableModes() {
            console.log('🔍 Detecting available modes...');

            // Check for Meta Coordinator dependencies
            if (this.checkMetaDependencies()) {
                this.state.availableModes.push(this.modes.META);
                console.log('  ✓ Meta Coordinator available');
            }

            // Check for Master Coordinator dependencies
            if (this.checkMasterDependencies()) {
                this.state.availableModes.push(this.modes.MASTER);
                console.log('  ✓ Master Coordinator available');
            }

            // Check for Client Engine dependencies
            if (this.checkClientDependencies()) {
                this.state.availableModes.push(this.modes.CLIENT);
                console.log('  ✓ Client Engine available');
            }

            console.log(`✅ Available modes: ${this.state.availableModes.join(', ')}`);
        },

        /**
         * CHECK META COORDINATOR DEPENDENCIES
         */
        checkMetaDependencies() {
            // Check for PHP WASM
            const phpWasmAvailable = typeof php_wasm !== 'undefined' || 
                                    document.querySelector('script[src*="php-wasm"]');
            
            // Check for PGLite
            const pgliteAvailable = typeof PGlite !== 'undefined' ||
                                   document.querySelector('script[src*="pglite"]');

            return phpWasmAvailable && pgliteAvailable;
        },

        /**
         * CHECK MASTER COORDINATOR DEPENDENCIES
         */
        checkMasterDependencies() {
            // Master Coordinator is always available as it's the core system
            return true;
        },

        /**
         * CHECK CLIENT ENGINE DEPENDENCIES
         */
        checkClientDependencies() {
            // Client Engine can always run in limited mode
            return true;
        },

        /**
         * SWITCH MODE
         */
        async switchMode(targetMode) {
            if (this.state.switching) {
                console.warn('⚠️ Mode switch already in progress');
                return;
            }

            if (!this.state.availableModes.includes(targetMode)) {
                throw new Error(`Mode ${targetMode} is not available`);
            }

            console.log(`🔄 Switching to: ${targetMode}`);
            this.state.switching = true;

            try {
                // Deactivate current mode
                if (this.state.currentMode) {
                    await this.deactivateMode(this.state.currentMode);
                }

                // Activate new mode
                await this.activateMode(targetMode);

                // Update state
                this.state.currentMode = targetMode;
                this.saveModePreference(targetMode);

                // Update UI
                this.updateModeUI(targetMode);

                // Notify system
                this.notifyModeChange(targetMode);

                console.log(`✅ Switched to: ${targetMode}`);

            } catch (error) {
                console.error('❌ Mode switch failed:', error);
                throw error;
            } finally {
                this.state.switching = false;
            }
        },

        /**
         * ACTIVATE MODE
         */
        async activateMode(mode) {
            console.log(`⚡ Activating ${mode}...`);

            switch (mode) {
                case this.modes.META:
                    await this.activateMetaCoordinator();
                    break;
                case this.modes.MASTER:
                    await this.activateMasterCoordinator();
                    break;
                case this.modes.CLIENT:
                    await this.activateClientEngine();
                    break;
                default:
                    throw new Error(`Unknown mode: ${mode}`);
            }

            console.log(`✅ ${mode} activated`);
        },

        /**
         * DEACTIVATE MODE
         */
        async deactivateMode(mode) {
            console.log(`⏸️ Deactivating ${mode}...`);

            switch (mode) {
                case this.modes.META:
                    await this.deactivateMetaCoordinator();
                    break;
                case this.modes.MASTER:
                    await this.deactivateMasterCoordinator();
                    break;
                case this.modes.CLIENT:
                    await this.deactivateClientEngine();
                    break;
            }

            console.log(`✅ ${mode} deactivated`);
        },

        /**
         * ACTIVATE META COORDINATOR
         */
        async activateMetaCoordinator() {
            if (!window.MetaCoordinator) {
                console.log('📦 Loading Meta Coordinator...');
                // Meta Coordinator will be loaded from separate file
                await this.loadScript('aevov_meta_coordinator.js');
            }

            if (window.MetaCoordinator) {
                await window.MetaCoordinator.init();
                this.state.modeInstances.meta = window.MetaCoordinator;
                console.log('✅ Meta Coordinator instance ready');
            }
        },

        /**
         * DEACTIVATE META COORDINATOR
         */
        async deactivateMetaCoordinator() {
            if (this.state.modeInstances.meta) {
                await this.state.modeInstances.meta.shutdown();
                console.log('✅ Meta Coordinator shut down');
            }
        },

        /**
         * ACTIVATE MASTER COORDINATOR
         */
        async activateMasterCoordinator() {
            if (!window.MasterOrchestrator) {
                console.warn('⚠️ Master Orchestrator not found, using fallback');
                // Master Orchestrator should already be loaded
                return;
            }

            // Master is already running, just ensure it's in full mode
            if (window.MasterOrchestrator.setMode) {
                window.MasterOrchestrator.setMode('full');
            }

            this.state.modeInstances.master = window.MasterOrchestrator;
            console.log('✅ Master Coordinator active');
        },

        /**
         * DEACTIVATE MASTER COORDINATOR
         */
        async deactivateMasterCoordinator() {
            // Master Coordinator stays running but goes into background mode
            if (this.state.modeInstances.master && this.state.modeInstances.master.setMode) {
                this.state.modeInstances.master.setMode('background');
            }
            console.log('✅ Master Coordinator backgrounded');
        },

        /**
         * ACTIVATE CLIENT ENGINE
         */
        async activateClientEngine() {
            if (!window.ClientEngine) {
                console.log('📦 Loading Client Engine...');
                await this.loadScript('aevov_client_engine.js');
            }

            if (window.ClientEngine) {
                await window.ClientEngine.init();
                this.state.modeInstances.client = window.ClientEngine;
                console.log('✅ Client Engine instance ready');
            }
        },

        /**
         * DEACTIVATE CLIENT ENGINE
         */
        async deactivateClientEngine() {
            if (this.state.modeInstances.client) {
                await this.state.modeInstances.client.shutdown();
                console.log('✅ Client Engine shut down');
            }
        },

        /**
         * CREATE MODE SWITCHER UI
         */
        createModeSwitcherUI() {
            const uiHTML = `
                <div id="aevovModeSwitcher" style="position: fixed; top: 20px; left: 50%; transform: translateX(-50%); background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #00d4ff; border-radius: 12px; padding: 15px 25px; z-index: 99999; box-shadow: 0 4px 20px rgba(0, 212, 255, 0.3); display: flex; align-items: center; gap: 20px;">
                    
                    <div style="color: white; font-weight: 600; font-size: 14px;">
                        🔄 Aevov Mode:
                    </div>

                    <div style="display: flex; gap: 10px;">
                        ${this.state.availableModes.includes(this.modes.META) ? `
                            <button onclick="window.AevovModeSwitcher.switchMode('${this.modes.META}')" 
                                    id="modeBtn_meta"
                                    style="padding: 8px 16px; background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; transition: all 0.3s; font-size: 13px;">
                                🧠 Meta
                            </button>
                        ` : ''}

                        ${this.state.availableModes.includes(this.modes.MASTER) ? `
                            <button onclick="window.AevovModeSwitcher.switchMode('${this.modes.MASTER}')" 
                                    id="modeBtn_master"
                                    style="padding: 8px 16px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; transition: all 0.3s; font-size: 13px;">
                                ⚡ Master
                            </button>
                        ` : ''}

                        ${this.state.availableModes.includes(this.modes.CLIENT) ? `
                            <button onclick="window.AevovModeSwitcher.switchMode('${this.modes.CLIENT}')" 
                                    id="modeBtn_client"
                                    style="padding: 8px 16px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; transition: all 0.3s; font-size: 13px;">
                                🏢 Client
                            </button>
                        ` : ''}
                    </div>

                    <div id="modeStatus" style="color: rgba(255,255,255,0.7); font-size: 12px; min-width: 100px; text-align: right;">
                        Initializing...
                    </div>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', uiHTML);
            console.log('✅ Mode switcher UI created');
        },

        /**
         * UPDATE MODE UI
         */
        updateModeUI(mode) {
            // Reset all buttons
            const buttons = ['modeBtn_meta', 'modeBtn_master', 'modeBtn_client'];
            buttons.forEach(id => {
                const btn = document.getElementById(id);
                if (btn) {
                    btn.style.opacity = '0.5';
                    btn.style.transform = 'scale(1)';
                }
            });

            // Highlight active mode
            const modeKey = mode.split('_')[0]; // meta, master, or client
            const activeBtn = document.getElementById(`modeBtn_${modeKey}`);
            if (activeBtn) {
                activeBtn.style.opacity = '1';
                activeBtn.style.transform = 'scale(1.05)';
                activeBtn.style.boxShadow = '0 0 15px rgba(0, 212, 255, 0.5)';
            }

            // Update status text
            const statusEl = document.getElementById('modeStatus');
            if (statusEl) {
                const modeNames = {
                    [this.modes.META]: 'Meta Coordinator',
                    [this.modes.MASTER]: 'Master Coordinator',
                    [this.modes.CLIENT]: 'Client Engine'
                };
                statusEl.textContent = `Active: ${modeNames[mode]}`;
            }
        },

        /**
         * NOTIFY MODE CHANGE
         */
        notifyModeChange(mode) {
            // Dispatch custom event
            window.dispatchEvent(new CustomEvent('AevovModeChanged', {
                detail: { mode, timestamp: Date.now() }
            }));

            // Notify all registered components
            if (window.MasterOrchestrator) {
                window.MasterOrchestrator.notifyModeChange(mode);
            }

            console.log(`📢 Mode change notification sent: ${mode}`);
        },

        /**
         * LOAD SCRIPT DYNAMICALLY
         */
        loadScript(src) {
            return new Promise((resolve, reject) => {
                const script = document.createElement('script');
                script.src = src;
                script.onload = () => resolve();
                script.onerror = () => reject(new Error(`Failed to load script: ${src}`));
                document.head.appendChild(script);
            });
        },

        /**
         * SAVE MODE PREFERENCE
         */
        saveModePreference(mode) {
            if (this.config.persistMode) {
                try {
                    localStorage.setItem('aevov_mode', mode);
                } catch (error) {
                    console.warn('⚠️ Could not save mode preference:', error);
                }
            }
        },

        /**
         * LOAD MODE PREFERENCE
         */
        loadModePreference() {
            if (this.config.persistMode) {
                try {
                    return localStorage.getItem('aevov_mode');
                } catch (error) {
                    console.warn('⚠️ Could not load mode preference:', error);
                }
            }
            return null;
        },

        /**
         * GET CURRENT MODE
         */
        getCurrentMode() {
            return this.state.currentMode;
        },

        /**
         * GET ACTIVE INSTANCE
         */
        getActiveInstance() {
            const modeKey = this.state.currentMode?.split('_')[0];
            return this.state.modeInstances[modeKey] || null;
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                currentMode: this.state.currentMode,
                availableModes: this.state.availableModes,
                switching: this.state.switching
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            AevovModeSwitcher.init();
        });
    } else {
        AevovModeSwitcher.init();
    }

    // Export globally
    window.AevovModeSwitcher = AevovModeSwitcher;

    console.log('✅ Aevov Mode Switcher loaded');
    console.log('🔄 Modes: Meta Coordinator, Master Coordinator, Client Engine');

})();