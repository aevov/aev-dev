/**
 * AEVOV CLIENT ENGINE
 * Limited enterprise client environment
 * 
 * FEATURES:
 * - Sandboxed operations
 * - API-only access to Master system
 * - Limited feature set
 * - Enterprise security
 * - Audit logging
 */

(function() {
    'use strict';

    console.log('🏢 Loading Client Engine...');

    const ClientEngine = {
        version: '1.0.0',

        state: {
            initialized: false,
            apiConnected: false,
            apiEndpoint: null,
            apiToken: null,
            sandbox: true,
            allowedFeatures: new Set(),
            auditLog: []
        },

        config: {
            defaultApiEndpoint: 'https://api.aevov.ai/v1',
            maxAuditLogSize: 1000,
            apiTimeout: 30000,
            retryAttempts: 3
        },

        // Limited feature set for client mode
        features: {
            PATTERN_MATCHING: 'pattern_matching',
            INFERENCE: 'inference',
            QUERY_BUILDING: 'query_building',
            READ_ONLY_STORAGE: 'read_only_storage',
            ANALYTICS: 'analytics'
        },

        /**
         * INITIALIZE CLIENT ENGINE
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ Client Engine already initialized');
                return;
            }

            console.log('⚡ Initializing Client Engine...');

            try {
                // Load saved configuration
                this.loadConfiguration();

                // Setup API gateway
                await this.setupAPIGateway();

                // Initialize allowed features
                this.initializeFeatures();

                // Create client UI
                this.createClientUI();

                // Setup audit logging
                this.setupAuditLogging();

                this.state.initialized = true;
                console.log('✅ Client Engine Ready!');
                console.log(`🔒 Sandbox mode: ${this.state.sandbox}`);
                console.log(`📡 API endpoint: ${this.state.apiEndpoint}`);

            } catch (error) {
                console.error('❌ Client Engine initialization failed:', error);
                throw error;
            }
        },

        /**
         * SETUP API GATEWAY
         */
        async setupAPIGateway() {
            console.log('📡 Setting up API Gateway...');

            try {
                // Use saved endpoint or default
                this.state.apiEndpoint = this.state.apiEndpoint || this.config.defaultApiEndpoint;

                // Test API connection
                const response = await this.apiRequest('/health', 'GET');

                if (response.status === 'healthy') {
                    this.state.apiConnected = true;
                    console.log('✅ API Gateway connected');
                } else {
                    throw new Error('API health check failed');
                }

            } catch (error) {
                console.error('❌ API Gateway connection failed:', error);
                this.state.apiConnected = false;
                throw error;
            }
        },

        /**
         * API REQUEST
         */
        async apiRequest(endpoint, method = 'GET', data = null, retries = 0) {
            const url = `${this.state.apiEndpoint}${endpoint}`;

            try {
                const options = {
                    method,
                    headers: {
                        'Content-Type': 'application/json',
                        'X-Client-Engine': 'true',
                        'X-Client-Version': this.version
                    },
                    timeout: this.config.apiTimeout
                };

                // Add auth token if available
                if (this.state.apiToken) {
                    options.headers['Authorization'] = `Bearer ${this.state.apiToken}`;
                }

                // Add body for POST/PUT
                if (data && (method === 'POST' || method === 'PUT')) {
                    options.body = JSON.stringify(data);
                }

                const response = await fetch(url, options);

                if (!response.ok) {
                    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
                }

                const result = await response.json();

                // Log successful request
                this.auditLog('API_REQUEST', { endpoint, method, status: 'success' });

                return result;

            } catch (error) {
                console.error(`❌ API request failed: ${endpoint}`, error);

                // Retry logic
                if (retries < this.config.retryAttempts) {
                    console.log(`🔄 Retrying... (${retries + 1}/${this.config.retryAttempts})`);
                    await new Promise(resolve => setTimeout(resolve, 1000 * (retries + 1)));
                    return this.apiRequest(endpoint, method, data, retries + 1);
                }

                // Log failed request
                this.auditLog('API_REQUEST', { endpoint, method, status: 'failed', error: error.message });

                throw error;
            }
        },

        /**
         * INITIALIZE FEATURES
         */
        initializeFeatures() {
            // Default allowed features in client mode
            this.state.allowedFeatures.add(this.features.PATTERN_MATCHING);
            this.state.allowedFeatures.add(this.features.INFERENCE);
            this.state.allowedFeatures.add(this.features.QUERY_BUILDING);
            this.state.allowedFeatures.add(this.features.READ_ONLY_STORAGE);
            this.state.allowedFeatures.add(this.features.ANALYTICS);

            console.log(`✅ Initialized ${this.state.allowedFeatures.size} features`);
        },

        /**
         * CHECK FEATURE ACCESS
         */
        hasFeature(feature) {
            return this.state.allowedFeatures.has(feature);
        },

        /**
         * EXECUTE PATTERN MATCHING (via API)
         */
        async executePatternMatching(query) {
            if (!this.hasFeature(this.features.PATTERN_MATCHING)) {
                throw new Error('Pattern matching not allowed in client mode');
            }

            this.auditLog('PATTERN_MATCHING', { query });

            try {
                const result = await this.apiRequest('/patterns/match', 'POST', { query });
                return result;
            } catch (error) {
                console.error('❌ Pattern matching failed:', error);
                throw error;
            }
        },

        /**
         * EXECUTE INFERENCE (via API)
         */
        async executeInference(modelPath, input) {
            if (!this.hasFeature(this.features.INFERENCE)) {
                throw new Error('Inference not allowed in client mode');
            }

            this.auditLog('INFERENCE', { modelPath, inputLength: input.length });

            try {
                const result = await this.apiRequest('/inference/execute', 'POST', {
                    modelPath,
                    input
                });
                return result;
            } catch (error) {
                console.error('❌ Inference failed:', error);
                throw error;
            }
        },

        /**
         * BUILD QUERY (via API)
         */
        async buildQuery(querySpec) {
            if (!this.hasFeature(this.features.QUERY_BUILDING)) {
                throw new Error('Query building not allowed in client mode');
            }

            this.auditLog('QUERY_BUILDING', { querySpec });

            try {
                const result = await this.apiRequest('/query/build', 'POST', querySpec);
                return result;
            } catch (error) {
                console.error('❌ Query building failed:', error);
                throw error;
            }
        },

        /**
         * READ STORAGE (via API)
         */
        async readStorage(path) {
            if (!this.hasFeature(this.features.READ_ONLY_STORAGE)) {
                throw new Error('Storage read not allowed in client mode');
            }

            this.auditLog('STORAGE_READ', { path });

            try {
                const result = await this.apiRequest('/storage/read', 'POST', { path });
                return result;
            } catch (error) {
                console.error('❌ Storage read failed:', error);
                throw error;
            }
        },

        /**
         * GET ANALYTICS (via API)
         */
        async getAnalytics(params) {
            if (!this.hasFeature(this.features.ANALYTICS)) {
                throw new Error('Analytics not allowed in client mode');
            }

            this.auditLog('ANALYTICS', params);

            try {
                const result = await this.apiRequest('/analytics/query', 'POST', params);
                return result;
            } catch (error) {
                console.error('❌ Analytics query failed:', error);
                throw error;
            }
        },

        /**
         * SETUP AUDIT LOGGING
         */
        setupAuditLogging() {
            // Audit log is already initialized in state
            console.log('✅ Audit logging enabled');
        },

        /**
         * AUDIT LOG
         */
        auditLog(action, details) {
            const entry = {
                timestamp: new Date().toISOString(),
                action,
                details,
                user: 'client_engine'
            };

            this.state.auditLog.push(entry);

            // Trim if too large
            if (this.state.auditLog.length > this.config.maxAuditLogSize) {
                this.state.auditLog.shift();
            }

            // Also log to console in development
            if (console.log) {
                console.log(`📋 Audit: ${action}`, details);
            }
        },

        /**
         * GET AUDIT LOG
         */
        getAuditLog(limit = 100) {
            return this.state.auditLog.slice(-limit);
        },

        /**
         * CREATE CLIENT UI
         */
        createClientUI() {
            const uiHTML = `
                <div id="clientEnginePanel" style="position: fixed; right: 20px; top: 80px; width: 350px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: 2px solid #00ff88; border-radius: 12px; padding: 20px; z-index: 9997; box-shadow: 0 4px 20px rgba(0, 255, 136, 0.3); color: white;">
                    <h3 style="margin: 0 0 15px 0; font-size: 18px;">🏢 Client Engine</h3>
                    
                    <div style="background: rgba(0, 0, 0, 0.3); padding: 12px; border-radius: 8px; margin-bottom: 12px; font-size: 13px;">
                        <div><strong>API Status:</strong> <span id="client_api_status">Connecting...</span></div>
                        <div><strong>Features:</strong> <span id="client_features">0</span></div>
                        <div><strong>Sandbox:</strong> <span id="client_sandbox">Enabled</span></div>
                        <div><strong>Requests:</strong> <span id="client_requests">0</span></div>
                    </div>

                    <div style="margin-bottom: 12px;">
                        <label style="display: block; margin-bottom: 5px; font-size: 13px; font-weight: 600;">Query:</label>
                        <input type="text" id="clientQueryInput" placeholder="Enter your query..." style="width: 100%; padding: 8px; background: rgba(0, 0, 0, 0.3); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 6px; color: white; font-size: 13px;">
                    </div>

                    <button onclick="window.ClientEngine.executePatternMatching(document.getElementById('clientQueryInput').value)" style="width: 100%; padding: 10px; background: rgba(255, 255, 255, 0.2); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 8px; color: white; font-weight: 600; cursor: pointer; margin-bottom: 8px; font-size: 13px;">
                        🎯 Execute Pattern Match
                    </button>

                    <button onclick="window.ClientEngine.viewAuditLog()" style="width: 100%; padding: 10px; background: rgba(255, 255, 255, 0.2); border: 1px solid rgba(255, 255, 255, 0.3); border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px;">
                        📋 View Audit Log
                    </button>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', uiHTML);

            // Update UI periodically
            setInterval(() => this.updateClientUI(), 2000);

            console.log('✅ Client Engine UI created');
        },

        /**
         * UPDATE CLIENT UI
         */
        updateClientUI() {
            const apiStatus = this.state.apiConnected ? 'Connected ✅' : 'Disconnected ⚠️';
            const features = this.state.allowedFeatures.size;
            const sandbox = this.state.sandbox ? 'Enabled 🔒' : 'Disabled ⚠️';
            const requests = this.state.auditLog.length;

            const apiStatusEl = document.getElementById('client_api_status');
            const featuresEl = document.getElementById('client_features');
            const sandboxEl = document.getElementById('client_sandbox');
            const requestsEl = document.getElementById('client_requests');

            if (apiStatusEl) apiStatusEl.textContent = apiStatus;
            if (featuresEl) featuresEl.textContent = features;
            if (sandboxEl) sandboxEl.textContent = sandbox;
            if (requestsEl) requestsEl.textContent = requests;
        },

        /**
         * VIEW AUDIT LOG
         */
        viewAuditLog() {
            const log = this.getAuditLog(20);
            console.table(log);
            alert(`Audit Log (last 20 entries):\n\n${JSON.stringify(log, null, 2)}`);
        },

        /**
         * LOAD CONFIGURATION
         */
        loadConfiguration() {
            try {
                const saved = localStorage.getItem('client_engine_config');
                if (saved) {
                    const config = JSON.parse(saved);
                    this.state.apiEndpoint = config.apiEndpoint;
                    this.state.apiToken = config.apiToken;
                    console.log('✅ Configuration loaded');
                }
            } catch (error) {
                console.warn('⚠️ Could not load configuration:', error);
            }
        },

        /**
         * SAVE CONFIGURATION
         */
        saveConfiguration() {
            try {
                const config = {
                    apiEndpoint: this.state.apiEndpoint,
                    apiToken: this.state.apiToken
                };
                localStorage.setItem('client_engine_config', JSON.stringify(config));
                console.log('✅ Configuration saved');
            } catch (error) {
                console.warn('⚠️ Could not save configuration:', error);
            }
        },

        /**
         * SHUTDOWN
         */
        async shutdown() {
            console.log('⏸️ Shutting down Client Engine...');

            this.saveConfiguration();
            this.state.initialized = false;

            console.log('✅ Client Engine shut down');
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                apiConnected: this.state.apiConnected,
                features: Array.from(this.state.allowedFeatures),
                sandbox: this.state.sandbox,
                requests: this.state.auditLog.length
            };
        }
    };

    // Export globally
    window.ClientEngine = ClientEngine;

    console.log('✅ Client Engine loaded');
    console.log('🏢 Features: API-only, Sandboxed, Audit logging');

})();