/**
 * Panel Functions - Feature implementations for control panel
 */

// Helper to show notification
function showNotification(message, type = 'info') {
  console.log(`[${type.toUpperCase()}] ${message}`);
  
  // Create notification element
  const notification = document.createElement('div');
  notification.style.cssText = `
    position: fixed;
    top: 20px;
    left: 50%;
    transform: translateX(-50%);
    background: ${type === 'error' ? '#ef4444' : type === 'success' ? '#22c55e' : '#3b82f6'};
    color: white;
    padding: 15px 25px;
    border-radius: 10px;
    box-shadow: 0 10px 30px rgba(0,0,0,0.3);
    z-index: 1000000;
    animation: slideDown 0.3s ease;
    font-family: 'Segoe UI', sans-serif;
  `;
  notification.textContent = message;
  
  document.body.appendChild(notification);
  
  setTimeout(() => {
    notification.style.animation = 'slideUp 0.3s ease';
    setTimeout(() => notification.remove(), 300);
  }, 3000);
}

// System Control Functions
async function initializeSystem() {
  showNotification('Initializing Neural Web System...', 'info');
  
  try {
    if (window.NeuroArchitect && !window.NeuroArchitect.initialized) {
      await window.NeuroArchitect.initialize();
      showNotification('System initialized successfully!', 'success');
    } else if (window.systemBootstrap) {
      showNotification('System already initialized', 'info');
    } else {
      // Try to bootstrap
      if (window.SystemBootstrap) {
        const bootstrap = new window.SystemBootstrap();
        await bootstrap.bootstrap();
        window.systemBootstrap = bootstrap;
        showNotification('System bootstrapped successfully!', 'success');
      } else {
        showNotification('SystemBootstrap not available', 'error');
      }
    }
  } catch (error) {
    showNotification(`Initialization failed: ${error.message}`, 'error');
  }
}

async function performHealthCheck() {
  showNotification('Performing health check...', 'info');
  
  try {
    if (window.NeuralWebSystem && window.NeuralWebSystem.health) {
      const health = await window.NeuralWebSystem.health();
      console.log('Health Check:', health);
      
      const issues = health.issues?.length || 0;
      if (issues === 0) {
        showNotification('System healthy! All components operational', 'success');
      } else {
        showNotification(`Health check complete: ${issues} issue(s) found`, 'info');
      }
    } else {
      showNotification('NeuralWebSystem not ready', 'error');
    }
  } catch (error) {
    showNotification(`Health check failed: ${error.message}`, 'error');
  }
}

function viewSystemStatus() {
  try {
    if (window.NeuralWebSystem && window.NeuralWebSystem.status) {
      const status = window.NeuralWebSystem.status();
      console.log('System Status:', status);
      showNotification('System status logged to console', 'info');
    } else {
      showNotification('NeuralWebSystem not ready', 'error');
    }
  } catch (error) {
    showNotification(`Status check failed: ${error.message}`, 'error');
  }
}

async function runTests() {
  showNotification('Running integration tests...', 'info');
  
  try {
    if (window.runTests) {
      const results = await window.runTests();
      showNotification(`Tests complete: ${results.passed}/${results.total} passed`, 
        results.failed === 0 ? 'success' : 'info');
    } else {
      showNotification('Test suite not available', 'error');
    }
  } catch (error) {
    showNotification(`Tests failed: ${error.message}`, 'error');
  }
}

// Mode Switching
async function switchMode(mode) {
  showNotification(`Switching to ${mode} mode...`, 'info');
  
  try {
    if (window.NeuralWebSystem && window.NeuralWebSystem.switchMode) {
      await window.NeuralWebSystem.switchMode(mode);
      
      // Update UI
      document.querySelectorAll('.mode-btn').forEach(btn => {
        btn.classList.remove('active');
        if (btn.getAttribute('data-mode') === mode) {
          btn.classList.add('active');
        }
      });
      
      showNotification(`Switched to ${mode} mode`, 'success');
    } else {
      showNotification('Mode switching not available', 'error');
    }
  } catch (error) {
    showNotification(`Mode switch failed: ${error.message}`, 'error');
  }
}

// Storage Functions
async function storeFile() {
  showNotification('Storing test file...', 'info');
  
  try {
    const storage = window.NeuralWebSystem?.components?.get('storage');
    if (!storage) {
      showNotification('Storage system not available', 'error');
      return;
    }
    
    const testData = new TextEncoder().encode('Test file from control panel - ' + Date.now());
    const result = await storage.storeFile(testData, {
      name: 'test-' + Date.now() + '.txt',
      mimeType: 'text/plain'
    });
    
    showNotification(`File stored: ${result.fileId.substr(0, 20)}...`, 'success');
  } catch (error) {
    showNotification(`Store failed: ${error.message}`, 'error');
  }
}

