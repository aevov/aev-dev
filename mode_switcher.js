/**
 * ModeSwitcher - Manages operational modes and transitions
 * Handles Web3, Web4, Neural, Offline, Gaming, Streaming modes
 */

class ModeSwitcher {
  constructor() {
    this.currentMode = 'web3';
    this.modes = {
      web3: {
        name: 'Web3 Mode',
        description: 'Standard decentralized web operation',
        features: ['blockchain', 'crypto', 'ipfs'],
        priority: 1
      },
      web4: {
        name: 'Web4 Neural Mode',
        description: 'Neural web with AI-driven protocols',
        features: ['neural', 'ai', 'autonomous', 'offline'],
        priority: 2
      },
      neural: {
        name: 'Pure Neural Mode',
        description: 'Brain-inspired networking without internet',
        features: ['offline', 'mesh', 'neurosymbolic'],
        priority: 3
      },
      offline: {
        name: 'Offline First Mode',
        description: 'Complete standalone operation',
        features: ['local', 'p2p', 'sync'],
        priority: 4
      },
      gaming: {
        name: 'Gaming Mode',
        description: 'Optimized for Aever gaming',
        features: ['lowlatency', '3d', 'streaming'],
        priority: 5
      },
      streaming: {
        name: 'Streaming Mode',
        description: 'Aevmer streaming optimization',
        features: ['video', 'p2p', 'distribution'],
        priority: 6
      },
      hybrid: {
        name: 'Hybrid Mode',
        description: 'Multi-mode operation',
        features: ['adaptive', 'dynamic'],
        priority: 7
      }
    };

    this.modeStack = ['web3'];
    this.transitionCallbacks = new Map();
    this.eventBus = new EventTarget();
    this.initialized = false;

    console.log('🔀 ModeSwitcher initialized');
  }

  /**
   * Initialize ModeSwitcher with orchestrator
   */
  async initialize(orchestrator) {
    if (this.initialized) return;

    this.orchestrator = orchestrator;
    
    // Detect initial mode based on environment
    this.detectInitialMode();
    
    // Setup mode persistence
    this.loadSavedMode();
    
    this.initialized = true;
    console.log(`✓ ModeSwitcher initialized in ${this.currentMode} mode`);
    
    return true;
  }

  /**
   * Detect initial mode based on environment
   */
  detectInitialMode() {
    // Check if offline
    if (!navigator.onLine) {
      this.currentMode = 'offline';
      return;
    }

    // Check for Web3 capabilities
    if (typeof window.ethereum !== 'undefined' || typeof window.web3 !== 'undefined') {
      this.currentMode = 'web3';
      return;
    }

    // Check for gaming context
    if (window.location.href.includes('game') || window.location.href.includes('aever')) {
      this.currentMode = 'gaming';
      return;
    }

    // Default to web3
    this.currentMode = 'web3';
  }

  /**
   * Load saved mode from storage
   */
  loadSavedMode() {
    try {
      const saved = JSON.parse(localStorage.getItem('neuroweb_mode'));
      if (saved && this.modes[saved]) {
        this.currentMode = saved;
        console.log(`📂 Loaded saved mode: ${saved}`);
      }
    } catch (error) {
      console.warn('Could not load saved mode:', error);
    }
  }

  /**
   * Save current mode to storage
   */
  saveMode() {
    try {
      localStorage.setItem('neuroweb_mode', JSON.stringify(this.currentMode));
    } catch (error) {
      console.warn('Could not save mode:', error);
    }
  }

  /**
   * Switch to a specific mode
   */
  async switchMode(targetMode, options = {}) {
    if (!this.modes[targetMode]) {
      throw new Error(`Invalid mode: ${targetMode}`);
    }

    if (this.currentMode === targetMode && !options.force) {
      console.log(`Already in ${targetMode} mode`);
      return false;
    }

    console.log(`🔀 Switching from ${this.currentMode} to ${targetMode}...`);

    const previousMode = this.currentMode;

    try {
      // Pre-transition callbacks
      await this.executeCallbacks('pre', previousMode, targetMode);

      // Transition
      await this.performTransition(previousMode, targetMode, options);

      // Update state
      this.currentMode = targetMode;
      this.modeStack.push(targetMode);
      
      // Keep stack manageable
      if (this.modeStack.length > 10) {
        this.modeStack.shift();
      }

      // Save mode
      this.saveMode();

      // Post-transition callbacks
      await this.executeCallbacks('post', previousMode, targetMode);

      // Emit event
      this.eventBus.dispatchEvent(new CustomEvent('mode:changed', {
        detail: {
          from: previousMode,
          to: targetMode,
          timestamp: Date.now()
        }
      }));

      console.log(`✓ Switched to ${targetMode} mode`);
      return true;

    } catch (error) {
      console.error(`❌ Mode switch failed:`, error);
      
      // Rollback
      this.currentMode = previousMode;
      
      throw error;
    }
  }

