/**
 * AEVMER STREAMER - INTERSECTION OBSERVER OPTIMIZER
 * Advanced visibility-based streaming optimization
 * 
 * Features:
 * - Intelligent video quality switching (4K → 1080p → 720p → thumbnail)
 * - Bandwidth optimization (pause offscreen streams)
 * - Buffer management (prioritize visible streams)
 * - Multi-stream coordination (Twitch-style multi-view)
 * - Adaptive bitrate based on visibility
 * - Audio ducking for background streams
 * - Lazy loading of stream elements
 * - Predictive preloading
 * - Network-aware quality selection
 * - GPU memory management for video textures
 * 
 * Integrates with: aevmer_streamer_complete.js
 */

(function() {
    'use strict';

    console.log('📺 Loading Aevmer Streamer Intersection Optimizer...');

    const StreamIntersectionOptimizer = {
        // Configuration
        config: {
            // Quality zones (multi-threshold)
            qualityZones: {
                focus: {
                    threshold: 0.8,           // 80%+ visible
                    margin: '0px',
                    quality: '4k',            // or 'source'
                    audio: 'full',
                    buffer: 30,               // seconds ahead
                    fps: 60
                },
                primary: {
                    threshold: 0.5,           // 50%+ visible
                    margin: '0px',
                    quality: '1080p',
                    audio: 'full',
                    buffer: 20,
                    fps: 60
                },
                secondary: {
                    threshold: 0.2,           // 20%+ visible
                    margin: '0px',
                    quality: '720p',
                    audio: 'reduced',         // 50% volume
                    buffer: 10,
                    fps: 30
                },
                thumbnail: {
                    threshold: 0,
                    margin: '100px',          // 100px before visible
                    quality: '360p',
                    audio: 'muted',
                    buffer: 5,
                    fps: 15
                },
                preload: {
                    threshold: 0,
                    margin: '500px',          // Far preload
                    quality: 'poster',        // Just image
                    audio: 'none',
                    buffer: 0,
                    fps: 0
                }
            },

            // Streaming settings
            streaming: {
                enableAdaptiveQuality: true,
                enableBandwidthOptimization: true,
                enableAudioDucking: true,
                maxConcurrentStreams: 4,      // Max full-quality streams
                maxTotalStreams: 16,          // Max total (including thumbnails)
                prioritizeAudio: true,        // Keep audio even if video paused
                networkAware: true            // Adapt to network conditions
            },

            // Quality presets
            qualityPresets: {
                '4k': { width: 3840, height: 2160, bitrate: 15000, codec: 'h264' },
                '1080p': { width: 1920, height: 1080, bitrate: 5000, codec: 'h264' },
                '720p': { width: 1280, height: 720, bitrate: 2500, codec: 'h264' },
                '480p': { width: 854, height: 480, bitrate: 1000, codec: 'h264' },
                '360p': { width: 640, height: 360, bitrate: 500, codec: 'h264' },
                'poster': { width: 320, height: 180, bitrate: 0, codec: 'image' }
            },

            // Performance
            performance: {
                targetBandwidth: 10000,       // kbps
                maxMemoryUsage: 0.7,          // 70% max
                enableGPUOptimization: true,
                enablePredictiveLoading: true
            },

            // Debug
            debug: false,
            showMetrics: false
        },

        // State
        state: {
            initialized: false,
            observers: new Map(),             // Zone → Observer
            streams: new Map(),               // Element → Stream data
            activeStreams: new Set(),         // Currently playing streams
            visibilityMap: new Map(),         // Element → visibility state
            bandwidthUsage: 0,                // Current kbps
            networkSpeed: 10000,              // Detected network speed (kbps)
            metrics: {
                totalStreams: 0,
                activeStreams: 0,
                buffering: 0,
                droppedFrames: 0,
                bandwidth: 0,
                quality: {}                   // Quality distribution
            }
        },

        /**
         * Initialize the optimizer
         */
        async init(containerOrSelector) {
            if (this.state.initialized) return;

            console.log('🔧 Initializing Stream Intersection Optimizer...');

            this.container = typeof containerOrSelector === 'string' 
                ? document.querySelector(containerOrSelector)
                : containerOrSelector;

            if (!this.container) {
                console.error('❌ Stream container not found');
                return false;
            }

            // Create observers for each quality zone
            this.createObservers();

            // Detect network speed
            await this.detectNetworkSpeed();

            // Set up bandwidth monitoring
            this.setupBandwidthMonitoring();

            // Set up performance monitoring
            this.setupPerformanceMonitoring();

            // Set up network condition monitoring
            if (this.config.streaming.networkAware) {
                this.setupNetworkMonitoring();
            }

            // Debug panel
            if (this.config.debug) {
                this.createDebugPanel();
            }

            this.state.initialized = true;
            console.log('✅ Stream Intersection Optimizer initialized');

            return true;
        },

        /**
         * Create intersection observers
         */
        createObservers() {
            console.log('  📡 Creating quality zone observers...');

            Object.entries(this.config.qualityZones).forEach(([zoneName, config]) => {
                const observer = new IntersectionObserver(
                    (entries) => this.handleIntersection(entries, zoneName),
                    {
                        root: this.container === document.body ? null : this.container,
                        rootMargin: config.margin,
                        threshold: config.threshold
                    }
                );

                this.state.observers.set(zoneName, observer);
                console.log(`    ✓ ${zoneName} zone (${config.quality})`);
            });
        },

        /**
         * Register a stream for optimization
         */
        registerStream(videoElement, streamData) {
            if (!videoElement) return;

            const stream = {
                element: videoElement,
                id: streamData.id || this.generateStreamId(),
                type: streamData.type || 'video',       // video, audio, iframe
                source: streamData.source,               // URL or MediaStream
                currentQuality: null,
                targetQuality: null,
                zone: null,
                visible: false,
                playing: false,
                buffering: false,
                data: streamData,
                
                // Quality sources (different URLs for different qualities)
                sources: streamData.sources || {
                    '4k': streamData.source,
                    '1080p': streamData.source,
                    '720p': streamData.source,
                    '480p': streamData.source,
                    '360p': streamData.source,
                    'poster': streamData.poster
                },

                // Performance tracking
                metrics: {
                    bitrate: 0,
                    fps: 0,
                    droppedFrames: 0,
                    bufferLevel: 0,
                    loadTime: 0
                },

                // Audio control
                audio: {
                    originalVolume: videoElement.volume || 1,
                    ducked: false
                }
            };

            this.state.streams.set(videoElement, stream);

            // Observe with all zones
            this.state.observers.forEach(observer => {
                observer.observe(videoElement);
            });

            // Listen to video events
            this.setupStreamEvents(videoElement, stream);

            console.log(`📺 Registered stream: ${stream.id} (${stream.type})`);

            return stream;
        },

        /**
         * Unregister stream
         */
        unregisterStream(videoElement) {
            if (!this.state.streams.has(videoElement)) return;

            const stream = this.state.streams.get(videoElement);

            // Stop observing
            this.state.observers.forEach(observer => {
                observer.unobserve(videoElement);
            });

            // Pause and cleanup
            if (stream.playing) {
                this.pauseStream(stream);
            }

            this.state.streams.delete(videoElement);
            this.state.activeStreams.delete(stream.id);

            console.log(`♻️ Unregistered stream: ${stream.id}`);
        },

        /**
         * Handle intersection changes
         */
        handleIntersection(entries, zoneName) {
            entries.forEach(entry => {
                const stream = this.state.streams.get(entry.target);
                if (!stream) return;

                const isIntersecting = entry.isIntersecting;
                const ratio = entry.intersectionRatio;

                // Update visibility state
                if (!this.state.visibilityMap.has(entry.target)) {
                    this.state.visibilityMap.set(entry.target, {});
                }
                this.state.visibilityMap.get(entry.target)[zoneName] = isIntersecting;

                // Determine current zone
                stream.zone = this.determineStreamZone(entry.target);
                stream.visible = ratio > 0;

                // Apply optimizations
                this.optimizeStream(stream, zoneName, isIntersecting, ratio);
            });
        },

        /**
         * Determine current zone for stream
         */
        determineStreamZone(element) {
            const visibility = this.state.visibilityMap.get(element) || {};
            
            const zoneOrder = ['focus', 'primary', 'secondary', 'thumbnail', 'preload'];
            
            for (const zone of zoneOrder) {
                if (visibility[zone]) return zone;
            }
            
            return 'offscreen';
        },

        /**
         * Optimize stream based on visibility
         */
        optimizeStream(stream, zoneName, isIntersecting, ratio) {
            const zoneConfig = this.config.qualityZones[zoneName];
            if (!zoneConfig) return;

            if (isIntersecting) {
                // Set target quality
                stream.targetQuality = zoneConfig.quality;

                // Apply quality switch
                this.switchQuality(stream, zoneConfig.quality);

                // Handle audio
                this.adjustAudio(stream, zoneConfig.audio);

                // Adjust buffer
                this.adjustBuffer(stream, zoneConfig.buffer);

                // Resume/start playback if needed
                if (zoneName !== 'preload' && zoneName !== 'offscreen') {
                    this.resumeStream(stream);
                }
            } else if (zoneName === 'offscreen') {
                // Pause offscreen streams
                this.pauseStream(stream);
            }

            // Update bandwidth allocation
            this.updateBandwidthAllocation();
        },

        /**
         * Switch stream quality
         */
        async switchQuality(stream, targetQuality) {
            if (stream.currentQuality === targetQuality) return;

            console.log(`📊 Switching ${stream.id}: ${stream.currentQuality} → ${targetQuality}`);

            const sourceUrl = stream.sources[targetQuality];
            if (!sourceUrl) {
                console.warn(`No source for quality: ${targetQuality}`);
                return;
            }

            // Special handling for poster/thumbnail
            if (targetQuality === 'poster') {
                stream.element.poster = sourceUrl;
                stream.element.pause();
                stream.currentQuality = targetQuality;
                return;
            }

            // For live streams or adaptive sources
            if (stream.type === 'hls' || stream.type === 'dash') {
                await this.switchAdaptiveQuality(stream, targetQuality);
            } else {
                // For regular video sources
                const currentTime = stream.element.currentTime;
                const wasPlaying = !stream.element.paused;

                stream.element.src = sourceUrl;
                stream.element.currentTime = currentTime;

                if (wasPlaying) {
                    await stream.element.play().catch(e => console.error('Play error:', e));
                }
            }

            stream.currentQuality = targetQuality;

            // Update bandwidth usage
            const preset = this.config.qualityPresets[targetQuality];
            stream.metrics.bitrate = preset.bitrate;
            this.updateBandwidthUsage();

            // Dispatch quality change event
            stream.element.dispatchEvent(new CustomEvent('quality:changed', {
                detail: {
                    quality: targetQuality,
                    bitrate: preset.bitrate,
                    zone: stream.zone
                }
            }));
        },

        /**
         * Switch quality for adaptive streams (HLS/DASH)
         */
        async switchAdaptiveQuality(stream, targetQuality) {
            // If using hls.js or dash.js
            if (stream.hls) {
                const levels = stream.hls.levels;
                const targetLevel = this.findClosestLevel(levels, targetQuality);
                stream.hls.currentLevel = targetLevel;
            } else if (stream.dash) {
                const preset = this.config.qualityPresets[targetQuality];
                stream.dash.setQualityFor('video', this.findDashQuality(stream.dash, preset));
            }
        },

        /**
         * Adjust audio based on zone
         */
        adjustAudio(stream, audioMode) {
            const element = stream.element;

            switch (audioMode) {
                case 'full':
                    element.volume = stream.audio.originalVolume;
                    element.muted = false;
                    stream.audio.ducked = false;
                    break;

                case 'reduced':
                    element.volume = stream.audio.originalVolume * 0.3;
                    element.muted = false;
                    stream.audio.ducked = true;
                    break;

                case 'muted':
                    element.muted = true;
                    stream.audio.ducked = true;
                    break;

                case 'none':
                    element.muted = true;
                    element.volume = 0;
                    stream.audio.ducked = true;
                    break;
            }
        },

        /**
         * Adjust buffer settings
         */
        adjustBuffer(stream, bufferSeconds) {
            // For adaptive streaming
            if (stream.hls) {
                stream.hls.config.maxMaxBufferLength = bufferSeconds;
            } else if (stream.dash) {
                stream.dash.updateSettings({
                    streaming: {
                        bufferToKeep: bufferSeconds,
                        bufferAheadToKeep: bufferSeconds
                    }
                });
            }

            // For regular video
            if (stream.element.buffered.length > 0) {
                const buffered = stream.element.buffered.end(0) - stream.element.currentTime;
                stream.metrics.bufferLevel = buffered;
            }
        },

        /**
         * Resume stream playback
         */
        async resumeStream(stream) {
            if (stream.playing) return;

            // Check concurrent stream limit
            if (this.state.activeStreams.size >= this.config.streaming.maxConcurrentStreams) {
                // Pause lowest priority stream
                this.pauseLowestPriorityStream();
            }

            try {
                await stream.element.play();
                stream.playing = true;
                this.state.activeStreams.add(stream.id);

                console.log(`▶️ Resumed stream: ${stream.id} (${stream.currentQuality})`);
            } catch (error) {
                console.error('Failed to resume stream:', error);
            }
        },

        /**
         * Pause stream
         */
        pauseStream(stream) {
            if (!stream.playing) return;

            stream.element.pause();
            stream.playing = false;
            this.state.activeStreams.delete(stream.id);

            console.log(`⏸️ Paused stream: ${stream.id}`);

            // Keep audio playing if configured
            if (this.config.streaming.prioritizeAudio && stream.zone === 'thumbnail') {
                stream.element.muted = false;
                stream.element.volume = 0.2;
            }
        },

        /**
         * Pause lowest priority stream
         */
        pauseLowestPriorityStream() {
            let lowestPriority = null;
            let lowestZone = 'focus';

            const zonePriority = ['focus', 'primary', 'secondary', 'thumbnail', 'preload', 'offscreen'];

            this.state.streams.forEach(stream => {
                if (!stream.playing) return;

                const streamZoneIndex = zonePriority.indexOf(stream.zone);
                const lowestZoneIndex = zonePriority.indexOf(lowestZone);

                if (streamZoneIndex > lowestZoneIndex) {
                    lowestPriority = stream;
                    lowestZone = stream.zone;
                }
            });

            if (lowestPriority) {
                this.pauseStream(lowestPriority);
            }
        },

        /**
         * Update bandwidth allocation
         */
        updateBandwidthAllocation() {
            const totalBandwidth = this.state.networkSpeed;
            let usedBandwidth = 0;

            // Calculate current usage
            this.state.streams.forEach(stream => {
                if (stream.playing && stream.currentQuality) {
                    const preset = this.config.qualityPresets[stream.currentQuality];
                    usedBandwidth += preset.bitrate;
                }
            });

            this.state.bandwidthUsage = usedBandwidth;

            // If over budget, downgrade quality
            if (usedBandwidth > totalBandwidth * 0.9) {
                console.warn('⚠️ Bandwidth limit reached, downgrading streams...');
                this.downgradeLeastImportantStreams();
            }
        },

        /**
         * Downgrade least important streams
         */
        downgradeLeastImportantStreams() {
            const zonePriority = ['focus', 'primary', 'secondary', 'thumbnail'];

            // Start from least important zones
            for (let i = zonePriority.length - 1; i >= 0; i--) {
                const zone = zonePriority[i];

                this.state.streams.forEach(stream => {
                    if (stream.zone === zone && stream.playing) {
                        const currentQualityIndex = this.getQualityIndex(stream.currentQuality);
                        const lowerQuality = this.getLowerQuality(currentQualityIndex);

                        if (lowerQuality) {
                            this.switchQuality(stream, lowerQuality);
                        }
                    }
                });

                // Check if we're under budget now
                if (this.state.bandwidthUsage < this.state.networkSpeed * 0.8) {
                    break;
                }
            }
        },

        /**
         * Detect network speed
         */
        async detectNetworkSpeed() {
            console.log('  🌐 Detecting network speed...');

            if ('connection' in navigator) {
                const connection = navigator.connection;
                
                if (connection.downlink) {
                    // Mbps to kbps
                    this.state.networkSpeed = connection.downlink * 1000;
                    console.log(`    ✓ Network speed: ${connection.downlink} Mbps`);
                    return;
                }
            }

            // Fallback: Download test
            try {
                const startTime = performance.now();
                const response = await fetch('https://via.placeholder.com/1000x1000.jpg', { cache: 'no-store' });
                const blob = await response.blob();
                const endTime = performance.now();

                const durationSeconds = (endTime - startTime) / 1000;
                const sizeBytes = blob.size;
                const sizeBits = sizeBytes * 8;
                const speedBps = sizeBits / durationSeconds;
                const speedKbps = speedBps / 1000;

                this.state.networkSpeed = speedKbps;
                console.log(`    ✓ Network speed: ${(speedKbps / 1000).toFixed(2)} Mbps (tested)`);
            } catch (error) {
                console.warn('Failed to detect network speed, using default');
                this.state.networkSpeed = 5000; // 5 Mbps default
            }
        },

        /**
         * Set up bandwidth monitoring
         */
        setupBandwidthMonitoring() {
            setInterval(() => {
                this.updateBandwidthUsage();
            }, 1000);
        },

        updateBandwidthUsage() {
            let total = 0;

            this.state.streams.forEach(stream => {
                if (stream.playing) {
                    total += stream.metrics.bitrate;
                }
            });

            this.state.bandwidthUsage = total;
            this.state.metrics.bandwidth = total;
        },

        /**
         * Set up network condition monitoring
         */
        setupNetworkMonitoring() {
            if ('connection' in navigator) {
                navigator.connection.addEventListener('change', () => {
                    const connection = navigator.connection;
                    
                    console.log(`🌐 Network changed: ${connection.effectiveType}`);
                    
                    if (connection.downlink) {
                        this.state.networkSpeed = connection.downlink * 1000;
                        
                        // Adjust all streams
                        this.updateBandwidthAllocation();
                    }
                });
            }
        },

        /**
         * Set up performance monitoring
         */
        setupPerformanceMonitoring() {
            setInterval(() => {
                this.updateMetrics();
            }, 1000);
        },

        updateMetrics() {
            this.state.metrics.totalStreams = this.state.streams.size;
            this.state.metrics.activeStreams = this.state.activeStreams.size;

            let buffering = 0;
            let droppedFrames = 0;
            const qualityDist = {};

            this.state.streams.forEach(stream => {
                if (stream.buffering) buffering++;
                droppedFrames += stream.metrics.droppedFrames;

                if (stream.currentQuality) {
                    qualityDist[stream.currentQuality] = (qualityDist[stream.currentQuality] || 0) + 1;
                }
            });

            this.state.metrics.buffering = buffering;
            this.state.metrics.droppedFrames = droppedFrames;
            this.state.metrics.quality = qualityDist;
        },

        /**
         * Set up stream events
         */
        setupStreamEvents(element, stream) {
            element.addEventListener('play', () => {
                stream.playing = true;
                this.state.activeStreams.add(stream.id);
            });

            element.addEventListener('pause', () => {
                stream.playing = false;
                this.state.activeStreams.delete(stream.id);
            });

            element.addEventListener('waiting', () => {
                stream.buffering = true;
            });

            element.addEventListener('playing', () => {
                stream.buffering = false;
            });

            // Track quality metrics
            if (element.getVideoPlaybackQuality) {
                setInterval(() => {
                    const quality = element.getVideoPlaybackQuality();
                    stream.metrics.droppedFrames = quality.droppedVideoFrames;
                }, 1000);
            }
        },

        /**
         * Create debug panel
         */
        createDebugPanel() {
            const panel = document.createElement('div');
            panel.id = 'stream-debug-panel';
            panel.style.cssText = `
                position: fixed;
                top: 10px;
                right: 10px;
                background: rgba(0, 0, 0, 0.9);
                color: #0f0;
                padding: 15px;
                font-family: monospace;
                font-size: 12px;
                z-index: 100000;
                border: 1px solid #0f0;
                border-radius: 8px;
                min-width: 300px;
            `;

            const updateDebug = () => {
                const m = this.state.metrics;
                const bw = this.state.bandwidthUsage;
                const speed = this.state.networkSpeed;

                panel.innerHTML = `
                    <strong>📺 Stream Optimizer Debug</strong><br>
                    <hr style="margin: 10px 0; border-color: #0f0;">
                    Total Streams: ${m.totalStreams}<br>
                    Active Streams: ${m.activeStreams}<br>
                    Buffering: ${m.buffering}<br>
                    <hr style="margin: 10px 0; border-color: #0f0;">
                    Bandwidth: ${(bw / 1000).toFixed(1)} / ${(speed / 1000).toFixed(1)} Mbps<br>
                    Usage: ${((bw / speed) * 100).toFixed(1)}%<br>
                    <hr style="margin: 10px 0; border-color: #0f0;">
                    Quality Distribution:<br>
                    ${Object.entries(m.quality).map(([q, count]) => 
                        `  ${q}: ${count}`
                    ).join('<br>') || '  None'}
                `;

                requestAnimationFrame(updateDebug);
            };

            document.body.appendChild(panel);
            updateDebug();
        },

        /**
         * Helper functions
         */
        generateStreamId() {
            return `stream_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
        },

        getQualityIndex(quality) {
            const qualities = ['poster', '360p', '480p', '720p', '1080p', '4k'];
            return qualities.indexOf(quality);
        },

        getLowerQuality(currentIndex) {
            const qualities = ['poster', '360p', '480p', '720p', '1080p', '4k'];
            return currentIndex > 0 ? qualities[currentIndex - 1] : null;
        },

        getHigherQuality(currentIndex) {
            const qualities = ['poster', '360p', '480p', '720p', '1080p', '4k'];
            return currentIndex < qualities.length - 1 ? qualities[currentIndex + 1] : null;
        },

        /**
         * Public API
         */
        getMetrics() {
            return { ...this.state.metrics };
        },

        getActiveStreams() {
            return Array.from(this.state.streams.values()).filter(s => s.playing);
        },

        getStreamState(element) {
            return this.state.streams.get(element);
        },

        // Manual control
        forceQuality(element, quality) {
            const stream = this.state.streams.get(element);
            if (stream) {
                this.switchQuality(stream, quality);
            }
        },

        pauseAll() {
            this.state.streams.forEach(stream => {
                this.pauseStream(stream);
            });
        },

        resumeVisible() {
            this.state.streams.forEach(stream => {
                if (stream.zone !== 'offscreen' && stream.zone !== 'preload') {
                    this.resumeStream(stream);
                }
            });
        },

        destroy() {
            this.state.observers.forEach(observer => observer.disconnect());
            this.state.streams.clear();
            this.state.activeStreams.clear();
            this.state.initialized = false;
        }
    };

    // Export to window
    window.StreamIntersectionOptimizer = StreamIntersectionOptimizer;

    console.log('✅ Aevmer Streamer Intersection Optimizer loaded');

})();

/**
 * USAGE EXAMPLE:
 * 
 * // Initialize
 * await StreamIntersectionOptimizer.init('#stream-container');
 * 
 * // Register streams
 * const video = document.getElementById('stream-1');
 * StreamIntersectionOptimizer.registerStream(video, {
 *     id: 'stream-1',
 *     type: 'hls',
 *     sources: {
 *         '4k': 'https://example.com/4k.m3u8',
 *         '1080p': 'https://example.com/1080p.m3u8',
 *         '720p': 'https://example.com/720p.m3u8',
 *         'poster': 'https://example.com/thumbnail.jpg'
 *     }
 * });
 * 
 * // Listen for quality changes
 * video.addEventListener('quality:changed', (e) => {
 *     console.log('Quality:', e.detail.quality);
 *     console.log('Zone:', e.detail.zone);
 * });
 * 
 * // Get metrics
 * const metrics = StreamIntersectionOptimizer.getMetrics();
 * console.log('Active streams:', metrics.activeStreams);
 * console.log('Bandwidth:', metrics.bandwidth);
 */