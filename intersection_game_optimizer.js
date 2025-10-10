/**
 * AEVOV GAME ENGINE - INTERSECTION OBSERVER OPTIMIZER
 * Advanced viewport-based performance optimization for game streaming
 * 
 * Features:
 * - Intelligent visibility-based rendering
 * - Dynamic level/chunk streaming
 * - Resource prioritization & lazy loading
 * - Performance-based auto-tuning
 * - GPU memory management
 * - Frame rate optimization
 * - Predictive preloading
 * - Multi-threshold zones (visible, near, far, extreme)
 * - Debug visualization
 * 
 * Integrates with: aevmer_gamer_engine.js
 */

(function() {
    'use strict';

    console.log('🎮 Loading Intersection Observer Game Optimizer...');

    const GameIntersectionOptimizer = {
        // Configuration
        config: {
            // Visibility zones (multi-threshold)
            zones: {
                immediate: { threshold: 1.0, margin: '0px' },      // Fully visible
                visible: { threshold: 0.5, margin: '0px' },        // 50% visible
                near: { threshold: 0, margin: '100px' },           // 100px before entering
                far: { threshold: 0, margin: '500px' },            // 500px preload zone
                extreme: { threshold: 0, margin: '1000px' }        // 1000px far distance
            },

            // Performance settings
            performance: {
                targetFPS: 60,
                maxGameObjects: 1000,
                chunkSize: 512,                    // pixels
                enablePredictiveLoading: true,
                enableGPUOptimization: true,
                enableAdaptiveQuality: true
            },

            // Streaming settings
            streaming: {
                enableChunkStreaming: true,
                maxActiveChunks: 9,                // 3x3 grid around player
                preloadDistance: 2,                // chunks ahead
                unloadDistance: 4,                 // chunks to keep loaded
                compressionEnabled: true
            },

            // Resource priorities
            priorities: {
                player: 100,
                enemies: 80,
                items: 60,
                environment: 40,
                effects: 30,
                background: 10
            },

            // Debug
            debug: false,
            showZones: false
        },

        // State
        state: {
            initialized: false,
            observers: new Map(),              // Zone name -> IntersectionObserver
            gameObjects: new Map(),            // Element -> GameObject data
            activeChunks: new Set(),           // Currently loaded chunks
            loadingChunks: new Set(),          // Chunks being loaded
            visibilityMap: new Map(),          // Element -> visibility state
            performanceMetrics: {
                fps: 60,
                frameTime: 16.67,
                drawCalls: 0,
                activeObjects: 0,
                memoryUsage: 0
            },
            scrollVelocity: { x: 0, y: 0 },    // For predictive loading
            lastScrollPos: { x: 0, y: 0 }
        },

        /**
         * Initialize the optimizer
         */
        async init(gameContainer) {
            if (this.state.initialized) return;

            console.log('🔧 Initializing Intersection Observer Game Optimizer...');

            this.gameContainer = gameContainer || document.getElementById('game-container');
            
            if (!this.gameContainer) {
                console.error('❌ Game container not found');
                return false;
            }

            // Create multi-threshold observers
            this.createObservers();

            // Set up scroll velocity tracking
            this.setupScrollTracking();

            // Set up performance monitoring
            this.setupPerformanceMonitoring();

            // Set up GPU optimization
            if (this.config.performance.enableGPUOptimization) {
                this.setupGPUOptimization();
            }

            // Set up chunk streaming
            if (this.config.streaming.enableChunkStreaming) {
                this.setupChunkStreaming();
            }

            // Debug visualization
            if (this.config.debug) {
                this.setupDebugVisualization();
            }

            this.state.initialized = true;
            console.log('✅ Intersection Observer Game Optimizer initialized');

            return true;
        },

        /**
         * Create multi-threshold intersection observers
         */
        createObservers() {
            console.log('  📡 Creating multi-zone observers...');

            Object.entries(this.config.zones).forEach(([zoneName, config]) => {
                const observer = new IntersectionObserver(
                    (entries) => this.handleIntersection(entries, zoneName),
                    {
                        root: this.gameContainer,
                        rootMargin: config.margin,
                        threshold: config.threshold
                    }
                );

                this.state.observers.set(zoneName, observer);
                console.log(`    ✓ ${zoneName} zone created (margin: ${config.margin})`);
            });
        },

        /**
         * Register a game object for observation
         */
        registerGameObject(element, objectData) {
            if (!element) return;

            const gameObject = {
                element: element,
                type: objectData.type || 'generic',
                priority: this.config.priorities[objectData.type] || 50,
                active: false,
                visible: false,
                zone: null,
                data: objectData,
                resources: {
                    loaded: false,
                    loading: false,
                    textures: [],
                    animations: [],
                    sounds: []
                },
                performance: {
                    lastUpdate: 0,
                    updateInterval: 16.67,  // ms (60fps)
                    complexity: objectData.complexity || 1
                }
            };

            this.state.gameObjects.set(element, gameObject);

            // Observe with all zones
            this.state.observers.forEach(observer => {
                observer.observe(element);
            });

            console.log(`🎯 Registered: ${objectData.type} (priority: ${gameObject.priority})`);
        },

        /**
         * Unregister game object
         */
        unregisterGameObject(element) {
            if (!this.state.gameObjects.has(element)) return;

            // Stop observing
            this.state.observers.forEach(observer => {
                observer.unobserve(element);
            });

            // Unload resources
            const gameObject = this.state.gameObjects.get(element);
            this.unloadResources(gameObject);

            this.state.gameObjects.delete(element);
        },

        /**
         * Handle intersection changes
         */
        handleIntersection(entries, zoneName) {
            entries.forEach(entry => {
                const gameObject = this.state.gameObjects.get(entry.target);
                if (!gameObject) return;

                const isIntersecting = entry.isIntersecting;
                const intersectionRatio = entry.intersectionRatio;

                // Update visibility state
                if (!this.state.visibilityMap.has(entry.target)) {
                    this.state.visibilityMap.set(entry.target, {});
                }
                this.state.visibilityMap.get(entry.target)[zoneName] = isIntersecting;

                // Determine current zone (highest priority)
                gameObject.zone = this.determineCurrentZone(entry.target);
                gameObject.visible = intersectionRatio > 0;

                // Apply zone-based optimizations
                this.applyZoneOptimizations(gameObject, zoneName, isIntersecting, intersectionRatio);

                // Update game object state
                this.updateGameObjectState(gameObject);
            });
        },

        /**
         * Determine current zone for element
         */
        determineCurrentZone(element) {
            const visibility = this.state.visibilityMap.get(element) || {};
            
            // Priority order
            const zoneOrder = ['immediate', 'visible', 'near', 'far', 'extreme'];
            
            for (const zone of zoneOrder) {
                if (visibility[zone]) return zone;
            }
            
            return 'offscreen';
        },

        /**
         * Apply zone-based optimizations
         */
        applyZoneOptimizations(gameObject, zoneName, isIntersecting, ratio) {
            switch (zoneName) {
                case 'immediate':
                    if (isIntersecting) {
                        this.enableFullRendering(gameObject);
                        this.setUpdateRate(gameObject, 60); // Full FPS
                    }
                    break;

                case 'visible':
                    if (isIntersecting) {
                        this.enableStandardRendering(gameObject);
                        this.setUpdateRate(gameObject, 60);
                        this.loadResources(gameObject, 'high');
                    }
                    break;

                case 'near':
                    if (isIntersecting) {
                        this.enableLowDetailRendering(gameObject);
                        this.setUpdateRate(gameObject, 30); // Half FPS
                        this.loadResources(gameObject, 'medium');
                    }
                    break;

                case 'far':
                    if (isIntersecting) {
                        this.preloadResources(gameObject);
                        this.setUpdateRate(gameObject, 15); // Quarter FPS
                    }
                    break;

                case 'extreme':
                    if (isIntersecting) {
                        this.prepareForLoading(gameObject);
                    } else {
                        this.unloadResources(gameObject);
                    }
                    break;
            }
        },

        /**
         * Update game object state
         */
        updateGameObjectState(gameObject) {
            const now = performance.now();

            // Check if update is needed based on update rate
            if (now - gameObject.performance.lastUpdate < gameObject.performance.updateInterval) {
                return;
            }

            gameObject.performance.lastUpdate = now;

            // Dispatch custom event for game engine
            const event = new CustomEvent('gameobject:update', {
                detail: {
                    element: gameObject.element,
                    zone: gameObject.zone,
                    visible: gameObject.visible,
                    active: gameObject.active,
                    type: gameObject.type,
                    priority: gameObject.priority
                }
            });
            gameObject.element.dispatchEvent(event);
        },

        /**
         * RENDERING MODES
         */
        enableFullRendering(gameObject) {
            gameObject.active = true;
            gameObject.element.style.display = '';
            gameObject.element.style.willChange = 'transform';
            gameObject.element.classList.add('full-render');
            gameObject.element.classList.remove('low-render', 'culled');
        },

        enableStandardRendering(gameObject) {
            gameObject.active = true;
            gameObject.element.style.display = '';
            gameObject.element.classList.add('standard-render');
            gameObject.element.classList.remove('low-render', 'culled');
        },

        enableLowDetailRendering(gameObject) {
            gameObject.active = true;
            gameObject.element.style.display = '';
            gameObject.element.classList.add('low-render');
            gameObject.element.classList.remove('full-render', 'standard-render');
            
            // Reduce quality
            if (this.config.performance.enableAdaptiveQuality) {
                this.reduceQuality(gameObject);
            }
        },

        disableRendering(gameObject) {
            gameObject.active = false;
            gameObject.element.style.display = 'none';
            gameObject.element.style.willChange = 'auto';
            gameObject.element.classList.add('culled');
            gameObject.element.classList.remove('full-render', 'standard-render', 'low-render');
        },

        /**
         * Set update rate (FPS control)
         */
        setUpdateRate(gameObject, fps) {
            gameObject.performance.updateInterval = 1000 / fps;
        },

        /**
         * RESOURCE MANAGEMENT
         */
        async loadResources(gameObject, priority = 'medium') {
            if (gameObject.resources.loaded || gameObject.resources.loading) return;

            gameObject.resources.loading = true;

            try {
                // Load based on priority
                if (priority === 'high') {
                    await this.loadAllResources(gameObject);
                } else if (priority === 'medium') {
                    await this.loadEssentialResources(gameObject);
                } else {
                    await this.loadMinimalResources(gameObject);
                }

                gameObject.resources.loaded = true;
                console.log(`✓ Loaded resources for ${gameObject.type} (${priority})`);
            } catch (error) {
                console.error('Failed to load resources:', error);
            } finally {
                gameObject.resources.loading = false;
            }
        },

        async preloadResources(gameObject) {
            // Lightweight preload for far objects
            if (!gameObject.resources.loading) {
                setTimeout(() => this.loadResources(gameObject, 'low'), 100);
            }
        },

        unloadResources(gameObject) {
            if (!gameObject.resources.loaded) return;

            // Unload textures, animations, etc.
            gameObject.resources.textures.forEach(texture => {
                if (texture.dispose) texture.dispose();
            });

            gameObject.resources.textures = [];
            gameObject.resources.animations = [];
            gameObject.resources.sounds = [];
            gameObject.resources.loaded = false;

            console.log(`♻️ Unloaded resources for ${gameObject.type}`);
        },

        async loadAllResources(gameObject) {
            // Load high-quality textures, animations, sounds
            // Implementation depends on your game assets
        },

        async loadEssentialResources(gameObject) {
            // Load medium-quality essentials
        },

        async loadMinimalResources(gameObject) {
            // Load bare minimum
        },

        prepareForLoading(gameObject) {
            // Mark for loading but don't load yet
            gameObject.element.classList.add('prepare-load');
        },

        /**
         * CHUNK STREAMING SYSTEM
         */
        setupChunkStreaming() {
            console.log('  🗺️ Setting up chunk streaming...');

            this.chunkGrid = new Map(); // chunkKey -> chunk data

            // Create chunk observer
            this.chunkObserver = new IntersectionObserver(
                (entries) => this.handleChunkIntersection(entries),
                {
                    root: this.gameContainer,
                    rootMargin: `${this.config.streaming.preloadDistance * this.config.performance.chunkSize}px`,
                    threshold: 0
                }
            );
        },

        createChunk(x, y) {
            const chunkKey = `${x},${y}`;
            
            if (this.chunkGrid.has(chunkKey)) {
                return this.chunkGrid.get(chunkKey);
            }

            const chunk = {
                x, y,
                key: chunkKey,
                element: null,
                loaded: false,
                loading: false,
                gameObjects: [],
                priority: this.calculateChunkPriority(x, y)
            };

            this.chunkGrid.set(chunkKey, chunk);
            return chunk;
        },

        async loadChunk(chunk) {
            if (chunk.loaded || chunk.loading) return;

            chunk.loading = true;
            this.state.loadingChunks.add(chunk.key);

            try {
                // Load chunk data
                const chunkData = await this.fetchChunkData(chunk);
                
                // Create chunk element
                chunk.element = this.createChunkElement(chunk, chunkData);
                
                // Observe chunk
                if (chunk.element) {
                    this.chunkObserver.observe(chunk.element);
                }

                // Load game objects in chunk
                await this.loadChunkGameObjects(chunk, chunkData);

                chunk.loaded = true;
                this.state.activeChunks.add(chunk.key);
                this.state.loadingChunks.delete(chunk.key);

                console.log(`✓ Loaded chunk ${chunk.key}`);
            } catch (error) {
                console.error(`Failed to load chunk ${chunk.key}:`, error);
            } finally {
                chunk.loading = false;
            }
        },

        unloadChunk(chunk) {
            if (!chunk.loaded) return;

            // Unload game objects
            chunk.gameObjects.forEach(obj => {
                this.unregisterGameObject(obj.element);
            });

            // Remove chunk element
            if (chunk.element && chunk.element.parentNode) {
                chunk.element.parentNode.removeChild(chunk.element);
            }

            // Unobserve
            if (chunk.element) {
                this.chunkObserver.unobserve(chunk.element);
            }

            chunk.loaded = false;
            chunk.gameObjects = [];
            this.state.activeChunks.delete(chunk.key);

            console.log(`♻️ Unloaded chunk ${chunk.key}`);
        },

        handleChunkIntersection(entries) {
            entries.forEach(entry => {
                const chunkKey = entry.target.dataset.chunkKey;
                const chunk = this.chunkGrid.get(chunkKey);
                
                if (!chunk) return;

                if (entry.isIntersecting) {
                    // Load nearby chunks
                    this.loadNearbyChunks(chunk);
                } else {
                    // Check if chunk should be unloaded
                    const distance = this.calculateChunkDistance(chunk);
                    if (distance > this.config.streaming.unloadDistance) {
                        this.unloadChunk(chunk);
                    }
                }
            });
        },

        async loadNearbyChunks(centerChunk) {
            const range = this.config.streaming.preloadDistance;
            
            for (let dx = -range; dx <= range; dx++) {
                for (let dy = -range; dy <= range; dy++) {
                    const x = centerChunk.x + dx;
                    const y = centerChunk.y + dy;
                    
                    const chunk = this.createChunk(x, y);
                    
                    if (!chunk.loaded && !chunk.loading) {
                        await this.loadChunk(chunk);
                    }
                }
            }
        },

        calculateChunkPriority(x, y) {
            // Distance from center (player position)
            const centerX = 0, centerY = 0; // Update with player position
            const distance = Math.sqrt(Math.pow(x - centerX, 2) + Math.pow(y - centerY, 2));
            return Math.max(0, 100 - distance * 10);
        },

        calculateChunkDistance(chunk) {
            const centerX = 0, centerY = 0; // Update with player position
            return Math.sqrt(Math.pow(chunk.x - centerX, 2) + Math.pow(chunk.y - centerY, 2));
        },

        async fetchChunkData(chunk) {
            // Fetch from server or generate procedurally
            // This is a placeholder - implement based on your game
            return {
                terrain: [],
                objects: [],
                enemies: [],
                items: []
            };
        },

        createChunkElement(chunk, chunkData) {
            const div = document.createElement('div');
            div.className = 'game-chunk';
            div.dataset.chunkKey = chunk.key;
            div.style.cssText = `
                position: absolute;
                left: ${chunk.x * this.config.performance.chunkSize}px;
                top: ${chunk.y * this.config.performance.chunkSize}px;
                width: ${this.config.performance.chunkSize}px;
                height: ${this.config.performance.chunkSize}px;
            `;
            
            this.gameContainer.appendChild(div);
            return div;
        },

        async loadChunkGameObjects(chunk, chunkData) {
            // Create game objects from chunk data
            // Implementation depends on your game structure
        },

        /**
         * SCROLL VELOCITY TRACKING (Predictive Loading)
         */
        setupScrollTracking() {
            console.log('  🎯 Setting up predictive loading...');

            let lastTime = performance.now();

            const updateVelocity = () => {
                const now = performance.now();
                const deltaTime = now - lastTime;

                const scrollX = this.gameContainer.scrollLeft;
                const scrollY = this.gameContainer.scrollTop;

                this.state.scrollVelocity.x = (scrollX - this.state.lastScrollPos.x) / deltaTime;
                this.state.scrollVelocity.y = (scrollY - this.state.lastScrollPos.y) / deltaTime;

                this.state.lastScrollPos.x = scrollX;
                this.state.lastScrollPos.y = scrollY;

                lastTime = now;

                // Predict future position
                if (this.config.performance.enablePredictiveLoading) {
                    this.predictivePreload();
                }
            };

            this.gameContainer.addEventListener('scroll', () => {
                requestAnimationFrame(updateVelocity);
            });
        },

        predictivePreload() {
            // Predict where user will scroll and preload
            const predictedX = this.state.lastScrollPos.x + this.state.scrollVelocity.x * 500;
            const predictedY = this.state.lastScrollPos.y + this.state.scrollVelocity.y * 500;

            // Find chunks at predicted position
            const chunkX = Math.floor(predictedX / this.config.performance.chunkSize);
            const chunkY = Math.floor(predictedY / this.config.performance.chunkSize);

            const chunk = this.createChunk(chunkX, chunkY);
            
            if (!chunk.loaded && !chunk.loading) {
                this.loadChunk(chunk);
            }
        },

        /**
         * GPU OPTIMIZATION
         */
        setupGPUOptimization() {
            console.log('  🎨 Setting up GPU optimization...');

            // Use will-change for visible objects only
            this.state.gameObjects.forEach(gameObject => {
                if (gameObject.visible && gameObject.zone === 'immediate') {
                    gameObject.element.style.willChange = 'transform';
                } else {
                    gameObject.element.style.willChange = 'auto';
                }
            });

            // Monitor GPU memory
            this.monitorGPUMemory();
        },

        monitorGPUMemory() {
            if (performance.memory) {
                const usage = performance.memory.usedJSHeapSize / performance.memory.jsHeapSizeLimit;
                this.state.performanceMetrics.memoryUsage = usage;

                if (usage > 0.8) {
                    console.warn('⚠️ High memory usage, unloading far objects...');
                    this.aggressiveCleanup();
                }
            }
        },

        aggressiveCleanup() {
            // Unload extreme and far objects
            this.state.gameObjects.forEach(gameObject => {
                if (gameObject.zone === 'extreme' || gameObject.zone === 'far') {
                    this.unloadResources(gameObject);
                    this.disableRendering(gameObject);
                }
            });
        },

        /**
         * PERFORMANCE MONITORING
         */
        setupPerformanceMonitoring() {
            console.log('  📊 Setting up performance monitoring...');

            let lastTime = performance.now();
            let frames = 0;

            const measurePerformance = () => {
                const now = performance.now();
                frames++;

                if (now - lastTime >= 1000) {
                    this.state.performanceMetrics.fps = frames;
                    this.state.performanceMetrics.frameTime = 1000 / frames;
                    this.state.performanceMetrics.activeObjects = 
                        Array.from(this.state.gameObjects.values()).filter(o => o.active).length;

                    // Auto-adjust quality based on FPS
                    if (this.config.performance.enableAdaptiveQuality) {
                        this.adaptQuality();
                    }

                    frames = 0;
                    lastTime = now;
                }

                requestAnimationFrame(measurePerformance);
            };

            measurePerformance();
        },

        adaptQuality() {
            const fps = this.state.performanceMetrics.fps;
            const target = this.config.performance.targetFPS;

            if (fps < target * 0.8) {
                // FPS too low, reduce quality
                console.warn(`⚠️ FPS (${fps}) below target (${target}), reducing quality...`);
                this.reduceOverallQuality();
            } else if (fps > target * 1.1 && this.qualityLevel < 3) {
                // FPS good, can increase quality
                this.increaseOverallQuality();
            }
        },

        reduceQuality(gameObject) {
            // Reduce texture quality, disable shadows, etc.
            gameObject.element.classList.add('quality-low');
        },

        reduceOverallQuality() {
            // Increase culling distance
            this.state.gameObjects.forEach(gameObject => {
                if (gameObject.zone === 'near') {
                    this.setUpdateRate(gameObject, 15);
                    this.reduceQuality(gameObject);
                }
            });
        },

        increaseOverallQuality() {
            this.state.gameObjects.forEach(gameObject => {
                if (gameObject.zone === 'near') {
                    this.setUpdateRate(gameObject, 30);
                }
            });
        },

        /**
         * DEBUG VISUALIZATION
         */
        setupDebugVisualization() {
            console.log('  🐛 Setting up debug visualization...');

            const debugPanel = document.createElement('div');
            debugPanel.id = 'intersection-debug';
            debugPanel.style.cssText = `
                position: fixed;
                top: 10px;
                right: 10px;
                background: rgba(0, 0, 0, 0.8);
                color: #0f0;
                padding: 10px;
                font-family: monospace;
                font-size: 12px;
                z-index: 10000;
                border: 1px solid #0f0;
                border-radius: 4px;
            `;

            const updateDebug = () => {
                const metrics = this.state.performanceMetrics;
                
                debugPanel.innerHTML = `
                    <strong>🎮 Intersection Observer Debug</strong><br>
                    FPS: ${metrics.fps}<br>
                    Frame Time: ${metrics.frameTime.toFixed(2)}ms<br>
                    Active Objects: ${metrics.activeObjects}<br>
                    Total Objects: ${this.state.gameObjects.size}<br>
                    Active Chunks: ${this.state.activeChunks.size}<br>
                    Loading Chunks: ${this.state.loadingChunks.size}<br>
                    Memory: ${(metrics.memoryUsage * 100).toFixed(1)}%<br>
                    Scroll Vel: ${this.state.scrollVelocity.x.toFixed(2)}, ${this.state.scrollVelocity.y.toFixed(2)}
                `;

                requestAnimationFrame(updateDebug);
            };

            document.body.appendChild(debugPanel);
            updateDebug();

            // Show zone boundaries
            if (this.config.showZones) {
                this.visualizeZones();
            }
        },

        visualizeZones() {
            const overlay = document.createElement('div');
            overlay.style.cssText = `
                position: absolute;
                top: 0; left: 0; right: 0; bottom: 0;
                pointer-events: none;
                z-index: 9999;
            `;

            this.state.gameObjects.forEach(gameObject => {
                const rect = gameObject.element.getBoundingClientRect();
                const zoneIndicator = document.createElement('div');
                zoneIndicator.style.cssText = `
                    position: absolute;
                    left: ${rect.left}px;
                    top: ${rect.top}px;
                    width: ${rect.width}px;
                    height: ${rect.height}px;
                    border: 2px solid ${this.getZoneColor(gameObject.zone)};
                `;
                overlay.appendChild(zoneIndicator);
            });

            this.gameContainer.appendChild(overlay);
        },

        getZoneColor(zone) {
            const colors = {
                immediate: '#00ff00',
                visible: '#00ff88',
                near: '#ffff00',
                far: '#ff9900',
                extreme: '#ff0000',
                offscreen: '#666666'
            };
            return colors[zone] || '#ffffff';
        },

        /**
         * PUBLIC API
         */
        getMetrics() {
            return { ...this.state.performanceMetrics };
        },

        getActiveObjects() {
            return Array.from(this.state.gameObjects.values()).filter(o => o.active);
        },

        getVisibilityState(element) {
            return this.state.visibilityMap.get(element) || {};
        },

        setConfig(newConfig) {
            Object.assign(this.config, newConfig);
        },

        // Manual control
        forceLoad(element) {
            const gameObject = this.state.gameObjects.get(element);
            if (gameObject) {
                this.loadResources(gameObject, 'high');
                this.enableFullRendering(gameObject);
            }
        },

        forceUnload(element) {
            const gameObject = this.state.gameObjects.get(element);
            if (gameObject) {
                this.unloadResources(gameObject);
                this.disableRendering(gameObject);
            }
        },

        destroy() {
            // Clean up all observers
            this.state.observers.forEach(observer => observer.disconnect());
            if (this.chunkObserver) this.chunkObserver.disconnect();
            
            this.state.gameObjects.clear();
            this.state.activeChunks.clear();
            this.state.initialized = false;
        }
    };

    // Export to window
    window.GameIntersectionOptimizer = GameIntersectionOptimizer;

    // Auto-initialize if game container exists
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            const gameContainer = document.getElementById('game-container');
            if (gameContainer) {
                GameIntersectionOptimizer.init(gameContainer);
            }
        });
    } else {
        const gameContainer = document.getElementById('game-container');
        if (gameContainer) {
            GameIntersectionOptimizer.init(gameContainer);
        }
    }

    console.log('✅ Intersection Observer Game Optimizer loaded');

})();

/**
 * USAGE EXAMPLES:
 * 
 * // Initialize
 * await GameIntersectionOptimizer.init(document.getElementById('game-container'));
 * 
 * // Register game objects
 * const player = document.getElementById('player');
 * GameIntersectionOptimizer.registerGameObject(player, {
 *     type: 'player',
 *     complexity: 5
 * });
 * 
 * // Listen for updates
 * player.addEventListener('gameobject:update', (e) => {
 *     console.log('Player zone:', e.detail.zone);
 *     console.log('Player visible:', e.detail.visible);
 * });
 * 
 * // Get performance metrics
 * const metrics = GameIntersectionOptimizer.getMetrics();
 * console.log('FPS:', metrics.fps);
 * 
 * // Enable debug mode
 * GameIntersectionOptimizer.config.debug = true;
 * GameIntersectionOptimizer.config.showZones = true;
 */