async function retrieveFile() {
  const storage = window.NeuralWebSystem?.components?.get('storage');
  if (!storage) {
    showNotification('Storage system not available', 'error');
    return;
  }
  
  const files = storage.listFiles();
  if (files.length === 0) {
    showNotification('No files to retrieve', 'info');
    return;
  }
  
  try {
    const fileId = files[0].id;
    const data = await storage.retrieveFile(fileId);
    const text = new TextDecoder().decode(data);
    console.log('Retrieved file:', text);
    showNotification('File retrieved successfully', 'success');
  } catch (error) {
    showNotification(`Retrieve failed: ${error.message}`, 'error');
  }
}

function listFiles() {
  const storage = window.NeuralWebSystem?.components?.get('storage');
  if (!storage) {
    showNotification('Storage system not available', 'error');
    return;
  }
  
  const files = storage.listFiles();
  console.log('Files:', files);
  showNotification(`${files.length} file(s) - check console`, 'info');
}

function storageStats() {
  const storage = window.NeuralWebSystem?.components?.get('storage');
  if (!storage) {
    showNotification('Storage system not available', 'error');
    return;
  }
  
  const stats = storage.getStatistics();
  console.log('Storage Statistics:', stats);
  showNotification('Storage stats logged to console', 'info');
}

// Identity Functions
async function createIdentity() {
  showNotification('Creating liquid identity...', 'info');
  
  try {
    const identity = window.NeuralWebSystem?.components?.get('identity');
    if (!identity) {
      showNotification('Identity system not available', 'error');
      return;
    }
    
    const result = await identity.createIdentity({
      name: 'User-' + Date.now(),
      bio: 'Created from control panel'
    });
    
    showNotification(`Identity created: ${result.identityId.substr(0, 20)}...`, 'success');
  } catch (error) {
    showNotification(`Identity creation failed: ${error.message}`, 'error');
  }
}

async function stakeAevCoin() {
  showNotification('Staking AevCoin...', 'info');
  showNotification('AevCoin staking: Select identity first', 'info');
}

async function migrateIdentity() {
  showNotification('Identity migration...', 'info');
  showNotification('Migration: Select identity and target platform', 'info');
}

function identityStats() {
  const identity = window.NeuralWebSystem?.components?.get('identity');
  if (!identity) {
    showNotification('Identity system not available', 'error');
    return;
  }
  
  const stats = identity.getStatistics();
  console.log('Identity Statistics:', stats);
  showNotification('Identity stats logged to console', 'info');
}

// Neural Web Functions
async function activateNeuralWeb() {
  showNotification('Activating Neural Web...', 'info');
  
  try {
    const neuralWeb = window.NeuralWebSystem?.components?.get('neuralWeb');
    if (!neuralWeb) {
      showNotification('Neural Web not available', 'error');
      return;
    }
    
    await neuralWeb.activate();
    showNotification('Neural Web activated!', 'success');
  } catch (error) {
    showNotification(`Activation failed: ${error.message}`, 'error');
  }
}

async function storeKnowledge() {
  showNotification('Storing knowledge...', 'info');
  
  try {
    const neuralWeb = window.NeuralWebSystem?.components?.get('neuralWeb');
    if (!neuralWeb) {
      showNotification('Neural Web not available', 'error');
      return;
    }
    
    await neuralWeb.storeKnowledge('test_' + Date.now(), {
      data: 'Test knowledge from control panel',
      timestamp: Date.now()
    });
    
    showNotification('Knowledge stored', 'success');
  } catch (error) {
    showNotification(`Store failed: ${error.message}`, 'error');
  }
}

async function retrieveKnowledge() {
  const neuralWeb = window.NeuralWebSystem?.components?.get('neuralWeb');
  if (!neuralWeb) {
    showNotification('Neural Web not available', 'error');
    return;
  }
  
  showNotification('Enter knowledge key in console: neuralWeb.retrieveKnowledge("key")', 'info');
}

function neuralStats() {
  const neuralWeb = window.NeuralWebSystem?.components?.get('neuralWeb');
  if (!neuralWeb) {
    showNotification('Neural Web not available', 'error');
    return;
  }
  
  const stats = neuralWeb.getStatistics();
  console.log('Neural Statistics:', stats);
  showNotification('Neural stats logged to console', 'info');
}

