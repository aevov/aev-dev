/**
 * NeuroArchitect Core - System bootstrap and component integration
 * Fixes initialization issues and provides proper API surface
 */

class NeuroArchitectCore {
  constructor() {
    this.version = '4.0.0';
    this.components = new Map();
    this.storageBackends = new Map();
    this.initialized = false;
    this.config = {
      autoInit: true,
      debugMode: true,
      offlineFirst: true
    };

    console.log('🏛️ NeuroArchitect Core initializing...');
    
    // Create orchestrator if not exists
    if (!window.orchestrator) {
      window.orchestrator = new (window.MasterOrchestrator || class {})();
    }

    // Create mode switcher if not exists
    if (!window.modeSwitcher) {
      window.modeSwitcher = new (window.ModeSwitcher || class {})();
    }

    this.orchestrator = window.orchestrator;
    this.modeSwitcher = window.modeSwitcher;
  }

  /**
   * Initialize the entire NeuroArchitect system
   */
  async initialize() {
    if (this.initialized) {
      console.log('NeuroArchitect already initialized');
      return this;
    }

    console.log('🚀 Initializing NeuroArchitect System...');

    try {
      // Phase 1: Bootstrap core components
      await this.bootstrapCore();

      // Phase 2: Register mode switcher
      this.orchestrator.registerComponent('ModeSwitcher', this.modeSwitcher, {
        priority: 100,
        dependencies: []
      });

      // Phase 3: Initialize stub components (will be replaced by actual implementations)
      await this.initializeStubComponents();

      // Phase 4: Initialize orchestrator
      await this.orchestrator.initializeAll();

      this.initialized = true;
      console.log('✅ NeuroArchitect System initialized successfully');

      return this;
    } catch (error) {
      console.error('❌ NeuroArchitect initialization failed:', error);
      throw error;
    }
  }

  /**
   * Bootstrap core systems
   */
  async bootstrapCore() {
    console.log('🔧 Bootstrapping core systems...');

    // Setup global error handling
    this.setupErrorHandling();

    // Initialize event bus
    this.eventBus = new EventTarget();

    // Setup storage API
    this.setupStorageAPI();

    console.log('✓ Core systems bootstrapped');
  }

  /**
   * Setup proper storage API to fix registerStorage error
   */
  setupStorageAPI() {
    // This is the missing API that was causing errors
    this.registerStorage = (name, backend) => {
      console.log(`📦 Registering storage backend: ${name}`);
      
      this.storageBackends.set(name, {
        name,
        backend,
        registeredAt: Date.now(),
        status: 'active'
      });

      return true;
    };

    // Additional storage methods
    this.getStorage = (name) => {
      const storage = this.storageBackends.get(name);
      return storage?.backend;
    };

    this.listStorageBackends = () => {
      return Array.from(this.storageBackends.keys());
    };
  }

  /**
   * Initialize stub components that will be replaced by full implementations
   */
  async initializeStubComponents() {
    console.log('🔌 Initializing component stubs...');

    // MetaCoordinator stub
    if (!this.orchestrator.getComponent('MetaCoordinator')) {
      const metaCoordinator = {
        name: 'MetaCoordinator',
        initialize: async () => {
          console.log('  ✓ MetaCoordinator initialized (stub)');
          return true;
        },
        healthCheck: async () => ({ status: 'active' })
      };
      
      this.orchestrator.registerComponent('MetaCoordinator', metaCoordinator, {
        priority: 90,
        dependencies: []
      });
    }

    // ClientEngine stub
    if (!this.orchestrator.getComponent('ClientEngine')) {
      const clientEngine = {
        name: 'ClientEngine',
        initialize: async () => {
          console.log('  ✓ ClientEngine initialized (stub)');
          return true;
        },
        healthCheck: async () => ({ status: 'active' })
      };
      
      this.orchestrator.registerComponent('ClientEngine', clientEngine, {
        priority: 85,
        dependencies: ['MetaCoordinator']
      });
    }

    // MeshCoreClient stub
    if (!this.orchestrator.getComponent('MeshCoreClient')) {
      const meshCoreClient = {
        name: 'MeshCoreClient',
        peers: new Map(),
        initialize: async () => {
          console.log('  ✓ MeshCoreClient initialized (stub)');
          return true;
        },
        healthCheck: async () => ({ 
          status: 'active',
          peerCount: 0
        })
      };
      
      this.orchestrator.registerComponent('MeshCoreClient', meshCoreClient, {
        priority: 80,
        dependencies: ['ClientEngine']
      });
    }

    // MultiStorageManager stub
    if (!this.orchestrator.getComponent('MultiStorageManager')) {
      const multiStorageManager = {
        name: 'MultiStorageManager',
        storages: new Map(),
        initialize: async (orchestrator) => {
          console.log('  ✓ MultiStorageManager initialized (stub)');
          
          // Register with NeuroArchitect
          if (window.NeuroArchitect?.registerStorage) {
            window.NeuroArchitect.registerStorage('local', this);
          }
          
          return true;
        },
        healthCheck: async () => ({ 
          status: 'active',
          backends: 1
        })
      };
      
      this.orchestrator.registerComponent('MultiStorageManager', multiStorageManager, {
        priority: 75,
        dependencies: ['MeshCoreClient']
      });
    }

    console.log('✓ Component stubs initialized');
  }

