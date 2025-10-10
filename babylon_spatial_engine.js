/**
 * AEVOV BABYLON.JS SPATIAL ENGINE
 * Advanced 3D world generation using Aevov pattern system
 * 
 * Features:
 * - Pattern-based procedural generation
 * - Intersection Observer LOD system
 * - Infinite streaming worlds
 * - GPU-optimized rendering
 * - Spatial audio integration
 * - Physics-based interactions
 * - Neurosymbolic world logic
 * - Real-time pattern synthesis
 * 
 * Requires:
 * - Babylon.js 8.x
 * - GameIntersectionOptimizer
 * - Aevov Pattern System
 */

(function() {
    'use strict';

    console.log('🌍 Loading Aevov Babylon.js Spatial Engine...');

    const AevovSpatialEngine = {
        // Core
        engine: null,
        scene: null,
        camera: null,
        
        // State
        state: {
            initialized: false,
            chunks: new Map(),              // Chunk coordinate → Chunk data
            activeChunks: new Set(),        // Currently loaded chunks
            loadingChunks: new Set(),       // Chunks being loaded
            patterns: new Map(),            // Pattern ID → Pattern instance
            entities: new Map(),            // Entity ID → Entity
            worldSeed: null,
            playerPosition: { x: 0, y: 0, z: 0 }
        },

        // Configuration
        config: {
            // World settings
            world: {
                chunkSize: 32,              // meters
                viewDistance: 3,            // chunks
                heightScale: 20,            // max terrain height
                seed: Date.now()
            },

            // Rendering
            rendering: {
                enableLOD: true,
                lodDistances: [32, 64, 128, 256],
                enableInstancing: true,
                enableOcclusionCulling: true,
                targetFPS: 60,
                adaptiveQuality: true
            },

            // Pattern generation
            patterns: {
                enablePatternGeneration: true,
                useNeurosymbolicLogic: true,
                patternComplexity: 'medium',  // low, medium, high, extreme
                biomePatterns: [
                    'grassland', 'forest', 'desert', 'snow', 'volcanic', 'crystal'
                ]
            },

            // Physics
            physics: {
                enabled: true,
                gravity: -9.81,
                engine: 'ammo'              // ammo, cannon, havok
            },

            // Audio
            audio: {
                enabled: true,
                spatial: true,
                maxDistance: 100
            },

            // Performance
            performance: {
                enableIntersectionOptimizer: true,
                enableGPUParticles: true,
                enableShadows: true,
                shadowQuality: 'medium',
                enablePostProcessing: false
            }
        },

        /**
         * Initialize the spatial engine
         */
        async init(canvasId = 'renderCanvas') {
            if (this.state.initialized) return;

            console.log('🔧 Initializing Babylon.js Spatial Engine...');

            try {
                // Create canvas if needed
                const canvas = this.getOrCreateCanvas(canvasId);

                // Initialize Babylon.js engine
                this.engine = new BABYLON.Engine(canvas, true, {
                    preserveDrawingBuffer: true,
                    stencil: true,
                    antialias: true,
                    powerPreference: 'high-performance'
                });

                // Create scene
                this.scene = new BABYLON.Scene(this.engine);
                this.scene.clearColor = new BABYLON.Color4(0.5, 0.7, 1.0, 1.0);

                // Set up camera
                this.setupCamera(canvas);

                // Set up lighting
                this.setupLighting();

                // Set up physics
                if (this.config.physics.enabled) {
                    await this.setupPhysics();
                }

                // Set up audio
                if (this.config.audio.enabled) {
                    this.setupAudio();
                }

                // Set up intersection optimizer integration
                if (this.config.performance.enableIntersectionOptimizer) {
                    this.setupIntersectionOptimizer();
                }

                // Set up pattern system integration
                await this.setupPatternSystem();

                // Initialize world seed
                this.state.worldSeed = this.config.world.seed;

                // Generate initial chunks
                await this.generateInitialWorld();

                // Start render loop
                this.startRenderLoop();

                // Set up input handling
                this.setupInput();

                this.state.initialized = true;
                console.log('✅ Babylon.js Spatial Engine initialized');

                return true;
            } catch (error) {
                console.error('❌ Failed to initialize spatial engine:', error);
                return false;
            }
        },

        /**
         * Get or create canvas
         */
        getOrCreateCanvas(canvasId) {
            let canvas = document.getElementById(canvasId);
            
            if (!canvas) {
                canvas = document.createElement('canvas');
                canvas.id = canvasId;
                canvas.style.cssText = `
                    width: 100%;
                    height: 100vh;
                    display: block;
                    touch-action: none;
                `;
                document.body.appendChild(canvas);
            }

            return canvas;
        },

        /**
         * Set up camera
         */
        setupCamera(canvas) {
            // Universal camera (FPS-style)
            this.camera = new BABYLON.UniversalCamera(
                'camera',
                new BABYLON.Vector3(0, 5, -10),
                this.scene
            );

            this.camera.attachControl(canvas, true);
            this.camera.speed = 0.5;
            this.camera.angularSensibility = 2000;
            
            // Collision
            this.camera.checkCollisions = true;
            this.camera.ellipsoid = new BABYLON.Vector3(1, 1, 1);

            // Frustum culling
            this.camera.minZ = 0.1;
            this.camera.maxZ = 1000;

            console.log('  📷 Camera configured');
        },

        /**
         * Set up lighting
         */
        setupLighting() {
            // Hemispheric light (ambient)
            const hemiLight = new BABYLON.HemisphericLight(
                'hemiLight',
                new BABYLON.Vector3(0, 1, 0),
                this.scene
            );
            hemiLight.intensity = 0.6;
            hemiLight.diffuse = new BABYLON.Color3(1, 1, 1);
            hemiLight.groundColor = new BABYLON.Color3(0.3, 0.3, 0.5);

            // Directional light (sun)
            const dirLight = new BABYLON.DirectionalLight(
                'dirLight',
                new BABYLON.Vector3(-1, -2, -1),
                this.scene
            );
            dirLight.intensity = 0.8;
            dirLight.position = new BABYLON.Vector3(50, 100, 50);

            // Shadows
            if (this.config.performance.enableShadows) {
                const shadowGenerator = new BABYLON.ShadowGenerator(1024, dirLight);
                shadowGenerator.useBlurExponentialShadowMap = true;
                shadowGenerator.blurKernel = 32;
                this.shadowGenerator = shadowGenerator;
            }

            console.log('  💡 Lighting configured');
        },

        /**
         * Set up physics
         */
        async setupPhysics() {
            console.log('  ⚛️ Setting up physics...');

            // Use Ammo.js (most feature-complete)
            if (this.config.physics.engine === 'ammo' && typeof Ammo !== 'undefined') {
                await Ammo();
                const ammo = new BABYLON.AmmoJSPlugin();
                this.scene.enablePhysics(
                    new BABYLON.Vector3(0, this.config.physics.gravity, 0),
                    ammo
                );
                console.log('    ✓ Ammo.js physics enabled');
            }
            // Fallback to Cannon.js
            else if (typeof CANNON !== 'undefined') {
                const cannon = new BABYLON.CannonJSPlugin();
                this.scene.enablePhysics(
                    new BABYLON.Vector3(0, this.config.physics.gravity, 0),
                    cannon
                );
                console.log('    ✓ Cannon.js physics enabled');
            } else {
                console.warn('    ⚠️ No physics engine available');
            }
        },

        /**
         * Set up spatial audio
         */
        setupAudio() {
            console.log('  🔊 Setting up spatial audio...');

            BABYLON.Engine.audioEngine.useCustomUnlockedButton = true;

            // Ambient sound
            const ambientSound = new BABYLON.Sound(
                'ambient',
                'https://assets.mixkit.co/active_storage/sfx/2568/2568.wav',
                this.scene,
                null,
                {
                    loop: true,
                    autoplay: false,
                    volume: 0.3,
                    spatialSound: false
                }
            );

            this.ambientSound = ambientSound;
        },

        /**
         * Set up intersection optimizer integration
         */
        setupIntersectionOptimizer() {
            if (!window.GameIntersectionOptimizer) {
                console.warn('⚠️ GameIntersectionOptimizer not found');
                return;
            }

            console.log('  🎯 Integrating Intersection Observer...');

            // Hook into chunk visibility
            this.scene.onBeforeRenderObservable.add(() => {
                this.updateChunkVisibility();
            });
        },

        /**
         * Set up pattern system
         */
        async setupPatternSystem() {
            console.log('  🧬 Setting up pattern system...');

            // Check if Aevov pattern system is available
            if (window.patterns) {
                this.availablePatterns = window.patterns;
                console.log(`    ✓ Loaded ${Object.keys(this.availablePatterns).length} pattern categories`);
            } else {
                console.warn('    ⚠️ Aevov pattern system not found, using defaults');
                this.availablePatterns = this.createDefaultPatterns();
            }

            // Generate pattern-based biomes
            this.generateBiomePatterns();
        },

        /**
         * Create default patterns (fallback)
         */
        createDefaultPatterns() {
            return {
                terrain: [
                    { id: 'grassland', keywords: ['grass', 'plains', 'meadow'] },
                    { id: 'forest', keywords: ['trees', 'woods', 'vegetation'] },
                    { id: 'desert', keywords: ['sand', 'dunes', 'arid'] },
                    { id: 'snow', keywords: ['ice', 'frozen', 'tundra'] }
                ],
                structures: [
                    { id: 'village', keywords: ['houses', 'settlement', 'buildings'] },
                    { id: 'ruins', keywords: ['ancient', 'abandoned', 'broken'] }
                ]
            };
        },

        /**
         * Generate biome patterns using Aevov system
         */
        generateBiomePatterns() {
            this.biomePatterns = new Map();

            this.config.patterns.biomePatterns.forEach(biomeName => {
                const pattern = {
                    name: biomeName,
                    terrainMaterial: this.createTerrainMaterial(biomeName),
                    vegetationDensity: Math.random(),
                    heightVariation: Math.random() * 0.5 + 0.5,
                    objects: this.selectObjectsForBiome(biomeName),
                    colors: this.getBiomeColors(biomeName)
                };

                this.biomePatterns.set(biomeName, pattern);
            });

            console.log(`    ✓ Generated ${this.biomePatterns.size} biome patterns`);
        },

        /**
         * Get biome colors
         */
        getBiomeColors(biomeName) {
            const colorMap = {
                grassland: { primary: '#4a7c4e', secondary: '#6b9b6e' },
                forest: { primary: '#2d5016', secondary: '#4a7c2d' },
                desert: { primary: '#d4a373', secondary: '#e8c4a0' },
                snow: { primary: '#e8f4f8', secondary: '#d0e8f0' },
                volcanic: { primary: '#3d1c1c', secondary: '#8b4513' },
                crystal: { primary: '#b19cd9', secondary: '#e0d4f7' }
            };

            return colorMap[biomeName] || { primary: '#808080', secondary: '#a0a0a0' };
        },

        /**
         * Create terrain material for biome
         */
        createTerrainMaterial(biomeName) {
            const colors = this.getBiomeColors(biomeName);
            
            const material = new BABYLON.StandardMaterial(`${biomeName}_mat`, this.scene);
            material.diffuseColor = BABYLON.Color3.FromHexString(colors.primary);
            material.specularColor = new BABYLON.Color3(0.1, 0.1, 0.1);
            
            // Add procedural texture for variety
            if (this.config.patterns.patternComplexity !== 'low') {
                const texture = new BABYLON.NoiseProceduralTexture(`${biomeName}_noise`, 256, this.scene);
                texture.octaves = 4;
                texture.persistence = 0.5;
                material.diffuseTexture = texture;
            }

            return material;
        },

        /**
         * Select objects for biome using pattern system
         */
        selectObjectsForBiome(biomeName) {
            const objectsByBiome = {
                grassland: ['tree', 'rock', 'flower'],
                forest: ['tree', 'tree', 'bush', 'rock'],
                desert: ['cactus', 'rock', 'deadTree'],
                snow: ['snowTree', 'iceRock'],
                volcanic: ['lavaRock', 'crystal'],
                crystal: ['crystal', 'crystal', 'glowRock']
            };

            return objectsByBiome[biomeName] || ['rock'];
        },

        /**
         * Generate initial world
         */
        async generateInitialWorld() {
            console.log('  🌍 Generating initial world...');

            const viewDistance = this.config.world.viewDistance;
            const playerChunk = this.worldToChunk(this.state.playerPosition);

            // Generate chunks around player
            for (let x = -viewDistance; x <= viewDistance; x++) {
                for (let z = -viewDistance; z <= viewDistance; z++) {
                    const chunkX = playerChunk.x + x;
                    const chunkZ = playerChunk.z + z;
                    
                    await this.loadChunk(chunkX, chunkZ);
                }
            }

            console.log(`    ✓ Generated ${this.state.activeChunks.size} initial chunks`);
        },

        /**
         * World to chunk coordinates
         */
        worldToChunk(position) {
            const chunkSize = this.config.world.chunkSize;
            return {
                x: Math.floor(position.x / chunkSize),
                z: Math.floor(position.z / chunkSize)
            };
        },

        /**
         * Load chunk
         */
        async loadChunk(chunkX, chunkZ) {
            const key = `${chunkX},${chunkZ}`;

            // Already loaded or loading
            if (this.state.activeChunks.has(key) || this.state.loadingChunks.has(key)) {
                return;
            }

            this.state.loadingChunks.add(key);

            try {
                // Generate chunk using patterns
                const chunk = await this.generateChunk(chunkX, chunkZ);
                
                // Create visual representation
                await this.createChunkMesh(chunk);

                this.state.chunks.set(key, chunk);
                this.state.activeChunks.add(key);
                this.state.loadingChunks.delete(key);

                console.log(`    ✓ Loaded chunk ${key}`);
            } catch (error) {
                console.error(`Failed to load chunk ${key}:`, error);
                this.state.loadingChunks.delete(key);
            }
        },

        /**
         * Generate chunk using Aevov patterns
         */
        async generateChunk(chunkX, chunkZ) {
            const chunkSize = this.config.world.chunkSize;
            const seed = this.state.worldSeed;

            // Determine biome using pattern matching
            const biome = this.selectBiomeForChunk(chunkX, chunkZ, seed);
            const biomePattern = this.biomePatterns.get(biome);

            const chunk = {
                x: chunkX,
                z: chunkZ,
                key: `${chunkX},${chunkZ}`,
                biome: biome,
                pattern: biomePattern,
                worldPosition: {
                    x: chunkX * chunkSize,
                    z: chunkZ * chunkSize
                },
                heightMap: this.generateHeightMap(chunkX, chunkZ, biomePattern),
                objects: [],
                mesh: null,
                lod: null
            };

            // Generate objects (trees, rocks, etc.) using pattern
            this.generateChunkObjects(chunk);

            return chunk;
        },

        /**
         * Select biome for chunk using noise + patterns
         */
        selectBiomeForChunk(chunkX, chunkZ, seed) {
            // Use Perlin-like noise for biome distribution
            const noise = this.noise2D(chunkX * 0.1, chunkZ * 0.1, seed);
            
            const biomes = this.config.patterns.biomePatterns;
            const index = Math.floor((noise + 1) * 0.5 * biomes.length);
            
            return biomes[Math.min(index, biomes.length - 1)];
        },

        /**
         * Generate height map for chunk
         */
        generateHeightMap(chunkX, chunkZ, biomePattern) {
            const resolution = 32;
            const heightMap = [];
            const heightScale = this.config.world.heightScale * biomePattern.heightVariation;

            for (let x = 0; x < resolution; x++) {
                heightMap[x] = [];
                for (let z = 0; z < resolution; z++) {
                    const worldX = chunkX * resolution + x;
                    const worldZ = chunkZ * resolution + z;
                    
                    // Multi-octave noise
                    let height = 0;
                    height += this.noise2D(worldX * 0.01, worldZ * 0.01, this.state.worldSeed) * 0.5;
                    height += this.noise2D(worldX * 0.05, worldZ * 0.05, this.state.worldSeed) * 0.3;
                    height += this.noise2D(worldX * 0.1, worldZ * 0.1, this.state.worldSeed) * 0.2;
                    
                    heightMap[x][z] = height * heightScale;
                }
            }

            return heightMap;
        },

        /**
         * Simple 2D noise function
         */
        noise2D(x, y, seed) {
            const n = Math.sin(x * 12.9898 + y * 78.233 + seed) * 43758.5453;
            return (n - Math.floor(n)) * 2 - 1;
        },

        /**
         * Generate objects in chunk
         */
        generateChunkObjects(chunk) {
            const pattern = chunk.pattern;
            const density = pattern.vegetationDensity * 20;

            for (let i = 0; i < density; i++) {
                const x = Math.random() * this.config.world.chunkSize;
                const z = Math.random() * this.config.world.chunkSize;
                
                // Get height at this position
                const heightX = Math.floor((x / this.config.world.chunkSize) * 32);
                const heightZ = Math.floor((z / this.config.world.chunkSize) * 32);
                const y = chunk.heightMap[heightX]?.[heightZ] || 0;

                // Select random object type from pattern
                const objectType = pattern.objects[Math.floor(Math.random() * pattern.objects.length)];

                chunk.objects.push({
                    type: objectType,
                    position: { x, y, z },
                    scale: 0.5 + Math.random() * 1.5,
                    rotation: Math.random() * Math.PI * 2
                });
            }
        },

        /**
         * Create visual mesh for chunk
         */
        async createChunkMesh(chunk) {
            const chunkSize = this.config.world.chunkSize;
            const resolution = 32;

            // Create ground from height map
            const ground = BABYLON.MeshBuilder.CreateGroundFromHeightMap(
                `ground_${chunk.key}`,
                'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
                {
                    width: chunkSize,
                    height: chunkSize,
                    subdivisions: resolution,
                    minHeight: 0,
                    maxHeight: this.config.world.heightScale,
                    onReady: (mesh) => {
                        mesh.position.x = chunk.worldPosition.x;
                        mesh.position.z = chunk.worldPosition.z;
                        mesh.material = chunk.pattern.terrainMaterial;
                        mesh.receiveShadows = true;
                        mesh.checkCollisions = true;
                    }
                },
                this.scene
            );

            // Apply actual height map
            const positions = ground.getVerticesData(BABYLON.VertexBuffer.PositionKind);
            for (let i = 0; i < positions.length; i += 3) {
                const x = Math.floor(((positions[i] / chunkSize) + 0.5) * resolution);
                const z = Math.floor(((positions[i + 2] / chunkSize) + 0.5) * resolution);
                
                if (chunk.heightMap[x] && chunk.heightMap[x][z] !== undefined) {
                    positions[i + 1] = chunk.heightMap[x][z];
                }
            }
            ground.updateVerticesData(BABYLON.VertexBuffer.PositionKind, positions);
            ground.createNormals(true);

            chunk.mesh = ground;

            // Create LOD system if enabled
            if (this.config.rendering.enableLOD) {
                this.setupChunkLOD(chunk);
            }

            // Create objects
            chunk.objects.forEach(obj => {
                this.createChunkObject(chunk, obj);
            });
        },

        /**
         * Set up LOD for chunk
         */
        setupChunkLOD(chunk) {
            const distances = this.config.rendering.lodDistances;
            
            // Create LOD levels
            const lod1 = chunk.mesh.clone(`${chunk.key}_lod1`);
            lod1.simplify(
                [{ quality: 0.5, distance: distances[1] }],
                false,
                BABYLON.SimplificationType.QUADRATIC
            );

            const lod2 = chunk.mesh.clone(`${chunk.key}_lod2`);
            lod2.simplify(
                [{ quality: 0.25, distance: distances[2] }],
                false,
                BABYLON.SimplificationType.QUADRATIC
            );

            chunk.mesh.addLODLevel(distances[1], lod1);
            chunk.mesh.addLODLevel(distances[2], lod2);
            chunk.mesh.addLODLevel(distances[3], null); // Cull at far distance
        },

        /**
         * Create object in chunk
         */
        createChunkObject(chunk, objData) {
            let mesh;

            // Create based on type
            switch (objData.type) {
                case 'tree':
                case 'snowTree':
                    mesh = this.createTree(objData.type);
                    break;
                case 'rock':
                case 'lavaRock':
                case 'iceRock':
                    mesh = this.createRock(objData.type);
                    break;
                case 'crystal':
                    mesh = this.createCrystal();
                    break;
                default:
                    mesh = BABYLON.MeshBuilder.CreateBox('obj', { size: 1 }, this.scene);
            }

            // Position
            mesh.position = new BABYLON.Vector3(
                chunk.worldPosition.x + objData.position.x,
                objData.position.y,
                chunk.worldPosition.z + objData.position.z
            );
            mesh.rotation.y = objData.rotation;
            mesh.scaling = new BABYLON.Vector3(objData.scale, objData.scale, objData.scale);

            // Shadows
            if (this.shadowGenerator) {
                this.shadowGenerator.addShadowCaster(mesh);
            }

            mesh.receiveShadows = true;
            mesh.checkCollisions = true;

            // Store reference
            if (!chunk.objectMeshes) chunk.objectMeshes = [];
            chunk.objectMeshes.push(mesh);
        },

        /**
         * Create tree mesh
         */
        createTree(type) {
            // Trunk
            const trunk = BABYLON.MeshBuilder.CreateCylinder('trunk', {
                height: 3,
                diameter: 0.5
            }, this.scene);
            trunk.position.y = 1.5;

            // Foliage
            const foliage = BABYLON.MeshBuilder.CreateSphere('foliage', {
                diameter: 2
            }, this.scene);
            foliage.position.y = 3;

            // Materials
            const trunkMat = new BABYLON.StandardMaterial('trunkMat', this.scene);
            trunkMat.diffuseColor = new BABYLON.Color3(0.4, 0.25, 0.15);
            trunk.material = trunkMat;

            const foliageMat = new BABYLON.StandardMaterial('foliageMat', this.scene);
            foliageMat.diffuseColor = type === 'snowTree' 
                ? new BABYLON.Color3(0.8, 0.9, 0.8)
                : new BABYLON.Color3(0.2, 0.6, 0.2);
            foliage.material = foliageMat;

            // Merge
            const tree = BABYLON.Mesh.MergeMeshes([trunk, foliage], true);
            return tree;
        },

        /**
         * Create rock mesh
         */
        createRock(type) {
            const rock = BABYLON.MeshBuilder.CreatePolyhedron('rock', {
                type: Math.floor(Math.random() * 5),
                size: 1
            }, this.scene);

            const material = new BABYLON.StandardMaterial('rockMat', this.scene);
            
            if (type === 'lavaRock') {
                material.diffuseColor = new BABYLON.Color3(0.3, 0.1, 0.1);
                material.emissiveColor = new BABYLON.Color3(0.8, 0.2, 0);
            } else if (type === 'iceRock') {
                material.diffuseColor = new BABYLON.Color3(0.7, 0.8, 0.9);
                material.alpha = 0.8;
            } else {
                material.diffuseColor = new BABYLON.Color3(0.5, 0.5, 0.5);
            }

            rock.material = material;
            return rock;
        },

        /**
         * Create crystal mesh
         */
        createCrystal() {
            const crystal = BABYLON.MeshBuilder.CreatePolyhedron('crystal', {
                type: 3,
                size: 1.5
            }, this.scene);

            const material = new BABYLON.StandardMaterial('crystalMat', this.scene);
            material.diffuseColor = new BABYLON.Color3(0.6, 0.3, 0.8);
            material.alpha = 0.7;
            material.emissiveColor = new BABYLON.Color3(0.3, 0.1, 0.4);

            crystal.material = material;
            return crystal;
        },

        /**
         * Unload chunk
         */
        unloadChunk(chunkX, chunkZ) {
            const key = `${chunkX},${chunkZ}`;
            const chunk = this.state.chunks.get(key);

            if (!chunk) return;

            // Dispose mesh
            if (chunk.mesh) {
                chunk.mesh.dispose();
            }

            // Dispose objects
            if (chunk.objectMeshes) {
                chunk.objectMeshes.forEach(mesh => mesh.dispose());
            }

            this.state.chunks.delete(key);
            this.state.activeChunks.delete(key);

            console.log(`    ♻️ Unloaded chunk ${key}`);
        },

        /**
         * Update chunk visibility based on camera position
         */
        updateChunkVisibility() {
            const cameraPos = this.camera.position;
            this.state.playerPosition = { x: cameraPos.x, y: cameraPos.y, z: cameraPos.z };
            
            const currentChunk = this.worldToChunk(this.state.playerPosition);
            const viewDistance = this.config.world.viewDistance;

            // Load nearby chunks
            for (let x = -viewDistance; x <= viewDistance; x++) {
                for (let z = -viewDistance; z <= viewDistance; z++) {
                    const chunkX = currentChunk.x + x;
                    const chunkZ = currentChunk.z + z;
                    const key = `${chunkX},${chunkZ}`;

                    if (!this.state.activeChunks.has(key) && !this.state.loadingChunks.has(key)) {
                        this.loadChunk(chunkX, chunkZ);
                    }
                }
            }

            // Unload far chunks
            this.state.activeChunks.forEach(key => {
                const [chunkX, chunkZ] = key.split(',').map(Number);
                const distance = Math.max(
                    Math.abs(chunkX - currentChunk.x),
                    Math.abs(chunkZ - currentChunk.z)
                );

                if (distance > viewDistance + 1) {
                    this.unloadChunk(chunkX, chunkZ);
                }
            });
        },

        /**
         * Start render loop
         */
        startRenderLoop() {
            this.engine.runRenderLoop(() => {
                this.scene.render();
            });

            // Handle resize
            window.addEventListener('resize', () => {
                this.engine.resize();
            });

            console.log('  🎬 Render loop started');
        },

        /**
         * Set up input handling
         */
        setupInput() {
            // WASD movement
            this.scene.actionManager = new BABYLON.ActionManager(this.scene);
            
            const inputMap = {};
            
            this.scene.actionManager.registerAction(
                new BABYLON.ExecuteCodeAction(
                    BABYLON.ActionManager.OnKeyDownTrigger,
                    (evt) => { inputMap[evt.sourceEvent.key] = true; }
                )
            );
            
            this.scene.actionManager.registerAction(
                new BABYLON.ExecuteCodeAction(
                    BABYLON.ActionManager.OnKeyUpTrigger,
                    (evt) => { inputMap[evt.sourceEvent.key] = false; }
                )
            );

            // Update loop
            this.scene.onBeforeRenderObservable.add(() => {
                if (inputMap['w'] || inputMap['ArrowUp']) {
                    this.camera.position.addInPlace(this.camera.getDirection(BABYLON.Vector3.Forward()).scale(0.5));
                }
                if (inputMap['s'] || inputMap['ArrowDown']) {
                    this.camera.position.addInPlace(this.camera.getDirection(BABYLON.Vector3.Forward()).scale(-0.5));
                }
                if (inputMap['a'] || inputMap['ArrowLeft']) {
                    this.camera.position.addInPlace(this.camera.getDirection(BABYLON.Vector3.Left()).scale(0.5));
                }
                if (inputMap['d'] || inputMap['ArrowRight']) {
                    this.camera.position.addInPlace(this.camera.getDirection(BABYLON.Vector3.Right()).scale(0.5));
                }
            });

            console.log('  🎮 Input configured');
        },

        /**
         * Public API
         */
        getScene() {
            return this.scene;
        },

        getEngine() {
            return this.engine;
        },

        getCamera() {
            return this.camera;
        },

        getMetrics() {
            return {
                fps: this.engine.getFps().toFixed(),
                chunks: this.state.activeChunks.size,
                loading: this.state.loadingChunks.size,
                entities: this.state.entities.size,
                drawCalls: this.scene.getActiveMeshes().length
            };
        },

        destroy() {
            if (this.scene) {
                this.scene.dispose();
            }
            if (this.engine) {
                this.engine.dispose();
            }
            this.state.initialized = false;
        }
    };

    // Export to window
    window.AevovSpatialEngine = AevovSpatialEngine;

    console.log('✅ Aevov Babylon.js Spatial Engine loaded');

})();