// 3D Engine Functions
async function createScene() {
  showNotification('Creating 3D scene...', 'info');
  
  try {
    const babylon = window.NeuralWebSystem?.components?.get('babylon');
    if (!babylon) {
      showNotification('3D Engine not available', 'error');
      return;
    }
    
    const sceneId = await babylon.createScene();
    showNotification(`Scene created: ${sceneId}`, 'success');
  } catch (error) {
    showNotification(`Scene creation failed: ${error.message}`, 'error');
  }
}

function loadModel() {
  showNotification('Model loading: Provide URL in console', 'info');
  showNotification('Example: babylon.loadModel("url", options)', 'info');
}

function show3DView() {
  const babylon = window.NeuralWebSystem?.components?.get('babylon');
  if (!babylon) {
    showNotification('3D Engine not available', 'error');
    return;
  }
  
  babylon.show();
  showNotification('3D view shown', 'success');
}

function hide3DView() {
  const babylon = window.NeuralWebSystem?.components?.get('babylon');
  if (!babylon) {
    showNotification('3D Engine not available', 'error');
    return;
  }
  
  babylon.hide();
  showNotification('3D view hidden', 'success');
}

// Gaming Functions
async function createGame() {
  showNotification('Creating game...', 'info');
  
  try {
    const gaming = window.NeuralWebSystem?.components?.get('gaming');
    if (!gaming) {
      showNotification('Gaming system not available', 'error');
      return;
    }
    
    const gameId = await gaming.createGame({
      type: 'test',
      name: 'Control Panel Game'
    });
    
    showNotification(`Game created: ${gameId}`, 'success');
  } catch (error) {
    showNotification(`Game creation failed: ${error.message}`, 'error');
  }
}

function joinGame() {
  showNotification('Join game: Provide game ID in console', 'info');
}

async function endGame() {
  try {
    const gaming = window.NeuralWebSystem?.components?.get('gaming');
    if (!gaming) {
      showNotification('Gaming system not available', 'error');
      return;
    }
    
    await gaming.endGame();
    showNotification('Game ended', 'success');
  } catch (error) {
    showNotification(`End game failed: ${error.message}`, 'error');
  }
}

function gamingStats() {
  const gaming = window.NeuralWebSystem?.components?.get('gaming');
  if (!gaming) {
    showNotification('Gaming system not available', 'error');
    return;
  }
  
  const stats = gaming.getStatistics();
  console.log('Gaming Statistics:', stats);
  showNotification('Gaming stats logged to console', 'info');
}

// Streaming Functions
async function startStream() {
  showNotification('Starting stream...', 'info');
  
  try {
    const streaming = window.NeuralWebSystem?.components?.get('streaming');
    if (!streaming) {
      showNotification('Streaming system not available', 'error');
      return;
    }
    
    const result = await streaming.startStream({
      video: true,
      audio: true
    });
    
    showNotification('Stream started!', 'success');
  } catch (error) {
    showNotification(`Stream start failed: ${error.message}`, 'error');
  }
}

function connectViewer() {
  showNotification('Connect viewer: Provide viewer ID in console', 'info');
}

async function stopStream() {
  try {
    const streaming = window.NeuralWebSystem?.components?.get('streaming');
    if (!streaming) {
      showNotification('Streaming system not available', 'error');
      return;
    }
    
    await streaming.stopStream();
    showNotification('Stream stopped', 'success');
  } catch (error) {
    showNotification(`Stop stream failed: ${error.message}`, 'error');
  }
}

function streamingStats() {
  const streaming = window.NeuralWebSystem?.components?.get('streaming');
  if (!streaming) {
    showNotification('Streaming system not available', 'error');
    return;
  }
  
  const stats = streaming.getStatistics();
  console.log('Streaming Statistics:', stats);
  showNotification('Streaming stats logged to console', 'info');
}

// Add CSS for animations
const style = document.createElement('style');
style.textContent = `
  @keyframes slideDown {
    from {
      transform: translateX(-50%) translateY(-100%);
      opacity: 0;
    }
    to {
      transform: translateX(-50%) translateY(0);
      opacity: 1;
    }
  }
  
  @keyframes slideUp {
    from {
      transform: translateX(-50%) translateY(0);
      opacity: 1;
    }
    to {
      transform: translateX(-50%) translateY(-100%);
      opacity: 0;
    }
  }
`;
document.head.appendChild(style);

console.log('✅ Panel functions loaded');