  /**
   * Setup global error handling
   */
  setupErrorHandling() {
    window.addEventListener('error', (event) => {
      console.error('🚨 Global error:', event.error);
      this.eventBus.dispatchEvent(new CustomEvent('system:error', {
        detail: { error: event.error }
      }));
    });

    window.addEventListener('unhandledrejection', (event) => {
      console.error('🚨 Unhandled promise rejection:', event.reason);
      this.eventBus.dispatchEvent(new CustomEvent('system:rejection', {
        detail: { reason: event.reason }
      }));
    });
  }

  /**
   * Register a new component
   */
  registerComponent(name, component, config) {
    return this.orchestrator.registerComponent(name, component, config);
  }

  /**
   * Get a component by name
   */
  getComponent(name) {
    return this.orchestrator.getComponent(name);
  }

  /**
   * Check system health
   */
  async healthCheck() {
    const orchestratorHealth = await this.orchestrator.performHealthCheck();
    
    return {
      status: this.initialized ? 'active' : 'initializing',
      version: this.version,
      initialized: this.initialized,
      orchestrator: orchestratorHealth,
      storageBackends: this.storageBackends.size,
      timestamp: Date.now()
    };
  }

  /**
   * Get system status
   */
  getStatus() {
    return {
      version: this.version,
      initialized: this.initialized,
      mode: this.modeSwitcher?.currentMode || 'unknown',
      components: this.orchestrator?.getStatus(),
      storageBackends: Array.from(this.storageBackends.keys())
    };
  }

  /**
   * Switch system mode
   */
  async switchMode(mode, options) {
    return await this.modeSwitcher.switchMode(mode, options);
  }

  /**
   * Subscribe to system events
   */
  on(event, callback) {
    this.eventBus.addEventListener(event, callback);
  }

  /**
   * Unsubscribe from system events
   */
  off(event, callback) {
    this.eventBus.removeEventListener(event, callback);
  }

  /**
   * Emit system event
   */
  emit(event, detail) {
    this.eventBus.dispatchEvent(new CustomEvent(event, { detail }));
  }

  /**
   * Shutdown the system
   */
  async shutdown() {
    console.log('🛑 Shutting down NeuroArchitect System...');
    
    await this.orchestrator.shutdown();
    
    this.initialized = false;
    console.log('✅ NeuroArchitect System shut down');
  }
}

// Create and initialize global instance
if (typeof window !== 'undefined') {
  // Initialize NeuroArchitect
  window.NeuroArchitect = new NeuroArchitectCore();

  // Auto-initialize
  if (window.NeuroArchitect.config.autoInit) {
    window.addEventListener('DOMContentLoaded', async () => {
      try {
        await window.NeuroArchitect.initialize();
        console.log('🎉 NeuroArchitect ready!');
      } catch (error) {
        console.error('Failed to auto-initialize NeuroArchitect:', error);
      }
    });
  }

  // Expose convenience methods
  window.neuroInit = () => window.NeuroArchitect.initialize();
  window.neuroHealth = () => window.NeuroArchitect.healthCheck();
  window.neuroStatus = () => window.NeuroArchitect.getStatus();
}

export default NeuroArchitectCore;