  /**
   * Perform the actual mode transition
   */
  async performTransition(from, to, options) {
    // Get components that need to be reconfigured
    const components = this.orchestrator?.components || new Map();

    for (const [name, component] of components.entries()) {
      if (typeof component.instance.onModeChange === 'function') {
        try {
          await component.instance.onModeChange(from, to, options);
          console.log(`  ✓ ${name} adapted to ${to} mode`);
        } catch (error) {
          console.error(`  ❌ ${name} failed to adapt:`, error);
          if (!options.ignoreErrors) {
            throw error;
          }
        }
      }
    }

    // Mode-specific transitions
    switch (to) {
      case 'web4':
        await this.activateWeb4Features();
        break;
      case 'neural':
        await this.activateNeuralFeatures();
        break;
      case 'offline':
        await this.activateOfflineFeatures();
        break;
      case 'gaming':
        await this.activateGamingFeatures();
        break;
      case 'streaming':
        await this.activateStreamingFeatures();
        break;
    }
  }

  /**
   * Activate Web4 neural features
   */
  async activateWeb4Features() {
    console.log('  🧠 Activating Web4 neural features...');
    
    // Initialize neural protocols
    if (this.orchestrator) {
      const neuralWeb = this.orchestrator.getComponent('NeuralWeb');
      if (neuralWeb) {
        await neuralWeb.activate();
      }
    }

    // Enable liquid identity
    const liquidIdentity = this.orchestrator?.getComponent('LiquidIdentity');
    if (liquidIdentity) {
      await liquidIdentity.enableWeb4Mode();
    }
  }

  /**
   * Activate pure neural features
   */
  async activateNeuralFeatures() {
    console.log('  🧠 Activating pure neural mode...');
    
    // Disable internet-dependent features
    // Enable mesh networking
    // Activate neurosymbolic protocols
  }

  /**
   * Activate offline-first features
   */
  async activateOfflineFeatures() {
    console.log('  📴 Activating offline mode...');
    
    // Enable local storage
    const storage = this.orchestrator?.getComponent('DistributedStorage');
    if (storage) {
      await storage.enableOfflineMode();
    }

    // Sync data for offline use
  }

  /**
   * Activate gaming optimizations
   */
  async activateGamingFeatures() {
    console.log('  🎮 Activating gaming mode...');
    
    // Low latency optimizations
    // 3D engine activation
    const babylon = this.orchestrator?.getComponent('BabylonEngine');
    if (babylon) {
      await babylon.optimize('gaming');
    }
  }

  /**
   * Activate streaming optimizations
   */
  async activateStreamingFeatures() {
    console.log('  📺 Activating streaming mode...');
    
    // Enable P2P video distribution
    // Optimize bandwidth
  }

  /**
   * Register callback for mode transitions
   */
  onModeChange(stage, callback) {
    if (stage !== 'pre' && stage !== 'post') {
      throw new Error('Stage must be "pre" or "post"');
    }

    if (!this.transitionCallbacks.has(stage)) {
      this.transitionCallbacks.set(stage, []);
    }

    this.transitionCallbacks.get(stage).push(callback);
  }

  /**
   * Execute transition callbacks
   */
  async executeCallbacks(stage, from, to) {
    const callbacks = this.transitionCallbacks.get(stage) || [];
    
    for (const callback of callbacks) {
      try {
        await callback(from, to);
      } catch (error) {
        console.error(`Callback error in ${stage} stage:`, error);
      }
    }
  }

  /**
   * Get current mode information
   */
  getCurrentMode() {
    return {
      mode: this.currentMode,
      info: this.modes[this.currentMode],
      history: this.modeStack.slice(-5)
    };
  }

  /**
   * Check if mode is available
   */
  isModeAvailable(mode) {
    return this.modes.hasOwnProperty(mode);
  }

  /**
   * Get all available modes
   */
  getAvailableModes() {
    return Object.keys(this.modes).map(key => ({
      key,
      ...this.modes[key]
    }));
  }

  /**
   * Check if feature is enabled in current mode
   */
  hasFeature(feature) {
    return this.modes[this.currentMode]?.features.includes(feature) || false;
  }

  /**
   * Enable hybrid mode with multiple features
   */
  async enableHybridMode(features = []) {
    await this.switchMode('hybrid');
    
    // Activate specific features from different modes
    for (const feature of features) {
      // Find which mode provides this feature
      for (const [mode, config] of Object.entries(this.modes)) {
        if (config.features.includes(feature)) {
          console.log(`Enabling ${feature} from ${mode}`);
          // Activate specific feature
          break;
        }
      }
    }
  }

  /**
   * Revert to previous mode
   */
  async revertMode() {
    if (this.modeStack.length < 2) {
      console.log('No previous mode to revert to');
      return false;
    }

    const previousMode = this.modeStack[this.modeStack.length - 2];
    return await this.switchMode(previousMode);
  }

  /**
   * Health check
   */
  async healthCheck() {
    return {
      status: 'active',
      currentMode: this.currentMode,
      initialized: this.initialized,
      modesAvailable: Object.keys(this.modes).length
    };
  }

  /**
   * Shutdown
   */
  async shutdown() {
    console.log('🛑 ModeSwitcher shutting down...');
    this.saveMode();
    this.initialized = false;
  }
}

// Global instance
if (typeof window !== 'undefined') {
  window.ModeSwitcher = ModeSwitcher;
  
  if (!window.modeSwitcher) {
    window.modeSwitcher = new ModeSwitcher();
    console.log('🔀 Global ModeSwitcher instance created');
  }
}

export default ModeSwitcher;
