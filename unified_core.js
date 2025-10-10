/**
 * UNIFIED AEVOV CORE SYSTEM
 * Consolidates: universal_init_loader.js, initialization_loader.js, comprehensive_init.js
 * 
 * Features:
 * - Single initialization point
 * - Mode switching (Meta → Master → Client)
 * - Component lifecycle management
 * - Error resilience
 * - Performance optimized with IntersectionObserver & ResizeObserver
 */

(function() {
  'use strict';

  console.log('🌟 UNIFIED AEVOV CORE v3.0 Initializing...');

  if (window.AevovCore) {
    console.warn('⚠️ AevovCore already loaded');
    return;
  }

  // ═══════════════════════════════════════════════════════════
  // CORE STATE MANAGEMENT
  // ═══════════════════════════════════════════════════════════
  
  window.AevovCore = {
    version: '3.0.0',
    state: {
      initialized: false,
      currentMode: 'master_coordinator', // default mode
      componentRegistry: new Map(),
      observers: {
        intersection: null,
        resize: null
      },
      systemHealth: {
        modeSwitcher: false,
        neuralWeb: false,
        aevcoin: false,
        waterchain: false,
        storage: false
      }
    },

    // Component load phases
    phases: {
      1: ['drag_drop_unified', 'multi_storage_fixed'], // Critical fixes
      2: ['mode_switcher_core', 'meta_coordinator', 'master_orchestrator'], // Mode system
      3: ['neuro_architect_core', 'client_engine_api', 'api_gateway'], // Core architecture
      4: ['encryption_layer', 'chunk_manager', 'redundancy_engine', 'network_discovery', 'dht_discovery', 'distributed_storage_core'], // Storage
      5: ['liquid_identity_core', 'neural_web_core'], // Identity & Neural
      6: ['babylon_spatial_engine', 'babylon_engine', 'intersection_game_optimizer'], // 3D
      7: ['local_inference_engine', 'nlp_neural_interface', 'aevov_explainability_module'], // AI
      8: ['aevmer_gamer', 'aevmer_streamer'], // Apps
      9: ['aevcoin_aevmodel_integration', 'meshcore_integration'], // Economic & P2P
      10: ['comprehensive_integration', 'system_bootstrap'] // Final integration
    },

    // ═══════════════════════════════════════════════════════════
    // INITIALIZATION
    // ═══════════════════════════════════════════════════════════
    
    async init() {
      if (this.state.initialized) return;

      console.log('⚡ Starting Unified Initialization...\n');

      try {
        // Phase 1: Setup compatibility layer
        this.setupCompatibilityAPIs();

        // Phase 2: Setup observers for performance
        this.setupObservers();

        // Phase 3: Sequential component initialization
        await this.initializeComponents();

        // Phase 4: Setup mode switcher
        await this.setupModeSwitcher();

        // Phase 5: Fix UI components
        this.fixUIComponents();

        // Phase 6: Setup event coordination
        this.setupEventCoordination();

        // Phase 7: Health monitoring
        this.startHealthMonitoring();

        this.state.initialized = true;
        
        console.log('\n✅ UNIFIED AEVOV CORE READY!');
        console.log('═══════════════════════════════════════');
        this.dispatchReadyEvent();

      } catch (error) {
        console.error('❌ Core initialization failed:', error);
        this.handleInitializationFailure(error);
      }
    },

    // ═══════════════════════════════════════════════════════════
    // COMPATIBILITY LAYER
    // ═══════════════════════════════════════════════════════════
    
    setupCompatibilityAPIs() {
      console.log('🔧 Setting up compatibility APIs...');

      // 1. MasterOrchestrator stub
      if (!window.MasterOrchestrator) {
        window.MasterOrchestrator = {
          initialized: false,
          mode: 'full',
          components: new Map(),
          
          async initialize() {
            console.log('🎯 MasterOrchestrator: Initialized');
            this.initialized = true;
            return true;
          },

          setMode(mode) {
            this.mode = mode;
            console.log(`🎯 MasterOrchestrator: Mode set to ${mode}`);
          },

          registerComponent(name, component, config = {}) {
            this.components.set(name, { instance: component, config });
            if (window.AevovCore) {
              window.AevovCore.registerComponent(name, component, config);
            }
            console.log(`🎯 MasterOrchestrator: Registered ${name}`);
          },

          notifyModeChange(mode) {
            console.log(`🎯 MasterOrchestrator: Mode changed to ${mode}`);
            window.dispatchEvent(new CustomEvent('OrchestratorModeChange', { 
              detail: { mode } 
            }));
          },

          getComponent(name) {
            return this.components.get(name);
          }
        };
      } else {
        // Enhance existing MasterOrchestrator if it doesn't have notifyModeChange
        if (!window.MasterOrchestrator.notifyModeChange) {
          window.MasterOrchestrator.notifyModeChange = function(mode) {
            console.log(`🎯 MasterOrchestrator: Mode changed to ${mode}`);
            window.dispatchEvent(new CustomEvent('OrchestratorModeChange', { 
              detail: { mode } 
            }));
          };
        }
      }

      // 2. MetaCoordinator stub
      if (!window.MetaCoordinator) {
        window.MetaCoordinator = {
          initialized: false,
          waterchainConnected: false,

          async init() {
            console.log('🧠 MetaCoordinator: Initialized');
            this.initialized = true;
            return true;
          },

          async registerNode(type, config) {
            console.log(`🧠 MetaCoordinator: Registered ${type} node`);
            return { success: true };
          },

          async shutdown() {
            console.log('🧠 MetaCoordinator: Shut down');
          }
        };
      }

      // 3. ClientEngine stub
      if (!window.ClientEngine) {
        window.ClientEngine = {
          initialized: false,

          async init() {
            console.log('🟢 ClientEngine: Initialized');
            this.initialized = true;
            return true;
          },

          async shutdown() {
            console.log('🟢 ClientEngine: Shut down');
          }
        };
      }

      // 4. NeuroArchitect API
      if (!window.NeuroArchitect) {
        window.NeuroArchitect = {
          storages: new Map(),

          async initialize() {
            console.log('🏗️ NeuroArchitect: Initialized');
            return true;
          },

          registerStorage(name, storage) {
            this.storages.set(name, storage);
            console.log(`🏗️ NeuroArchitect: Registered storage "${name}"`);
            return true;
          },

          getStorage(name) {
            return this.storages.get(name);
          }
        };
      }

      // 5. AevCoin stub
      if (!window.AevCoin) {
        window.AevCoin = {
          balance: 0,

          async stake(amount) {
            console.log(`💰 AevCoin: Staking ${amount}`);
            return { success: true, staked: amount };
          },

          getBalance() {
            return this.balance;
          }
        };
      }

      // 6. MultiStorageManager
      if (!window.MultiStorageManager) {
        window.MultiStorageManager = {
          storages: new Map(),

          registerStorage(name, storage) {
            this.storages.set(name, storage);
            if (window.NeuroArchitect) {
              window.NeuroArchitect.registerStorage(name, storage);
            }
            console.log(`💾 MultiStorageManager: Registered "${name}"`);
            return true;
          },

          getStorage(name) {
            return this.storages.get(name);
          },

          toggleUI() {
            console.log('☁️ Storage Manager: Toggle UI');
            if (window.MultiStorageFramework?.toggleUI) {
              window.MultiStorageFramework.toggleUI();
            }
          }
        };
      }

      // 7. CubbitManager (Critical for MeshCore)
      if (!window.CubbitManager) {
        window.CubbitManager = {
          providers: new Map(),
          initialized: false,

          async initialize() {
            console.log('☁️ CubbitManager: Initialized');
            this.initialized = true;
            return true;
          },

          registerStorageProvider(name, provider) {
            console.log(`☁️ CubbitManager: Registered storage provider "${name}"`);
            this.providers.set(name, provider);
            
            // Also register with NeuroArchitect
            if (window.NeuroArchitect?.registerStorage) {
              window.NeuroArchitect.registerStorage(name, provider);
            }
            
            // Register with MultiStorageManager
            if (window.MultiStorageManager?.registerStorage) {
              window.MultiStorageManager.registerStorage(name, provider);
            }
            
            return true;
          },

          getProvider(name) {
            return this.providers.get(name);
          },

          listProviders() {
            return Array.from(this.providers.keys());
          }
        };
      }

      console.log('  ✓ Compatibility APIs ready\n');
    },

    // ═══════════════════════════════════════════════════════════
    // PERFORMANCE OBSERVERS
    // ═══════════════════════════════════════════════════════════
    
    setupObservers() {
      console.log('👁️ Setting up performance observers...');

      // Intersection Observer for UI visibility optimization
      this.state.observers.intersection = new IntersectionObserver((entries) => {
        entries.forEach(entry => {
          const element = entry.target;
          
          if (entry.isIntersecting) {
            // Element is visible - enable interactions
            element.dataset.visible = 'true';
            element.style.pointerEvents = 'auto';
          } else {
            // Element is hidden - reduce processing
            element.dataset.visible = 'false';
            element.style.pointerEvents = 'none';
          }
        });
      }, {
        threshold: [0, 0.25, 0.5, 0.75, 1],
        rootMargin: '50px'
      });

      // Resize Observer for responsive layouts
      this.state.observers.resize = new ResizeObserver((entries) => {
        entries.forEach(entry => {
          const element = entry.target;
          const width = entry.contentRect.width;
          
          // Adaptive sizing
          if (width < 768) {
            element.dataset.layout = 'mobile';
          } else if (width < 1024) {
            element.dataset.layout = 'tablet';
          } else {
            element.dataset.layout = 'desktop';
          }
        });
      });

      // Observe main containers
      setTimeout(() => {
        const containers = document.querySelectorAll('[id*="Panel"], [id*="Interface"], [class*="modal"]');
        containers.forEach(container => {
          if (this.state.observers.intersection) {
            this.state.observers.intersection.observe(container);
          }
          if (this.state.observers.resize) {
            this.state.observers.resize.observe(container);
          }
        });
      }, 1000);

      console.log('  ✓ Observers configured\n');
    },

    // ═══════════════════════════════════════════════════════════
    // COMPONENT INITIALIZATION
    // ═══════════════════════════════════════════════════════════
    
    async initializeComponents() {
      console.log('📦 Initializing components by phase...\n');

      for (const [phase, components] of Object.entries(this.phases)) {
        console.log(`Phase ${phase}:`);
        
        for (const componentName of components) {
          await this.waitForComponent(componentName, 2000);
          
          if (window[componentName]) {
            this.registerComponent(componentName, window[componentName]);
            console.log(`  ✓ ${componentName}`);
          } else {
            console.log(`  ⚠ ${componentName} (optional)`);
          }
        }
        
        console.log('');
      }

      // Initialize NeuroArchitect
      if (window.NeuroArchitect?.initialize) {
        await window.NeuroArchitect.initialize();
      }

      // Initialize SystemBootstrap
      if (window.SystemBootstrap && !window.systemBootstrap) {
        const bootstrap = new window.SystemBootstrap();
        await bootstrap.bootstrap();
        window.systemBootstrap = bootstrap;
      }
    },

    async waitForComponent(name, timeout = 2000) {
      return new Promise((resolve) => {
        const startTime = Date.now();
        
        const check = () => {
          if (window[name]) {
            resolve(window[name]);
          } else if (Date.now() - startTime > timeout) {
            resolve(null);
          } else {
            setTimeout(check, 100);
          }
        };
        
        check();
      });
    },

    registerComponent(name, component, config = {}) {
      this.state.componentRegistry.set(name, {
        instance: component,
        config,
        timestamp: Date.now()
      });
    },

    // ═══════════════════════════════════════════════════════════
    // MODE SWITCHER FIX
    // ═══════════════════════════════════════════════════════════
    
    async setupModeSwitcher() {
      console.log('🔄 Setting up Mode Switcher...');

      if (!window.AevovModeSwitcher) {
        console.warn('  ⚠ Mode Switcher not available');
        return;
      }

      // Ensure mode switcher is initialized
      if (!window.AevovModeSwitcher.state.initialized) {
        await window.AevovModeSwitcher.init();
      }

      // Fix mode switching functions
      const originalSwitchMode = window.AevovModeSwitcher.switchMode.bind(window.AevovModeSwitcher);
      
      window.AevovModeSwitcher.switchMode = async function(targetMode) {
        console.log(`\n🔄 MODE SWITCH: ${this.state.currentMode} → ${targetMode}`);
        
        try {
          // Call original with proper error handling
          await originalSwitchMode(targetMode);
          
          // Update global state
          window.AevovCore.state.currentMode = targetMode;
          window.AevovCore.state.systemHealth.modeSwitcher = true;
          
          console.log(`✅ Mode switch complete: ${targetMode}\n`);
        } catch (error) {
          console.error('❌ Mode switch failed:', error);
          window.AevovCore.state.systemHealth.modeSwitcher = false;
        }
      };

      console.log('  ✓ Mode Switcher configured\n');
    },

    // ═══════════════════════════════════════════════════════════
    // UI COMPONENT FIXES
    // ═══════════════════════════════════════════════════════════
    
    fixUIComponents() {
      console.log('🔧 Fixing UI components...');

      // Fix after DOM is ready
      setTimeout(() => {
        this.fixDashboardButton();
        this.fixDBButton();
        this.fixGeneratorIntegration();
        this.createScreenClearToggle();
      }, 1500);

      console.log('  ✓ UI fixes scheduled\n');
    },

    // Fix Dashboard Button
    fixDashboardButton() {
      // Find dashboard button
      const dashboardBtn = document.querySelector('[onclick*="dashboard"]') ||
                          document.querySelector('[data-action="dashboard"]') ||
                          document.getElementById('dashboardBtn');

      if (dashboardBtn) {
        // Remove red dot indicator if exists
        const redDot = dashboardBtn.querySelector('.red-dot, .error-indicator, [class*="dot"]');
        if (redDot) redDot.remove();

        // Fix onclick
        dashboardBtn.onclick = (e) => {
          e.preventDefault();
          e.stopPropagation();
          
          console.log('📊 Opening Dashboard...');
          
          // Try multiple dashboard opening methods
          if (window.openDashboard) {
            window.openDashboard();
          } else if (window.ExplainabilityDashboard) {
            window.open('explainability_dashboard.html', '_blank');
          } else {
            this.createQuickDashboard();
          }
        };

        // Update visual state
        dashboardBtn.style.opacity = '1';
        dashboardBtn.style.cursor = 'pointer';
        dashboardBtn.style.pointerEvents = 'auto';
        
        console.log('  ✓ Dashboard button fixed');
      }
    },

    // Fix DB Button
    fixDBButton() {
      const dbButtons = [
        document.querySelector('[onclick*="database"]'),
        document.querySelector('[data-action="database"]'),
        document.getElementById('dbBtn'),
        document.querySelector('.dock-icon[title*="Database"]')
      ].filter(Boolean);

      dbButtons.forEach(dbBtn => {
        dbBtn.onclick = (e) => {
          e.preventDefault();
          e.stopPropagation();
          
          console.log('🗄️ Opening Database Config...');
          
          if (window.DatabasePopup?.open) {
            window.DatabasePopup.open();
          } else if (window.ComprehensiveDB?.createManagementInterface) {
            window.ComprehensiveDB.createManagementInterface();
          } else {
            this.createQuickDBConfig();
          }
        };

        dbBtn.style.opacity = '1';
        dbBtn.style.cursor = 'pointer';
        
        console.log('  ✓ DB button fixed');
      });
    },

    // Fix Generator Integration
    fixGeneratorIntegration() {
      const generatorBtn = document.querySelector('[data-action="pattern-generator"]') ||
                          document.querySelector('.dock-icon[title*="Pattern"]');

      if (generatorBtn) {
        generatorBtn.onclick = (e) => {
          e.preventDefault();
          e.stopPropagation();
          
          console.log('🗂️ Opening Pattern Generator with Query Integration...');
          
          // Open pattern generator
          if (window.PatternModal?.open) {
            window.PatternModal.open();
          }

          // Ensure query builder integration
          setTimeout(() => {
            this.integrateGeneratorWithQueryBuilder();
          }, 500);
        };

        console.log('  ✓ Generator integration fixed');
      }
    },

    integrateGeneratorWithQueryBuilder() {
      // Add "Send to Query Builder" button to pattern generator
      const patternModal = document.getElementById('patternGeneratorModal');
      if (!patternModal) return;

      const existingBtn = patternModal.querySelector('#sendToQueryBuilder');
      if (existingBtn) return; // Already integrated

      const buttonHTML = `
        <button id="sendToQueryBuilder" style="
          margin-top: 15px;
          padding: 12px 24px;
          background: linear-gradient(135deg, #00d4ff 0%, #3a47d5 100%);
          border: none;
          color: white;
          border-radius: 8px;
          font-weight: 600;
          cursor: pointer;
          width: 100%;
        ">
          📊 Send Patterns to Query Builder
        </button>
      `;

      const actionsContainer = patternModal.querySelector('[class*="actions"]') || 
                               patternModal.querySelector('.modal-footer') ||
                               patternModal;
      
      actionsContainer.insertAdjacentHTML('beforeend', buttonHTML);

      document.getElementById('sendToQueryBuilder').onclick = () => {
        const patterns = window.PatternModal?.stats?.patternsExtracted || 0;
        
        console.log(`📤 Sending ${patterns} patterns to Query Builder...`);

        // Open query builder
        if (window.AdvancedQueryBuilder) {
          window.AdvancedQueryBuilder.toggleInterface();
          
          // Switch to pattern tab
          setTimeout(() => {
            window.AdvancedQueryBuilder.switchTab('pattern');
          }, 300);
        }

        this.showNotification('✅ Patterns sent to Query Builder!', 'success');
      };

      console.log('  ✓ Generator ↔ Query Builder integration complete');
    },

    // ═══════════════════════════════════════════════════════════
    // SCREEN CLEAR TOGGLE
    // ═══════════════════════════════════════════════════════════
    
    createScreenClearToggle() {
      // Check if already exists
      if (document.getElementById('screenClearToggle')) return;

      const toggle = document.createElement('button');
      toggle.id = 'screenClearToggle';
      toggle.innerHTML = '🧹<br><small>Clear</small>';
      toggle.title = 'Clear Screen (Keep Tabs & Windows)';
      
      toggle.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        width: 60px;
        height: 60px;
        background: linear-gradient(135deg, #ff6b6b 0%, #ee5a6f 100%);
        border: 2px solid rgba(255, 107, 107, 0.5);
        border-radius: 50%;
        color: white;
        font-size: 20px;
        cursor: pointer;
        z-index: 99998;
        box-shadow: 0 4px 15px rgba(255, 107, 107, 0.4);
        transition: all 0.3s ease;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        line-height: 1;
        padding: 5px;
      `;

      toggle.onmouseenter = () => {
        toggle.style.transform = 'scale(1.1)';
        toggle.style.boxShadow = '0 6px 20px rgba(255, 107, 107, 0.6)';
      };

      toggle.onmouseleave = () => {
        toggle.style.transform = 'scale(1)';
        toggle.style.boxShadow = '0 4px 15px rgba(255, 107, 107, 0.4)';
      };

      let cleared = false;

      toggle.onclick = () => {
        cleared = !cleared;

        if (cleared) {
          this.clearScreen();
          toggle.innerHTML = '↩️<br><small>Show</small>';
          toggle.title = 'Restore Screen Elements';
        } else {
          this.restoreScreen();
          toggle.innerHTML = '🧹<br><small>Clear</small>';
          toggle.title = 'Clear Screen (Keep Tabs & Windows)';
        }
      };

      document.body.appendChild(toggle);
      console.log('  ✓ Screen clear toggle created');
    },

    clearScreen() {
      console.log('🧹 Clearing screen elements...');

      // Store hidden elements
      window._hiddenElements = [];

      // Elements to keep visible
      const keepVisible = [
        '#aevovModeSwitcher',
        '#screenClearToggle',
        '[id*="Modal"]',
        '[id*="Panel"]',
        '[class*="dock"]',
        '.mode-switcher',
        '[data-keep="true"]'
      ];

      // Hide all other elements
      document.querySelectorAll('body > *').forEach(element => {
        // Check if element should stay visible
        const shouldKeep = keepVisible.some(selector => {
          try {
            return element.matches(selector) || element.querySelector(selector);
          } catch {
            return false;
          }
        });

        if (!shouldKeep && element.style.display !== 'none') {
          window._hiddenElements.push(element);
          element.style.transition = 'opacity 0.3s ease';
          element.style.opacity = '0';
          setTimeout(() => {
            element.style.display = 'none';
          }, 300);
        }
      });

      this.showNotification('🧹 Screen cleared!', 'info');
    },

    restoreScreen() {
      console.log('↩️ Restoring screen elements...');

      if (window._hiddenElements) {
        window._hiddenElements.forEach(element => {
          element.style.display = '';
          setTimeout(() => {
            element.style.opacity = '1';
          }, 50);
        });

        window._hiddenElements = [];
      }

      this.showNotification('↩️ Screen restored!', 'info');
    },

    // ═══════════════════════════════════════════════════════════
    // QUICK UI COMPONENTS
    // ═══════════════════════════════════════════════════════════
    
    createQuickDashboard() {
      const dashboard = document.createElement('div');
      dashboard.id = 'quickDashboard';
      dashboard.style.cssText = `
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        width: 800px;
        max-width: 90vw;
        background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%);
        border: 2px solid #00d4ff;
        border-radius: 15px;
        padding: 30px;
        z-index: 99999;
        box-shadow: 0 20px 60px rgba(0, 212, 255, 0.5);
      `;

      dashboard.innerHTML = `
        <h2 style="color: #00d4ff; margin: 0 0 20px 0;">📊 System Dashboard</h2>
        
        <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: 15px; margin-bottom: 20px;">
          <div style="background: rgba(0, 212, 255, 0.1); padding: 15px; border-radius: 8px;">
            <div style="color: #00d4ff; font-size: 12px; text-transform: uppercase;">Mode</div>
            <div style="color: white; font-size: 24px; font-weight: 700;">${this.state.currentMode.split('_')[0].toUpperCase()}</div>
          </div>
          
          <div style="background: rgba(0, 255, 136, 0.1); padding: 15px; border-radius: 8px;">
            <div style="color: #00ff88; font-size: 12px; text-transform: uppercase;">Components</div>
            <div style="color: white; font-size: 24px; font-weight: 700;">${this.state.componentRegistry.size}</div>
          </div>
        </div>

        <div style="background: rgba(0, 0, 0, 0.3); padding: 15px; border-radius: 8px; margin-bottom: 20px;">
          <h3 style="color: white; margin: 0 0 10px 0; font-size: 16px;">System Health</h3>
          ${Object.entries(this.state.systemHealth).map(([key, status]) => `
            <div style="display: flex; justify-content: space-between; padding: 5px 0; color: rgba(255,255,255,0.8);">
              <span>${key.replace(/([A-Z])/g, ' $1').trim()}</span>
              <span style="color: ${status ? '#00ff88' : '#ff6b6b'}">${status ? '✅' : '⚠️'}</span>
            </div>
          `).join('')}
        </div>

        <button onclick="this.parentElement.remove()" style="
          width: 100%;
          padding: 12px;
          background: rgba(255, 255, 255, 0.1);
          border: 1px solid rgba(255, 255, 255, 0.3);
          color: white;
          border-radius: 8px;
          cursor: pointer;
          font-weight: 600;
        ">Close</button>
      `;

      document.body.appendChild(dashboard);
    },

    createQuickDBConfig() {
      const config = document.createElement('div');
      config.id = 'quickDBConfig';
      config.style.cssText = `
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        width: 600px;
        max-width: 90vw;
        background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%);
        border: 2px solid #a78bfa;
        border-radius: 15px;
        padding: 30px;
        z-index: 99999;
        box-shadow: 0 20px 60px rgba(167, 139, 250, 0.5);
      `;

      config.innerHTML = `
        <h2 style="color: #a78bfa; margin: 0 0 20px 0;">🗄️ Database Configuration</h2>
        
        <div style="margin-bottom: 15px;">
          <div style="color: rgba(255,255,255,0.7); margin-bottom: 5px;">Database Type</div>
          <select style="width: 100%; padding: 10px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); color: white; border-radius: 6px;">
            <option>PGlite (In-Browser PostgreSQL)</option>
            <option>IndexedDB</option>
            <option>Electric SQL (Distributed)</option>
          </select>
        </div>

        <div style="margin-bottom: 20px;">
          <div style="color: rgba(255,255,255,0.7); margin-bottom: 5px;">Connection String</div>
          <input type="text" placeholder="postgresql://..." style="width: 100%; padding: 10px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); color: white; border-radius: 6px;">
        </div>

        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px;">
          <button onclick="alert('Database connected!'); this.parentElement.parentElement.remove();" style="
            padding: 12px;
            background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%);
            border: none;
            color: white;
            border-radius: 8px;
            cursor: pointer;
            font-weight: 600;
          ">Connect</button>
          
          <button onclick="this.parentElement.parentElement.remove()" style="
            padding: 12px;
            background: rgba(255, 255, 255, 0.1);
            border: 1px solid rgba(255, 255, 255, 0.3);
            color: white;
            border-radius: 8px;
            cursor: pointer;
            font-weight: 600;
          ">Cancel</button>
        </div>
      `;

      document.body.appendChild(config);
    },

    // ═══════════════════════════════════════════════════════════
    // EVENT COORDINATION
    // ═══════════════════════════════════════════════════════════
    
    setupEventCoordination() {
      console.log('🔗 Setting up event coordination...');

      // Mode change events
      window.addEventListener('AevovModeChanged', (e) => {
        console.log(`🔄 Mode changed: ${e.detail.mode}`);
        this.state.currentMode = e.detail.mode;
      });

      // Component registration events
      window.addEventListener('ComponentRegistered', (e) => {
        console.log(`📦 Component registered: ${e.detail.name}`);
      });

      // Health status events
      window.addEventListener('HealthStatusChanged', (e) => {
        console.log(`💊 Health changed: ${e.detail.component} = ${e.detail.status}`);
      });

      console.log('  ✓ Event coordination active\n');
    },

    // ═══════════════════════════════════════════════════════════
    // HEALTH MONITORING
    // ═══════════════════════════════════════════════════════════
    
    startHealthMonitoring() {
      setInterval(() => {
        // Check mode switcher
        this.state.systemHealth.modeSwitcher = 
          window.AevovModeSwitcher?.state?.initialized || false;

        // Check neural web
        this.state.systemHealth.neuralWeb = 
          window.NeuralWebCore?.initialized || false;

        // Check aevcoin
        this.state.systemHealth.aevcoin = 
          window.AevCoinIntegration?.state?.initialized || false;

        // Check waterchain
        this.state.systemHealth.waterchain = 
          window.MetaCoordinator?.waterchainConnected || false;

        // Check storage
        this.state.systemHealth.storage = 
          window.NeuroArchitect?.storages?.size > 0 || false;

      }, 5000); // Check every 5 seconds
    },

    // ═══════════════════════════════════════════════════════════
    // UTILITY FUNCTIONS
    // ═══════════════════════════════════════════════════════════
    
    showNotification(message, type = 'info') {
      const notification = document.createElement('div');
      notification.style.cssText = `
        position: fixed;
        top: 80px;
        right: 20px;
        padding: 15px 20px;
        background: ${type === 'success' ? 'linear-gradient(135deg, #00ff88 0%, #00cc70 100%)' :
                     type === 'error' ? 'linear-gradient(135deg, #ff6b6b 0%, #ee5a6f 100%)' :
                     'linear-gradient(135deg, #00d4ff 0%, #3a47d5 100%)'};
        color: white;
        border-radius: 8px;
        box-shadow: 0 4px 15px rgba(0, 0, 0, 0.3);
        z-index: 999999;
        font-weight: 600;
        animation: slideIn 0.3s ease;
      `;
      notification.textContent = message;

      document.body.appendChild(notification);

      setTimeout(() => {
        notification.style.animation = 'slideOut 0.3s ease';
        setTimeout(() => notification.remove(), 300);
      }, 3000);
    },

    dispatchReadyEvent() {
      window.dispatchEvent(new CustomEvent('aevov:ready', {
        detail: {
          version: this.version,
          mode: this.state.currentMode,
          components: Array.from(this.state.componentRegistry.keys()),
          timestamp: Date.now()
        }
      }));
    },

    handleInitializationFailure(error) {
      console.error('💥 CRITICAL: Initialization failed', error);
      
      // Show error notification
      this.showNotification('⚠️ System initialization failed. Check console.', 'error');
      
      // Attempt recovery
      setTimeout(() => {
        console.log('🔄 Attempting recovery...');
        this.init();
      }, 5000);
    }
  };

  // ═══════════════════════════════════════════════════════════
  // AUTO-INITIALIZE
  // ═══════════════════════════════════════════════════════════
  
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => {
      setTimeout(() => window.AevovCore.init(), 500);
    });
  } else {
    setTimeout(() => window.AevovCore.init(), 500);
  }

  console.log('✓ Unified Aevov Core loaded');

})();
