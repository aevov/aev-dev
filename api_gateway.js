/**
 * AEVOV API GATEWAY
 * Exposes Master system functionality via API for Client mode
 * 
 * FEATURES:
 * - RESTful API endpoints
 * - Authentication and authorization
 * - Rate limiting
 * - Request validation
 * - Response formatting
 * - Audit logging
 */

(function() {
    'use strict';

    console.log('🌐 Loading API Gateway...');

    const APIGateway = {
        version: '1.0.0',

        state: {
            initialized: false,
            routes: new Map(),
            apiKeys: new Map(),
            requestLog: [],
            rateLimits: new Map()
        },

        config: {
            baseUrl: '/api/v1',
            maxRequestsPerMinute: 60,
            maxRequestsPerHour: 1000,
            requireAuth: true,
            enableCORS: true,
            logRequests: true
        },

        /**
         * INITIALIZE API GATEWAY
         */
        init() {
            if (this.state.initialized) {
                console.warn('⚠️ API Gateway already initialized');
                return;
            }

            console.log('⚡ Initializing API Gateway...');

            try {
                // Register routes
                this.registerRoutes();

                // Setup request interceptor
                this.setupRequestInterceptor();

                // Load API keys
                this.loadAPIKeys();

                // Setup rate limiting
                this.setupRateLimiting();

                this.state.initialized = true;
                console.log('✅ API Gateway Ready!');
                console.log(`📡 Base URL: ${this.config.baseUrl}`);

            } catch (error) {
                console.error('❌ API Gateway initialization failed:', error);
                throw error;
            }
        },

        /**
         * REGISTER ROUTES
         */
        registerRoutes() {
            console.log('📋 Registering API routes...');

            // Health check
            this.registerRoute('GET', '/health', this.handleHealth.bind(this), false);

            // Pattern matching
            this.registerRoute('POST', '/patterns/match', this.handlePatternMatch.bind(this));

            // Inference
            this.registerRoute('POST', '/inference/execute', this.handleInference.bind(this));

            // Query building
            this.registerRoute('POST', '/query/build', this.handleQueryBuild.bind(this));

            // Storage operations
            this.registerRoute('POST', '/storage/read', this.handleStorageRead.bind(this));
            this.registerRoute('POST', '/storage/list', this.handleStorageList.bind(this));

            // Analytics
            this.registerRoute('POST', '/analytics/query', this.handleAnalytics.bind(this));

            // Model operations
            this.registerRoute('GET', '/models/list', this.handleModelsList.bind(this));
            this.registerRoute('GET', '/models/info/:id', this.handleModelInfo.bind(this));

            // Node operations
            this.registerRoute('POST', '/nodes/register', this.handleNodeRegister.bind(this));
            this.registerRoute('POST', '/nodes/heartbeat', this.handleNodeHeartbeat.bind(this));

            // Rewards
            this.registerRoute('POST', '/rewards/process', this.handleRewardProcess.bind(this));
            this.registerRoute('GET', '/rewards/balance/:nodeId', this.handleRewardBalance.bind(this));

            console.log(`✅ Registered ${this.state.routes.size} routes`);
        },

        /**
         * REGISTER ROUTE
         */
        registerRoute(method, path, handler, requiresAuth = true) {
            const routeKey = `${method}:${path}`;
            
            this.state.routes.set(routeKey, {
                method,
                path,
                handler,
                requiresAuth
            });
        },

        /**
         * SETUP REQUEST INTERCEPTOR
         */
        setupRequestInterceptor() {
            // Intercept fetch requests
            const originalFetch = window.fetch;

            window.fetch = async (url, options = {}) => {
                // Check if this is an API request
                if (typeof url === 'string' && url.startsWith(this.config.baseUrl)) {
                    return this.handleRequest(url, options);
                }

                // Pass through non-API requests
                return originalFetch(url, options);
            };

            console.log('✅ Request interceptor setup');
        },

        /**
         * HANDLE REQUEST
         */
        async handleRequest(url, options) {
            const method = options.method || 'GET';
            const path = url.replace(this.config.baseUrl, '');

            try {
                // Find route
                const route = this.findRoute(method, path);

                if (!route) {
                    return this.createResponse(404, { error: 'Route not found' });
                }

                // Check authentication
                if (route.requiresAuth && this.config.requireAuth) {
                    const authResult = this.authenticate(options.headers);
                    
                    if (!authResult.success) {
                        return this.createResponse(401, { error: 'Unauthorized' });
                    }

                    options.apiKey = authResult.apiKey;
                }

                // Check rate limiting
                const rateLimitResult = this.checkRateLimit(options.apiKey || 'anonymous');
                
                if (!rateLimitResult.allowed) {
                    return this.createResponse(429, { 
                        error: 'Rate limit exceeded',
                        retryAfter: rateLimitResult.retryAfter
                    });
                }

                // Parse body
                let body = null;
                if (options.body) {
                    try {
                        body = JSON.parse(options.body);
                    } catch {
                        return this.createResponse(400, { error: 'Invalid JSON body' });
                    }
                }

                // Log request
                if (this.config.logRequests) {
                    this.logRequest(method, path, options.apiKey);
                }

                // Execute handler
                const result = await route.handler(body, options);

                // Return response
                return this.createResponse(200, result);

            } catch (error) {
                console.error('❌ Request handling failed:', error);
                return this.createResponse(500, { 
                    error: 'Internal server error',
                    message: error.message
                });
            }
        },

        /**
         * FIND ROUTE
         */
        findRoute(method, path) {
            // Try exact match first
            const exactKey = `${method}:${path}`;
            if (this.state.routes.has(exactKey)) {
                return this.state.routes.get(exactKey);
            }

            // Try parameter matching
            for (const [key, route] of this.state.routes) {
                if (route.method !== method) continue;

                const paramMatch = this.matchPathWithParams(route.path, path);
                if (paramMatch) {
                    return { ...route, params: paramMatch };
                }
            }

            return null;
        },

        /**
         * MATCH PATH WITH PARAMS
         */
        matchPathWithParams(routePath, requestPath) {
            const routeParts = routePath.split('/');
            const requestParts = requestPath.split('/');

            if (routeParts.length !== requestParts.length) {
                return null;
            }

            const params = {};

            for (let i = 0; i < routeParts.length; i++) {
                if (routeParts[i].startsWith(':')) {
                    const paramName = routeParts[i].substring(1);
                    params[paramName] = requestParts[i];
                } else if (routeParts[i] !== requestParts[i]) {
                    return null;
                }
            }

            return params;
        },

        /**
         * AUTHENTICATE
         */
        authenticate(headers) {
            if (!headers || !headers.Authorization) {
                return { success: false, error: 'No authorization header' };
            }

            const authHeader = headers.Authorization;
            const match = authHeader.match(/Bearer (.+)/);

            if (!match) {
                return { success: false, error: 'Invalid authorization format' };
            }

            const apiKey = match[1];

            // Validate API key
            const keyInfo = this.state.apiKeys.get(apiKey);

            if (!keyInfo) {
                return { success: false, error: 'Invalid API key' };
            }

            if (keyInfo.revoked) {
                return { success: false, error: 'API key revoked' };
            }

            return { success: true, apiKey, keyInfo };
        },

        /**
         * SETUP RATE LIMITING
         */
        setupRateLimiting() {
            // Clean up rate limit records periodically
            setInterval(() => {
                const now = Date.now();
                
                for (const [key, limits] of this.state.rateLimits) {
                    // Remove old minute entries
                    limits.minuteRequests = limits.minuteRequests.filter(
                        t => now - t < 60000
                    );
                    
                    // Remove old hour entries
                    limits.hourRequests = limits.hourRequests.filter(
                        t => now - t < 3600000
                    );
                    
                    // Remove if empty
                    if (limits.minuteRequests.length === 0 && limits.hourRequests.length === 0) {
                        this.state.rateLimits.delete(key);
                    }
                }
            }, 60000); // Every minute

            console.log('✅ Rate limiting setup');
        },

        /**
         * CHECK RATE LIMIT
         */
        checkRateLimit(key) {
            const now = Date.now();

            if (!this.state.rateLimits.has(key)) {
                this.state.rateLimits.set(key, {
                    minuteRequests: [],
                    hourRequests: []
                });
            }

            const limits = this.state.rateLimits.get(key);

            // Clean old entries
            limits.minuteRequests = limits.minuteRequests.filter(t => now - t < 60000);
            limits.hourRequests = limits.hourRequests.filter(t => now - t < 3600000);

            // Check limits
            if (limits.minuteRequests.length >= this.config.maxRequestsPerMinute) {
                return { 
                    allowed: false, 
                    retryAfter: Math.ceil((60000 - (now - limits.minuteRequests[0])) / 1000)
                };
            }

            if (limits.hourRequests.length >= this.config.maxRequestsPerHour) {
                return { 
                    allowed: false, 
                    retryAfter: Math.ceil((3600000 - (now - limits.hourRequests[0])) / 1000)
                };
            }

            // Add current request
            limits.minuteRequests.push(now);
            limits.hourRequests.push(now);

            return { allowed: true };
        },

        /**
         * CREATE RESPONSE
         */
        createResponse(status, data) {
            return new Response(JSON.stringify(data), {
                status,
                headers: {
                    'Content-Type': 'application/json',
                    'X-API-Version': this.version,
                    ...(this.config.enableCORS ? {
                        'Access-Control-Allow-Origin': '*',
                        'Access-Control-Allow-Methods': 'GET, POST, PUT, DELETE',
                        'Access-Control-Allow-Headers': 'Content-Type, Authorization'
                    } : {})
                }
            });
        },

        /**
         * LOG REQUEST
         */
        logRequest(method, path, apiKey) {
            this.state.requestLog.push({
                timestamp: new Date().toISOString(),
                method,
                path,
                apiKey: apiKey || 'anonymous'
            });

            // Keep last 1000 requests
            if (this.state.requestLog.length > 1000) {
                this.state.requestLog.shift();
            }
        },

        /**
         * ROUTE HANDLERS
         */

        handleHealth() {
            return {
                status: 'healthy',
                version: this.version,
                timestamp: new Date().toISOString()
            };
        },

        async handlePatternMatch(body) {
            if (!body || !body.query) {
                throw new Error('Query is required');
            }

            // Delegate to pattern matching system
            if (window.ConsensusPatternMatcher) {
                const results = await window.ConsensusPatternMatcher.match(body.query);
                return { success: true, results };
            }

            throw new Error('Pattern matching system not available');
        },

        async handleInference(body) {
            if (!body || !body.modelPath || !body.input) {
                throw new Error('Model path and input are required');
            }

            // Delegate to inference engine
            if (window.LocalInferenceEngine) {
                const result = await window.LocalInferenceEngine.execute(body.modelPath, body.input);
                return { success: true, result };
            }

            throw new Error('Inference engine not available');
        },

        async handleQueryBuild(body) {
            if (!body) {
                throw new Error('Query specification is required');
            }

            // Delegate to query builder
            if (window.AdvancedQueryBuilder) {
                const query = await window.AdvancedQueryBuilder.build(body);
                return { success: true, query };
            }

            throw new Error('Query builder not available');
        },

        async handleStorageRead(body) {
            if (!body || !body.path) {
                throw new Error('Path is required');
            }

            // Delegate to storage system
            if (window.MultiStorageManager) {
                const data = await window.MultiStorageManager.read(body.path);
                return { success: true, data };
            }

            throw new Error('Storage system not available');
        },

        async handleStorageList(body) {
            const path = body?.path || '/';

            // Delegate to storage system
            if (window.MultiStorageManager) {
                const files = await window.MultiStorageManager.list(path);
                return { success: true, files };
            }

            throw new Error('Storage system not available');
        },

        async handleAnalytics(body) {
            if (!body) {
                throw new Error('Query parameters are required');
            }

            // Delegate to analytics system
            if (window.AnalyticsEngine) {
                const results = await window.AnalyticsEngine.query(body);
                return { success: true, results };
            }

            throw new Error('Analytics system not available');
        },

        async handleModelsList() {
            if (window.NeuroArchitect) {
                const models = window.NeuroArchitect.state.models;
                return { 
                    success: true, 
                    models: models.map(m => ({
                        name: m.name,
                        version: m.version,
                        created: m.metadata.created,
                        patterns: m.metadata.evolvedPatterns
                    }))
                };
            }

            throw new Error('Neuro Architect not available');
        },

        async handleModelInfo(body, options) {
            const modelId = options.params?.id;

            if (!modelId) {
                throw new Error('Model ID is required');
            }

            if (window.NeuroArchitect) {
                const model = window.NeuroArchitect.state.models.find(m => m.name === modelId);
                
                if (!model) {
                    throw new Error('Model not found');
                }

                return { success: true, model };
            }

            throw new Error('Neuro Architect not available');
        },

        async handleNodeRegister(body) {
            if (!body || !body.nodeId || !body.type) {
                throw new Error('Node ID and type are required');
            }

            if (window.MetaCoordinator) {
                const nodeId = await window.MetaCoordinator.registerNode(body.type, body.metadata);
                
                return { 
                    success: true, 
                    nodeId,
                    txId: `tx_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
                };
            }

            throw new Error('Meta Coordinator not available');
        },

        async handleNodeHeartbeat(body) {
            if (!body || !body.nodeId) {
                throw new Error('Node ID is required');
            }

            if (window.MetaCoordinator) {
                await window.MetaCoordinator.updateNodeHeartbeat(body.nodeId);
                return { success: true };
            }

            throw new Error('Meta Coordinator not available');
        },

        async handleRewardProcess(body) {
            if (!body || !body.nodeId || !body.rewardType || !body.amount) {
                throw new Error('Node ID, reward type, and amount are required');
            }

            if (window.MetaCoordinator) {
                await window.MetaCoordinator.queueReward(
                    body.nodeId,
                    body.rewardType,
                    body.amount,
                    body.reason
                );

                return { 
                    success: true,
                    txId: `tx_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
                };
            }

            throw new Error('Meta Coordinator not available');
        },

        async handleRewardBalance(body, options) {
            const nodeId = options.params?.nodeId;

            if (!nodeId) {
                throw new Error('Node ID is required');
            }

            if (window.MetaCoordinator) {
                const node = window.MetaCoordinator.state.nodeRegistry.get(nodeId);
                
                if (!node) {
                    throw new Error('Node not found');
                }

                // Get balance from database
                const result = await window.MetaCoordinator.state.db.query(
                    'SELECT rewards_earned FROM neurosymbolic_nodes WHERE id = $1',
                    [nodeId]
                );

                const balance = result.rows[0]?.rewards_earned || 0;

                return { success: true, nodeId, balance };
            }

            throw new Error('Meta Coordinator not available');
        },

        /**
         * GENERATE API KEY
         */
        generateAPIKey(name, permissions = []) {
            const key = 'aev_' + Array.from({ length: 32 }, () => 
                Math.random().toString(36).substr(2, 1)
            ).join('');

            this.state.apiKeys.set(key, {
                name,
                permissions,
                created: Date.now(),
                revoked: false
            });

            this.saveAPIKeys();

            return key;
        },

        /**
         * REVOKE API KEY
         */
        revokeAPIKey(key) {
            const keyInfo = this.state.apiKeys.get(key);
            
            if (keyInfo) {
                keyInfo.revoked = true;
                this.saveAPIKeys();
                return true;
            }

            return false;
        },

        /**
         * LOAD API KEYS
         */
        loadAPIKeys() {
            try {
                const saved = localStorage.getItem('api_gateway_keys');
                if (saved) {
                    const keys = JSON.parse(saved);
                    this.state.apiKeys = new Map(Object.entries(keys));
                    console.log(`✅ Loaded ${this.state.apiKeys.size} API keys`);
                }
            } catch (error) {
                console.warn('⚠️ Could not load API keys:', error);
            }
        },

        /**
         * SAVE API KEYS
         */
        saveAPIKeys() {
            try {
                const keys = Object.fromEntries(this.state.apiKeys);
                localStorage.setItem('api_gateway_keys', JSON.stringify(keys));
            } catch (error) {
                console.warn('⚠️ Could not save API keys:', error);
            }
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                routes: this.state.routes.size,
                apiKeys: this.state.apiKeys.size,
                requests: this.state.requestLog.length,
                baseUrl: this.config.baseUrl
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            APIGateway.init();
        });
    } else {
        APIGateway.init();
    }

    // Export globally
    window.APIGateway = APIGateway;

    console.log('✅ API Gateway loaded');
    console.log('🌐 Features: RESTful API, Authentication, Rate limiting, Request validation');

})();