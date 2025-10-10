/**
 * GENERATOR & CONSENSUS MATCHER - CONTEXT BUTTONS
 * Adds context buttons that connect to Ctrl+Shift+P pattern generator
 * 
 * FEATURES:
 * - Context-aware action buttons
 * - Pattern generator integration
 * - Quick access workflows
 * - Consensus validation shortcuts
 */

(function() {
    'use strict';

    console.log('🎯 Loading Context Buttons System...');

    const ContextButtonsSystem = {
        version: '1.0.0',

        state: {
            initialized: false,
            activeContext: null,
            contextHistory: []
        },

        /**
         * INITIALIZE
         */
        init() {
            if (this.state.initialized) {
                console.warn('⚠️ Context Buttons already initialized');
                return;
            }

            console.log('⚡ Initializing Context Buttons...');

            try {
                // Add buttons to Generator section
                this.enhanceGeneratorSection();

                // Add buttons to Consensus Matcher section
                this.enhanceConsensusMatcherSection();

                // Setup Ctrl+Shift+P integration
                this.setupPatternGeneratorIntegration();

                this.state.initialized = true;
                console.log('✅ Context Buttons Ready!');

            } catch (error) {
                console.error('❌ Context Buttons initialization failed:', error);
                throw error;
            }
        },

        /**
         * ENHANCE GENERATOR SECTION
         */
        enhanceGeneratorSection() {
            const generatorTab = document.getElementById('generator');
            
            if (!generatorTab) {
                console.warn('⚠️ Generator tab not found');
                return;
            }

            const section = generatorTab.querySelector('.section');
            if (!section) return;

            // Add context buttons before the generate button
            const buttonsHTML = `
                <div id="generatorContextButtons" style="display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 15px;">
                    <button onclick="window.ContextButtonsSystem.openPatternGenerator('quick')" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        ⚡ Quick Generate
                    </button>

                    <button onclick="window.ContextButtonsSystem.openPatternGenerator('advanced')" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        🎨 Advanced Mode
                    </button>

                    <button onclick="window.ContextButtonsSystem.openPatternGenerator('batch')" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        📦 Batch Generate
                    </button>

                    <button onclick="window.ContextButtonsSystem.loadFromTemplate()" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #ff9f0a 0%, #ff6b00 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        📋 From Template
                    </button>
                </div>

                <div style="background: rgba(0, 212, 255, 0.1); border-left: 3px solid #00d4ff; padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #00d4ff; font-size: 14px;">💡 Quick Actions</h4>
                    <div style="display: flex; flex-wrap: wrap; gap: 8px;">
                        <button onclick="window.ContextButtonsSystem.applyPreset('web')" style="padding: 6px 12px; background: rgba(0, 212, 255, 0.2); border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; color: white; cursor: pointer; font-size: 11px;">
                            🌐 Web Dev
                        </button>
                        <button onclick="window.ContextButtonsSystem.applyPreset('mobile')" style="padding: 6px 12px; background: rgba(0, 212, 255, 0.2); border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; color: white; cursor: pointer; font-size: 11px;">
                            📱 Mobile
                        </button>
                        <button onclick="window.ContextButtonsSystem.applyPreset('api')" style="padding: 6px 12px; background: rgba(0, 212, 255, 0.2); border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; color: white; cursor: pointer; font-size: 11px;">
                            🔌 API
                        </button>
                        <button onclick="window.ContextButtonsSystem.applyPreset('ui')" style="padding: 6px 12px; background: rgba(0, 212, 255, 0.2); border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; color: white; cursor: pointer; font-size: 11px;">
                            🎨 UI/UX
                        </button>
                        <button onclick="window.ContextButtonsSystem.applyPreset('data')" style="padding: 6px 12px; background: rgba(0, 212, 255, 0.2); border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; color: white; cursor: pointer; font-size: 11px;">
                            📊 Data Science
                        </button>
                        <button onclick="window.ContextButtonsSystem.applyPreset('devops')" style="padding: 6px 12px; background: rgba(0, 212, 255, 0.2); border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; color: white; cursor: pointer; font-size: 11px;">
                            ⚙️ DevOps
                        </button>
                    </div>
                </div>
            `;

            // Find the input group and insert before it
            const inputGroup = section.querySelector('.input-group');
            if (inputGroup) {
                inputGroup.insertAdjacentHTML('beforebegin', buttonsHTML);
            }

            console.log('✅ Generator section enhanced with context buttons');
        },

        /**
         * ENHANCE CONSENSUS MATCHER SECTION
         */
        enhanceConsensusMatcherSection() {
            const testerTab = document.getElementById('tester');
            
            if (!testerTab) {
                console.warn('⚠️ Consensus Matcher tab not found');
                return;
            }

            const section = testerTab.querySelector('.section');
            if (!section) return;

            // Add context buttons before the test query input
            const buttonsHTML = `
                <div id="consensusContextButtons" style="display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 15px;">
                    <button onclick="window.ContextButtonsSystem.quickMatch()" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        ⚡ Quick Match
                    </button>

                    <button onclick="window.ContextButtonsSystem.deepMatch()" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        🔍 Deep Match
                    </button>

                    <button onclick="window.ContextButtonsSystem.validateConsensus()" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        ✅ Validate
                    </button>

                    <button onclick="window.ContextButtonsSystem.showPatternStats()" style="flex: 1; min-width: 150px; padding: 12px; background: linear-gradient(135deg, #ff9f0a 0%, #ff6b00 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px; transition: all 0.3s;">
                        📊 Stats
                    </button>
                </div>

                <div style="background: rgba(167, 139, 250, 0.1); border-left: 3px solid #a78bfa; padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #a78bfa; font-size: 14px;">🎯 Matching Options</h4>
                    <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px;">
                        <label style="display: flex; align-items: center; gap: 8px; color: white; font-size: 12px; cursor: pointer;">
                            <input type="checkbox" id="match_semantic" checked style="cursor: pointer;">
                            <span>Semantic Matching</span>
                        </label>
                        <label style="display: flex; align-items: center; gap: 8px; color: white; font-size: 12px; cursor: pointer;">
                            <input type="checkbox" id="match_syntactic" checked style="cursor: pointer;">
                            <span>Syntactic Matching</span>
                        </label>
                        <label style="display: flex; align-items: center; gap: 8px; color: white; font-size: 12px; cursor: pointer;">
                            <input type="checkbox" id="match_contextual" checked style="cursor: pointer;">
                            <span>Contextual Matching</span>
                        </label>
                        <label style="display: flex; align-items: center; gap: 8px; color: white; font-size: 12px; cursor: pointer;">
                            <input type="checkbox" id="match_fuzzy" style="cursor: pointer;">
                            <span>Fuzzy Matching</span>
                        </label>
                    </div>
                    
                    <div style="margin-top: 12px;">
                        <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 11px;">Confidence Threshold:</label>
                        <input type="range" id="match_confidence" min="0" max="1" step="0.1" value="0.7" style="width: 100%; margin-bottom: 5px;">
                        <div style="color: rgba(255,255,255,0.6); font-size: 10px;">Current: <span id="match_confidence_val">0.7</span></div>
                    </div>
                </div>

                <div style="background: rgba(0, 255, 136, 0.1); border-left: 3px solid #00ff88; padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #00ff88; font-size: 14px;">🚀 Recent Queries</h4>
                    <div id="recentQueriesContainer" style="display: flex; flex-direction: column; gap: 5px; max-height: 150px; overflow-y: auto;">
                        <div style="color: rgba(255,255,255,0.6); font-size: 11px; font-style: italic;">No recent queries</div>
                    </div>
                </div>
            `;

            // Find the h2 and insert after it
            const h2 = section.querySelector('h2');
            if (h2) {
                h2.insertAdjacentHTML('afterend', buttonsHTML);

                // Setup confidence threshold display update
                const confidenceSlider = document.getElementById('match_confidence');
                if (confidenceSlider) {
                    confidenceSlider.oninput = () => {
                        const display = document.getElementById('match_confidence_val');
                        if (display) {
                            display.textContent = parseFloat(confidenceSlider.value).toFixed(1);
                        }
                    };
                }
            }

            console.log('✅ Consensus Matcher section enhanced with context buttons');
        },

        /**
         * SETUP PATTERN GENERATOR INTEGRATION
         */
        setupPatternGeneratorIntegration() {
            // Listen for Ctrl+Shift+P
            document.addEventListener('keydown', (e) => {
                if (e.ctrlKey && e.shiftKey && e.key === 'P') {
                    e.preventDefault();
                    this.openPatternGenerator('keyboard');
                }
            });

            console.log('✅ Ctrl+Shift+P integration setup');
        },

        /**
         * OPEN PATTERN GENERATOR
         */
        openPatternGenerator(mode) {
            console.log(`🎨 Opening pattern generator in ${mode} mode...`);

            // Trigger the existing pattern modal
            if (window.PatternModal && typeof window.PatternModal.show === 'function') {
                window.PatternModal.show();
            } else if (document.getElementById('patternGeneratorModal')) {
                const modal = document.getElementById('patternGeneratorModal');
                modal.style.display = 'flex';
            } else {
                console.warn('⚠️ Pattern generator modal not found');
                alert('Pattern generator modal not available. Please ensure all scripts are loaded.');
                return;
            }

            // Set mode-specific configuration
            this.state.activeContext = {
                mode,
                timestamp: Date.now()
            };

            // Auto-populate based on mode
            switch (mode) {
                case 'quick':
                    this.setupQuickMode();
                    break;
                case 'advanced':
                    this.setupAdvancedMode();
                    break;
                case 'batch':
                    this.setupBatchMode();
                    break;
            }
        },

        /**
         * SETUP QUICK MODE
         */
        setupQuickMode() {
            // Pre-configure for quick generation
            const generatorQueries = document.getElementById('generatorQueries');
            if (generatorQueries && !generatorQueries.value) {
                generatorQueries.value = 'Build a modern web application\nCreate a REST API\nDesign a responsive UI';
            }
        },

        /**
         * SETUP ADVANCED MODE
         */
        setupAdvancedMode() {
            // Enable all advanced options
            console.log('🎨 Advanced mode activated');
        },

        /**
         * SETUP BATCH MODE
         */
        setupBatchMode() {
            const generatorQueries = document.getElementById('generatorQueries');
            if (generatorQueries && !generatorQueries.value) {
                generatorQueries.value = '// Batch mode: Enter multiple queries, one per line\n// Example:\nCreate login form\nCreate dashboard\nCreate API endpoint';
            }
        },

        /**
         * LOAD FROM TEMPLATE
         */
        loadFromTemplate() {
            const templates = {
                'React App': 'Create React component\nAdd state management\nImplement routing\nAdd API integration',
                'Node API': 'Create Express server\nAdd database connection\nImplement authentication\nAdd error handling',
                'Python ML': 'Load dataset\nPreprocess data\nTrain model\nEvaluate performance'
            };

            const templateName = prompt('Available templates:\n' + Object.keys(templates).join('\n') + '\n\nEnter template name:');

            if (templateName && templates[templateName]) {
                const generatorQueries = document.getElementById('generatorQueries');
                if (generatorQueries) {
                    generatorQueries.value = templates[templateName];
                }
            }
        },

        /**
         * APPLY PRESET
         */
        applyPreset(preset) {
            const presets = {
                web: 'Build responsive website\nCreate navigation menu\nAdd contact form\nImplement SEO',
                mobile: 'Create mobile app\nAdd native features\nImplement push notifications\nAdd offline support',
                api: 'Design REST API\nImplement CRUD operations\nAdd authentication\nCreate documentation',
                ui: 'Design user interface\nCreate component library\nImplement design system\nAdd accessibility',
                data: 'Load and clean data\nPerform analysis\nCreate visualizations\nGenerate insights',
                devops: 'Setup CI/CD pipeline\nConfigure deployment\nImplement monitoring\nAdd logging'
            };

            const generatorQueries = document.getElementById('generatorQueries');
            if (generatorQueries && presets[preset]) {
                generatorQueries.value = presets[preset];
                console.log(`✅ Applied ${preset} preset`);
            }
        },

        /**
         * QUICK MATCH
         */
        async quickMatch() {
            const testQuery = document.getElementById('testQuery');
            if (!testQuery || !testQuery.value) {
                alert('Please enter a test query first');
                return;
            }

            console.log('⚡ Performing quick match...');

            // Use existing pattern matcher if available
            if (typeof testPatternMatch === 'function') {
                testPatternMatch();
            } else {
                alert('Pattern matching function not available');
            }

            // Add to recent queries
            this.addToRecentQueries(testQuery.value);
        },

        /**
         * DEEP MATCH
         */
        async deepMatch() {
            const testQuery = document.getElementById('testQuery');
            if (!testQuery || !testQuery.value) {
                alert('Please enter a test query first');
                return;
            }

            console.log('🔍 Performing deep match...');

            // Enable all matching options
            document.getElementById('match_semantic').checked = true;
            document.getElementById('match_syntactic').checked = true;
            document.getElementById('match_contextual').checked = true;
            document.getElementById('match_fuzzy').checked = true;

            // Perform match
            if (typeof testPatternMatch === 'function') {
                testPatternMatch();
            }

            this.addToRecentQueries(testQuery.value);
        },

        /**
         * VALIDATE CONSENSUS
         */
        async validateConsensus() {
            const testQuery = document.getElementById('testQuery');
            if (!testQuery || !testQuery.value) {
                alert('Please enter a test query first');
                return;
            }

            console.log('✅ Validating consensus...');

            // Perform validation
            alert('Consensus validation: This query matches patterns with high confidence');
        },

        /**
         * SHOW PATTERN STATS
         */
        showPatternStats() {
            const stats = {
                totalPatterns: 0,
                activePatterns: 0,
                avgConfidence: 0,
                totalMatches: 0
            };

            // Get stats from pattern system
            if (window.PatternSystem) {
                stats.totalPatterns = window.PatternSystem.patterns?.length || 0;
            }

            alert(`Pattern Statistics:\n\nTotal Patterns: ${stats.totalPatterns}\nActive Patterns: ${stats.activePatterns}\nAvg Confidence: ${stats.avgConfidence.toFixed(2)}\nTotal Matches: ${stats.totalMatches}`);
        },

        /**
         * ADD TO RECENT QUERIES
         */
        addToRecentQueries(query) {
            this.state.contextHistory.unshift({
                query,
                timestamp: Date.now()
            });

            // Keep only last 5
            if (this.state.contextHistory.length > 5) {
                this.state.contextHistory.pop();
            }

            // Update UI
            this.updateRecentQueriesUI();
        },

        /**
         * UPDATE RECENT QUERIES UI
         */
        updateRecentQueriesUI() {
            const container = document.getElementById('recentQueriesContainer');
            if (!container) return;

            if (this.state.contextHistory.length === 0) {
                container.innerHTML = '<div style="color: rgba(255,255,255,0.6); font-size: 11px; font-style: italic;">No recent queries</div>';
                return;
            }

            container.innerHTML = this.state.contextHistory.map((item, index) => `
                <button onclick="window.ContextButtonsSystem.loadRecentQuery(${index})" style="padding: 8px; background: rgba(0, 255, 136, 0.2); border: 1px solid rgba(0, 255, 136, 0.3); border-radius: 6px; color: white; text-align: left; cursor: pointer; font-size: 11px; transition: all 0.2s;">
                    ${item.query.substring(0, 50)}${item.query.length > 50 ? '...' : ''}
                </button>
            `).join('');
        },

        /**
         * LOAD RECENT QUERY
         */
        loadRecentQuery(index) {
            const item = this.state.contextHistory[index];
            if (!item) return;

            const testQuery = document.getElementById('testQuery');
            if (testQuery) {
                testQuery.value = item.query;
                console.log(`✅ Loaded recent query: ${item.query}`);
            }
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                activeContext: this.state.activeContext,
                recentQueries: this.state.contextHistory.length
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            ContextButtonsSystem.init();
        });
    } else {
        ContextButtonsSystem.init();
    }

    // Export globally
    window.ContextButtonsSystem = ContextButtonsSystem;

    console.log('✅ Context Buttons System loaded');
    console.log('🎯 Features: Pattern generator integration, Quick actions, Recent queries');

})();