import React, { useState, useEffect } from 'react';
import { Brain, Network, Cpu, Zap, Shield, Database, Activity, Settings, Power, Wifi, WifiOff } from 'lucide-react';

const Web4Dashboard = () => {
  const [web4Active, setWeb4Active] = useState(false);
  const [neuralStats, setNeuralStats] = useState({
    neurons: 1000,
    synapses: 4500,
    patterns: 0,
    routes: 0,
    state: 'offline'
  });
  const [identityStats, setIdentityStats] = useState({
    identities: 0,
    liquidityScore: 0,
    reputation: 0
  });
  const [storageStats, setStorageStats] = useState({
    files: 0,
    chunks: 0,
    peers: 0
  });
  const [mode, setMode] = useState('web3');
  const [config, setConfig] = useState({
    offlineFirst: true,
    neuralLearning: true,
    autoSync: true,
    encryption: true
  });

  // Initialize systems
  useEffect(() => {
    initializeSystems();
    
    const interval = setInterval(() => {
      updateStats();
    }, 2000);

    return () => clearInterval(interval);
  }, []);

  const initializeSystems = async () => {
    console.log('🚀 Initializing Web4 systems...');
    
    // Systems would be initialized here
    // For demo, we'll simulate initialization
    setTimeout(() => {
      console.log('✅ Systems initialized');
    }, 1000);
  };

  const updateStats = () => {
    if (web4Active) {
      setNeuralStats(prev => ({
        ...prev,
        patterns: prev.patterns + Math.floor(Math.random() * 3),
        routes: prev.routes + Math.floor(Math.random() * 2)
      }));
    }
  };

  const activateWeb4 = async () => {
    console.log('🧠 Activating Web4 Neural Web...');
    
    setWeb4Active(true);
    setMode('web4');
    
    setNeuralStats(prev => ({ ...prev, state: 'active' }));
    
    // Simulate activation
    setTimeout(() => {
      console.log('✅ Web4 Neural Web activated');
    }, 1000);
  };

  const deactivateWeb4 = () => {
    console.log('🛑 Deactivating Web4...');
    setWeb4Active(false);
    setNeuralStats(prev => ({ ...prev, state: 'offline' }));
  };

  const switchMode = (newMode) => {
    console.log(`🔀 Switching to ${newMode} mode...`);
    setMode(newMode);
  };

  const StatCard = ({ icon: Icon, label, value, color }) => (
    <div className="bg-gray-800 rounded-lg p-4 border border-gray-700">
      <div className="flex items-center gap-3">
        <div className={`p-2 rounded-lg ${color}`}>
          <Icon size={24} className="text-white" />
        </div>
        <div>
          <div className="text-gray-400 text-sm">{label}</div>
          <div className="text-white text-xl font-bold">{value}</div>
        </div>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-900 text-white p-6">
      {/* Header */}
      <div className="max-w-7xl mx-auto">
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-4xl font-bold bg-gradient-to-r from-purple-400 to-pink-600 bg-clip-text text-transparent">
              Web4 Neural Dashboard
            </h1>
            <p className="text-gray-400 mt-2">NeuroArchitect Control Center</p>
          </div>
          
          {/* Web4 Activation Button */}
          <button
            onClick={web4Active ? deactivateWeb4 : activateWeb4}
            className={`px-8 py-4 rounded-lg font-bold text-lg transition-all transform hover:scale-105 ${
              web4Active 
                ? 'bg-gradient-to-r from-purple-600 to-pink-600 shadow-lg shadow-purple-500/50' 
                : 'bg-gray-700 hover:bg-gray-600'
            }`}
          >
            <div className="flex items-center gap-3">
              {web4Active ? <Power size={24} /> : <Brain size={24} />}
              {web4Active ? 'Web4 Active' : 'Activate Web4'}
            </div>
          </button>
        </div>

        {/* Status Bar */}
        <div className="bg-gray-800 rounded-lg p-4 mb-6 border border-gray-700">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="flex items-center gap-2">
                {neuralStats.state === 'active' ? (
                  <Wifi className="text-green-400" size={20} />
                ) : (
                  <WifiOff className="text-gray-400" size={20} />
                )}
                <span className="text-sm">
                  Status: <span className={neuralStats.state === 'active' ? 'text-green-400' : 'text-gray-400'}>
                    {neuralStats.state}
                  </span>
                </span>
              </div>
              
              <div className="h-4 w-px bg-gray-700" />
              
              <div className="flex items-center gap-2">
                <Activity className="text-blue-400" size={20} />
                <span className="text-sm">Mode: <span className="text-blue-400">{mode}</span></span>
              </div>
            </div>
            
            {/* Mode Switcher */}
            <div className="flex gap-2">
              {['web3', 'web4', 'neural', 'offline'].map((m) => (
                <button
                  key={m}
                  onClick={() => switchMode(m)}
                  className={`px-4 py-2 rounded-lg text-sm font-medium transition ${
                    mode === m
                      ? 'bg-purple-600 text-white'
                      : 'bg-gray-700 text-gray-400 hover:bg-gray-600'
                  }`}
                >
                  {m.toUpperCase()}
                </button>
              ))}
            </div>
          </div>
        </div>

        {/* Stats Grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
          <StatCard 
            icon={Brain} 
            label="Neural Neurons" 
            value={neuralStats.neurons.toLocaleString()} 
            color="bg-purple-600"
          />
          <StatCard 
            icon={Network} 
            label="Active Synapses" 
            value={neuralStats.synapses.toLocaleString()} 
            color="bg-blue-600"
          />
          <StatCard 
            icon={Zap} 
            label="Patterns Learned" 
            value={neuralStats.patterns} 
            color="bg-yellow-600"
          />
          <StatCard 
            icon={Activity} 
            label="Routes Discovered" 
            value={neuralStats.routes} 
            color="bg-green-600"
          />
        </div>

        {/* Main Content Grid */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
          {/* Neural Network Panel */}
          <div className="bg-gray-800 rounded-lg p-6 border border-gray-700">
            <div className="flex items-center gap-3 mb-4">
              <Brain className="text-purple-400" size={24} />
              <h2 className="text-xl font-bold">Neural Network</h2>
            </div>
            
            <div className="space-y-4">
              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-gray-400">Neural Activation</span>
                  <span className="text-white">
                    {web4Active ? '87%' : '0%'}
                  </span>
                </div>
                <div className="w-full bg-gray-700 rounded-full h-2">
                  <div 
                    className="bg-gradient-to-r from-purple-600 to-pink-600 h-2 rounded-full transition-all duration-1000"
                    style={{ width: web4Active ? '87%' : '0%' }}
                  />
                </div>
              </div>
              
              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-gray-400">Learning Rate</span>
                  <span className="text-white">
                    {web4Active ? '0.01' : '0.00'}
                  </span>
                </div>
                <div className="w-full bg-gray-700 rounded-full h-2">
                  <div 
                    className="bg-gradient-to-r from-blue-600 to-cyan-600 h-2 rounded-full transition-all duration-1000"
                    style={{ width: web4Active ? '65%' : '0%' }}
                  />
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4 mt-4">
                <div className="bg-gray-700 rounded p-3">
                  <div className="text-gray-400 text-sm">Synaptic Strength</div>
                  <div className="text-2xl font-bold text-purple-400">
                    {web4Active ? '0.76' : '0.00'}
                  </div>
                </div>
                <div className="bg-gray-700 rounded p-3">
                  <div className="text-gray-400 text-sm">Propagation Speed</div>
                  <div className="text-2xl font-bold text-blue-400">
                    {web4Active ? '142ms' : '—'}
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Liquid Identity Panel */}
          <div className="bg-gray-800 rounded-lg p-6 border border-gray-700">
            <div className="flex items-center gap-3 mb-4">
              <Shield className="text-blue-400" size={24} />
              <h2 className="text-xl font-bold">Liquid Identity</h2>
            </div>
            
            <div className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="bg-gray-700 rounded p-3">
                  <div className="text-gray-400 text-sm">Identities</div>
                  <div className="text-2xl font-bold text-blue-400">{identityStats.identities}</div>
                </div>
                <div className="bg-gray-700 rounded p-3">
                  <div className="text-gray-400 text-sm">Liquidity Score</div>
                  <div className="text-2xl font-bold text-green-400">{identityStats.liquidityScore}</div>
                </div>
              </div>

              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-gray-400">Reputation</span>
                  <span className="text-white">{identityStats.reputation}</span>
                </div>
                <div className="w-full bg-gray-700 rounded-full h-2">
                  <div 
                    className="bg-gradient-to-r from-green-600 to-emerald-600 h-2 rounded-full"
                    style={{ width: `${Math.min(100, identityStats.reputation)}%` }}
                  />
                </div>
              </div>

              <button className="w-full bg-blue-600 hover:bg-blue-700 text-white py-2 rounded-lg font-medium transition">
                Create Liquid Identity
              </button>
              
              <button className="w-full bg-gray-700 hover:bg-gray-600 text-white py-2 rounded-lg font-medium transition">
                Stake AevCoin
              </button>
            </div>
          </div>
        </div>

        {/* Distributed Storage Panel */}
        <div className="bg-gray-800 rounded-lg p-6 border border-gray-700 mb-6">
          <div className="flex items-center gap-3 mb-4">
            <Database className="text-yellow-400" size={24} />
            <h2 className="text-xl font-bold">Distributed Storage</h2>
          </div>
          
          <div className="grid grid-cols-3 gap-4">
            <div className="bg-gray-700 rounded p-4">
              <div className="text-gray-400 text-sm mb-1">Files Stored</div>
              <div className="text-3xl font-bold text-white">{storageStats.files}</div>
            </div>
            <div className="bg-gray-700 rounded p-4">
              <div className="text-gray-400 text-sm mb-1">Total Chunks</div>
              <div className="text-3xl font-bold text-white">{storageStats.chunks}</div>
            </div>
            <div className="bg-gray-700 rounded p-4">
              <div className="text-gray-400 text-sm mb-1">Connected Peers</div>
              <div className="text-3xl font-bold text-white">{storageStats.peers}</div>
            </div>
          </div>
        </div>

        {/* Configuration Panel */}
        <div className="bg-gray-800 rounded-lg p-6 border border-gray-700">
          <div className="flex items-center gap-3 mb-4">
            <Settings className="text-gray-400" size={24} />
            <h2 className="text-xl font-bold">Configuration</h2>
          </div>
          
          <div className="grid grid-cols-2 gap-4">
            {Object.entries(config).map(([key, value]) => (
              <label key={key} className="flex items-center justify-between bg-gray-700 rounded p-4 cursor-pointer hover:bg-gray-600 transition">
                <span className="text-white capitalize">{key.replace(/([A-Z])/g, ' $1')}</span>
                <input
                  type="checkbox"
                  checked={value}
                  onChange={(e) => setConfig(prev => ({ ...prev, [key]: e.target.checked }))}
                  className="w-5 h-5 text-purple-600 rounded focus:ring-purple-500"
                />
              </label>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
};

export default Web4Dashboard;
