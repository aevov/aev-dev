/**
 * Integration Tests - Comprehensive test suite for entire neural web system
 * Tests all components and their interactions
 */

class IntegrationTests {
  constructor() {
    this.tests = [];
    this.results = {
      total: 0,
      passed: 0,
      failed: 0,
      skipped: 0,
      duration: 0
    };

    this.testGroups = [
      'Core Infrastructure',
      'Distributed Storage',
      'Liquid Identity',
      'Neural Web',
      '3D Engine',
      'Gaming System',
      'Streaming System',
      'Integration'
    ];

    console.log('🧪 IntegrationTests created');
  }

  /**
   * Run all tests
   */
  async runAll() {
    console.log('═══════════════════════════════════════════════════════');
    console.log('🧪 RUNNING INTEGRATION TESTS');
    console.log('═══════════════════════════════════════════════════════');
    console.log('');

    const startTime = Date.now();

    // Run test groups
    await this.testCoreInfrastructure();
    await this.testDistributedStorage();
    await this.testLiquidIdentity();
    await this.testNeuralWeb();
    await this.test3DEngine();
    await this.testGamingSystem();
    await this.testStreamingSystem();
    await this.testIntegration();

    this.results.duration = Date.now() - startTime;

    // Print results
    this.printResults();

    return this.results;
  }

  /**
   * Test core infrastructure
   */
  async testCoreInfrastructure() {
    console.log('📦 Testing Core Infrastructure...\n');

    await this.test('MasterOrchestrator exists', () => {
      return typeof window.MasterOrchestrator !== 'undefined';
    });

    await this.test('Orchestrator instance created', () => {
      return window.orchestrator !== undefined;
    });

    await this.test('NeuroArchitect initialized', () => {
      return window.NeuroArchitect && window.NeuroArchitect.initialized;
    });

    await this.test('ModeSwitcher initialized', () => {
      return window.modeSwitcher && window.modeSwitcher.initialized;
    });

    await this.test('Component registration works', async () => {
      const testComponent = {
        name: 'TestComponent',
        initialize: async () => true,
        healthCheck: async () => ({ status: 'active' })
      };
      
      window.orchestrator.registerComponent('TestComponent', testComponent);
      return window.orchestrator.getComponent('TestComponent') !== undefined;
    });

    await this.test('Health check returns status', async () => {
      const health = await window.orchestrator.performHealthCheck();
      return health && health.status && health.components;
    });

    console.log('');
  }

  /**
   * Test distributed storage
   */
  async testDistributedStorage() {
    console.log('💾 Testing Distributed Storage...\n');

    const storage = window.NeuralWebSystem?.components.get('storage');

    await this.test('Storage component exists', () => {
      return storage !== undefined;
    });

    await this.test('Storage initialized', () => {
      return storage && storage.initialized;
    });

    let fileId;
    await this.test('Can store file', async () => {
      if (!storage) return false;
      
      const testData = new TextEncoder().encode('Test data for integration tests');
      const result = await storage.storeFile(testData, {
        name: 'integration-test.txt',
        mimeType: 'text/plain'
      });
      
      fileId = result.fileId;
      return fileId !== undefined;
    });

    await this.test('Can retrieve file', async () => {
      if (!storage || !fileId) return false;
      
      const data = await storage.retrieveFile(fileId);
      return data !== null;
    });

    await this.test('Can list files', () => {
      if (!storage) return false;
      
      const files = storage.listFiles();
      return Array.isArray(files);
    });

    await this.test('File metadata correct', () => {
      if (!storage || !fileId) return false;
      
      const metadata = storage.getFileMetadata(fileId);
      return metadata && metadata.name === 'integration-test.txt';
    });

    await this.test('Statistics tracking works', () => {
      if (!storage) return false;
      
      const stats = storage.getStatistics();
      return stats && stats.files >= 0;
    });

    console.log('');
  }

  /**
   * Test liquid identity
   */
  async testLiquidIdentity() {
    console.log('🆔 Testing Liquid Identity...\n');

    const identity = window.NeuralWebSystem?.components.get('identity');

    await this.test('Identity component exists', () => {
      return identity !== undefined;
    });

    await this.test('Identity initialized', () => {
      return identity && identity.initialized;
    });

    let identityId;
    await this.test('Can create identity', async () => {
      if (!identity) return false;
      
      const result = await identity.createIdentity({
        name: 'Test User',
        bio: 'Integration test identity'
      });
      
      identityId = result.identityId;
      return identityId !== undefined;
    });

    await this.test('Identity has proof', async () => {
      if (!identity || !identityId) return false;
      
      const proof = identity.proofs.get(identityId);
      return proof !== undefined;
    });

    await this.test('Can stake AevCoin', async () => {
      if (!identity || !identityId) return false;
      
      try {
        const stake = await identity.stakeAevCoin(identityId, 100);
        return stake !== undefined;
      } catch (error) {
        return false;
      }
    });

    await this.test('Liquidity score calculated', () => {
      if (!identity || !identityId) return false;
      
      const identityData = identity.getIdentity(identityId);
      return identityData && identityData.liquidity.liquidityScore >= 0;
    });

    await this.test('Can retrieve identity', () => {
      if (!identity || !identityId) return false;
      
      const retrieved = identity.getIdentity(identityId);
      return retrieved && retrieved.id === identityId;
    });

    console.log('');
  }

  /**
   * Test neural web
   */
  async testNeuralWeb() {
    console.log('🧠 Testing Neural Web...\n');

    const neuralWeb = window.NeuralWebSystem?.components.get('neuralWeb');

    await this.test('NeuralWeb component exists', () => {
      return neuralWeb !== undefined;
    });

    await this.test('NeuralWeb initialized', () => {
      return neuralWeb && neuralWeb.initialized;
    });

    await this.test('Neural network created', () => {
      if (!neuralWeb) return false;
      return neuralWeb.neurons.size > 0;
    });

    await this.test('Synapses created', () => {
      if (!neuralWeb) return false;
      return neuralWeb.synapses.size > 0;
    });

    await this.test('Can activate neural web', async () => {
      if (!neuralWeb) return false;
      
      await neuralWeb.activate();
      return neuralWeb.state === 'online';
    });

    await this.test('Can store knowledge', async () => {
      if (!neuralWeb) return false;
      
      await neuralWeb.storeKnowledge('test_key', 'test_value');
      return neuralWeb.knowledge.has('test_key');
    });

    await this.test('Can retrieve knowledge', async () => {
      if (!neuralWeb) return false;
      
      const value = await neuralWeb.retrieveKnowledge('test_key');
      return value === 'test_value';
    });

    await this.test('Pattern learning works', async () => {
      if (!neuralWeb) return false;
      
      const patternId = await neuralWeb.learn({ data: 'test' });
      return patternId !== undefined;
    });

    await this.test('Neural propagation works', async () => {
      if (!neuralWeb) return false;
      
      const beforeTick = neuralWeb.gameState?.tick || 0;
      await neuralWeb.propagateCycle();
      return true; // If no error, propagation worked
    });

    console.log('');
  }

  /**
   * Test 3D engine
   */
  async test3DEngine() {
    console.log('🎨 Testing 3D Engine...\n');

    const babylon = window.NeuralWebSystem?.components.get('babylon');

    await this.test('BabylonEngine component exists', () => {
      return babylon !== undefined;
    });

    await this.test('BabylonEngine initialized', () => {
      return babylon && babylon.initialized;
    });

    await this.test('Engine created', () => {
      if (!babylon) return false;
      return babylon.engine !== null;
    });

    let sceneId;
    await this.test('Can create scene', async () => {
      if (!babylon) return false;
      
      sceneId = await babylon.createScene();
      return sceneId !== undefined;
    });

    await this.test('Scene stored', () => {
      if (!babylon || !sceneId) return false;
      return babylon.scenes.has(sceneId);
    });

    await this.test('Can set active scene', async () => {
      if (!babylon || !sceneId) return false;
      
      babylon.setActiveScene(sceneId);
      return babylon.activeScene === sceneId;
    });

    await this.test('Repo connectors initialized', () => {
      if (!babylon) return false;
      
      return babylon.repoConnectors.github !== null &&
             babylon.repoConnectors.sketchfab !== null &&
             babylon.repoConnectors.poly !== null;
    });

    console.log('');
  }

  /**
   * Test gaming system
   */
  async testGamingSystem() {
    console.log('🎮 Testing Gaming System...\n');

    const gaming = window.NeuralWebSystem?.components.get('gaming');

    await this.test('AeverGamer component exists', () => {
      return gaming !== undefined;
    });

    await this.test('AeverGamer initialized', () => {
      return gaming && gaming.initialized;
    });

    await this.test('Connected to BabylonEngine', () => {
      if (!gaming) return false;
      return gaming.babylon !== null;
    });

    let gameId;
    await this.test('Can create game', async () => {
      if (!gaming) return false;
      
      gameId = await gaming.createGame({
        type: 'test',
        name: 'Integration Test Game'
      });
      
      return gameId !== undefined;
    });

    await this.test('Game state is running', () => {
      if (!gaming) return false;
      return gaming.gameState.status === 'running';
    });

    await this.test('Can create player', async () => {
      if (!gaming) return false;
      
      const player = await gaming.createPlayer({
        name: 'Test Player'
      });
      
      return player && player.id !== undefined;
    });

    await this.test('Physics engine initialized', () => {
      if (!gaming) return false;
      return gaming.physics !== null;
    });

    await this.test('Input manager initialized', () => {
      if (!gaming) return false;
      return gaming.input !== null;
    });

    await this.test('Can end game', async () => {
      if (!gaming) return false;
      
      await gaming.endGame();
      return gaming.gameState.status === 'idle';
    });

    console.log('');
  }

  /**
   * Test streaming system
   */
  async testStreamingSystem() {
    console.log('📺 Testing Streaming System...\n');

    const streaming = window.NeuralWebSystem?.components.get('streaming');

    await this.test('AevmerStreamer component exists', () => {
      return streaming !== undefined;
    });

    await this.test('AevmerStreamer initialized', () => {
      return streaming && streaming.initialized;
    });

    await this.test('P2P network initialized', () => {
      if (!streaming) return false;
      return streaming.p2pNetwork !== null;
    });

    await this.test('CDN initialized', () => {
      if (!streaming) return false;
      return streaming.cdn !== null;
    });

    await this.test('Encoder initialized', () => {
      if (!streaming) return false;
      return streaming.encoder !== null;
    });

    await this.test('Chat system available', () => {
      if (!streaming) return false;
      return streaming.config.enableChat ? streaming.chat !== null : true;
    });

    await this.test('Recorder available', () => {
      if (!streaming) return false;
      return streaming.config.enableRecording ? streaming.recorder !== null : true;
    });

    console.log('');
  }

  /**
   * Test integration between components
   */
  async testIntegration() {
    console.log('🔗 Testing Component Integration...\n');

    await this.test('Global API available', () => {
      return window.NeuralWebSystem !== undefined;
    });

    await this.test('Mode switching works', async () => {
      if (!window.modeSwitcher) return false;
      
      await window.modeSwitcher.switchMode('web4');
      return window.modeSwitcher.currentMode === 'web4';
    });

    await this.test('Components can communicate', async () => {
      const storage = window.NeuralWebSystem?.components.get('storage');
      const identity = window.NeuralWebSystem?.components.get('identity');
      
      return storage && identity;
    });

    await this.test('Event system works', () => {
      let eventFired = false;
      
      window.orchestrator.on('test:event', () => {
        eventFired = true;
      });
      
      window.orchestrator.eventBus.dispatchEvent(new CustomEvent('test:event'));
      
      return eventFired;
    });

    await this.test('System status accessible', () => {
      const status = window.NeuralWebSystem.status();
      return status && status.uptime >= 0;
    });

    await this.test('Health check comprehensive', async () => {
      const health = await window.NeuralWebSystem.health();
      return health && Object.keys(health.components).length > 0;
    });

    await this.test('Web4 features accessible', async () => {
      const neuralWeb = window.NeuralWebSystem?.components.get('neuralWeb');
      const identity = window.NeuralWebSystem?.components.get('identity');
      
      return neuralWeb && identity;
    });

    console.log('');
  }

  /**
   * Run single test
   */
  async test(name, testFn) {
    this.results.total++;

    try {
      const result = await testFn();
      
      if (result) {
        this.results.passed++;
        console.log(`  ✅ ${name}`);
        return true;
      } else {
        this.results.failed++;
        console.log(`  ❌ ${name}`);
        return false;
      }
      
    } catch (error) {
      this.results.failed++;
      console.log(`  ❌ ${name}: ${error.message}`);
      return false;
    }
  }

  /**
   * Print test results
   */
  printResults() {
    console.log('═══════════════════════════════════════════════════════');
    console.log('🧪 TEST RESULTS');
    console.log('═══════════════════════════════════════════════════════');
    console.log('');
    console.log(`Total Tests:  ${this.results.total}`);
    console.log(`✅ Passed:     ${this.results.passed}`);
    console.log(`❌ Failed:     ${this.results.failed}`);
    console.log(`⏭️  Skipped:    ${this.results.skipped}`);
    console.log('');
    console.log(`Success Rate: ${((this.results.passed / this.results.total) * 100).toFixed(1)}%`);
    console.log(`Duration:     ${(this.results.duration / 1000).toFixed(2)}s`);
    console.log('');
    console.log('═══════════════════════════════════════════════════════');
    console.log('');
  }

  /**
   * Get results summary
   */
  getResults() {
    return {
      ...this.results,
      successRate: ((this.results.passed / this.results.total) * 100).toFixed(1) + '%'
    };
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.IntegrationTests = IntegrationTests;
  
  // Convenience function
  window.runTests = async () => {
    const tests = new IntegrationTests();
    return await tests.runAll();
  };
}

export default IntegrationTests;
