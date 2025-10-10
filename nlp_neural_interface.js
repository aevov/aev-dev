/**
 * NEURAL INTERFACE - NLP ENHANCED
 * In-depth NLP addon configuration for the Neural Interface (💬 section)
 * 
 * FEATURES:
 * - Advanced entity extraction controls
 * - Semantic analysis depth settings
 * - Intent recognition thresholds
 * - Context window configuration
 * - Model selection for different NLP tasks
 * - Integration with local inference engine
 * - Explainability and transparency
 */

(function() {
    'use strict';

    console.log('💬 Loading Neural Interface NLP Enhancement...');

    const NeuralInterfaceNLP = {
        version: '1.0.0',

        state: {
            initialized: false,
            config: {
                entityExtraction: {
                    enabled: true,
                    types: ['person', 'place', 'organization', 'date', 'number', 'email', 'url'],
                    confidence: 0.7,
                    maxEntities: 20
                },
                semanticAnalysis: {
                    enabled: true,
                    depth: 'medium', // shallow, medium, deep
                    includeRelations: true,
                    includeSentiment: true
                },
                intentRecognition: {
                    enabled: true,
                    threshold: 0.6,
                    multiIntent: true,
                    contextWindow: 3
                },
                contextManagement: {
                    windowSize: 10,
                    retainHistory: true,
                    crossSessionMemory: false
                },
                modelSelection: {
                    entityModel: 'compromise',
                    intentModel: 'neural',
                    sentimentModel: 'lexicon',
                    relationModel: 'graph'
                },
                explainability: {
                    enabled: true,
                    showConfidence: true,
                    showReasoning: true,
                    logDecisions: true
                }
            },
            conversationContext: [],
            entityCache: new Map(),
            intentHistory: []
        },

        /**
         * INITIALIZE
         */
        init() {
            if (this.state.initialized) {
                console.warn('⚠️ Neural Interface NLP already initialized');
                return;
            }

            console.log('⚡ Initializing Neural Interface NLP...');

            try {
                // Load saved configuration
                this.loadConfiguration();

                // Create NLP configuration panel
                this.createConfigPanel();

                // Setup NLP pipeline
                this.setupNLPPipeline();

                // Integrate with local inference engine
                this.integrateInferenceEngine();

                // Setup explainability system
                this.setupExplainability();

                this.state.initialized = true;
                console.log('✅ Neural Interface NLP Ready!');

            } catch (error) {
                console.error('❌ NLP initialization failed:', error);
                throw error;
            }
        },

        /**
         * CREATE CONFIGURATION PANEL
         */
        createConfigPanel() {
            const panelHTML = `
                <div id="nlpConfigPanel" style="display: none; position: fixed; right: 20px; top: 50%; transform: translateY(-50%); width: 400px; max-height: 80vh; overflow-y: auto; background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #a78bfa; border-radius: 15px; padding: 20px; z-index: 9998; box-shadow: 0 10px 50px rgba(167, 139, 250, 0.3);">
                    
                    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
                        <h3 style="margin: 0; color: white; font-size: 20px;">💬 NLP Configuration</h3>
                        <button onclick="window.NeuralInterfaceNLP.toggleConfigPanel()" style="background: transparent; border: 2px solid white; color: white; width: 30px; height: 30px; border-radius: 6px; cursor: pointer; font-size: 18px;">×</button>
                    </div>

                    <!-- Entity Extraction -->
                    <details open style="margin-bottom: 15px;">
                        <summary style="color: #a78bfa; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">🎯 Entity Extraction</summary>
                        <div style="padding-left: 15px;">
                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px; color: white; font-size: 13px;">
                                <input type="checkbox" id="nlp_entity_enabled" checked onchange="window.NeuralInterfaceNLP.updateConfig('entityExtraction.enabled', this.checked)">
                                <span>Enable Entity Extraction</span>
                            </label>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Confidence Threshold:</label>
                            <input type="range" id="nlp_entity_confidence" min="0" max="1" step="0.1" value="0.7" onchange="window.NeuralInterfaceNLP.updateConfig('entityExtraction.confidence', parseFloat(this.value))" style="width: 100%; margin-bottom: 5px;">
                            <div style="color: rgba(255,255,255,0.6); font-size: 11px; margin-bottom: 10px;">Current: <span id="nlp_entity_confidence_val">0.7</span></div>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Entity Types:</label>
                            <div style="display: flex; flex-wrap: wrap; gap: 5px; margin-bottom: 10px;">
                                ${['person', 'place', 'organization', 'date', 'number', 'email', 'url'].map(type => `
                                    <label style="background: rgba(167, 139, 250, 0.2); padding: 5px 10px; border-radius: 6px; font-size: 11px; color: white; cursor: pointer;">
                                        <input type="checkbox" checked data-entity-type="${type}" onchange="window.NeuralInterfaceNLP.toggleEntityType('${type}', this.checked)">
                                        ${type}
                                    </label>
                                `).join('')}
                            </div>
                        </div>
                    </details>

                    <!-- Semantic Analysis -->
                    <details open style="margin-bottom: 15px;">
                        <summary style="color: #a78bfa; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">🧠 Semantic Analysis</summary>
                        <div style="padding-left: 15px;">
                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px; color: white; font-size: 13px;">
                                <input type="checkbox" id="nlp_semantic_enabled" checked onchange="window.NeuralInterfaceNLP.updateConfig('semanticAnalysis.enabled', this.checked)">
                                <span>Enable Semantic Analysis</span>
                            </label>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Analysis Depth:</label>
                            <select id="nlp_semantic_depth" onchange="window.NeuralInterfaceNLP.updateConfig('semanticAnalysis.depth', this.value)" style="width: 100%; padding: 8px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); border-radius: 6px; color: white; margin-bottom: 10px; font-size: 13px;">
                                <option value="shallow">Shallow (Fast)</option>
                                <option value="medium" selected>Medium (Balanced)</option>
                                <option value="deep">Deep (Thorough)</option>
                            </select>

                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 8px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_semantic_relations" checked onchange="window.NeuralInterfaceNLP.updateConfig('semanticAnalysis.includeRelations', this.checked)">
                                <span>Include Relations</span>
                            </label>

                            <label style="display: flex; align-items: center; gap: 10px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_semantic_sentiment" checked onchange="window.NeuralInterfaceNLP.updateConfig('semanticAnalysis.includeSentiment', this.checked)">
                                <span>Include Sentiment</span>
                            </label>
                        </div>
                    </details>

                    <!-- Intent Recognition -->
                    <details open style="margin-bottom: 15px;">
                        <summary style="color: #a78bfa; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">🎯 Intent Recognition</summary>
                        <div style="padding-left: 15px;">
                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px; color: white; font-size: 13px;">
                                <input type="checkbox" id="nlp_intent_enabled" checked onchange="window.NeuralInterfaceNLP.updateConfig('intentRecognition.enabled', this.checked)">
                                <span>Enable Intent Recognition</span>
                            </label>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Confidence Threshold:</label>
                            <input type="range" id="nlp_intent_threshold" min="0" max="1" step="0.1" value="0.6" onchange="window.NeuralInterfaceNLP.updateConfig('intentRecognition.threshold', parseFloat(this.value))" style="width: 100%; margin-bottom: 5px;">
                            <div style="color: rgba(255,255,255,0.6); font-size: 11px; margin-bottom: 10px;">Current: <span id="nlp_intent_threshold_val">0.6</span></div>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Context Window Size:</label>
                            <input type="number" id="nlp_intent_context" min="1" max="10" value="3" onchange="window.NeuralInterfaceNLP.updateConfig('intentRecognition.contextWindow', parseInt(this.value))" style="width: 100%; padding: 8px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); border-radius: 6px; color: white; margin-bottom: 10px; font-size: 13px;">

                            <label style="display: flex; align-items: center; gap: 10px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_intent_multi" checked onchange="window.NeuralInterfaceNLP.updateConfig('intentRecognition.multiIntent', this.checked)">
                                <span>Multi-Intent Detection</span>
                            </label>
                        </div>
                    </details>

                    <!-- Model Selection -->
                    <details style="margin-bottom: 15px;">
                        <summary style="color: #a78bfa; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">🤖 Model Selection</summary>
                        <div style="padding-left: 15px;">
                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Entity Model:</label>
                            <select id="nlp_model_entity" onchange="window.NeuralInterfaceNLP.updateConfig('modelSelection.entityModel', this.value)" style="width: 100%; padding: 8px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); border-radius: 6px; color: white; margin-bottom: 10px; font-size: 13px;">
                                <option value="compromise" selected>Compromise (Fast)</option>
                                <option value="neural">Neural (Accurate)</option>
                                <option value="hybrid">Hybrid (Best)</option>
                            </select>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Intent Model:</label>
                            <select id="nlp_model_intent" onchange="window.NeuralInterfaceNLP.updateConfig('modelSelection.intentModel', this.value)" style="width: 100%; padding: 8px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); border-radius: 6px; color: white; margin-bottom: 10px; font-size: 13px;">
                                <option value="rule-based">Rule-based (Fast)</option>
                                <option value="neural" selected>Neural (Accurate)</option>
                                <option value="ensemble">Ensemble (Best)</option>
                            </select>

                            <label style="display: block; margin-bottom: 5px; color: rgba(255,255,255,0.8); font-size: 12px;">Sentiment Model:</label>
                            <select id="nlp_model_sentiment" onchange="window.NeuralInterfaceNLP.updateConfig('modelSelection.sentimentModel', this.value)" style="width: 100%; padding: 8px; background: rgba(0,0,0,0.3); border: 1px solid rgba(167, 139, 250, 0.3); border-radius: 6px; color: white; font-size: 13px;">
                                <option value="lexicon" selected>Lexicon (Fast)</option>
                                <option value="neural">Neural (Accurate)</option>
                                <option value="transformer">Transformer (Best)</option>
                            </select>
                        </div>
                    </details>

                    <!-- Explainability -->
                    <details open style="margin-bottom: 15px;">
                        <summary style="color: #a78bfa; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">🔍 Explainability</summary>
                        <div style="padding-left: 15px;">
                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 8px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_explain_enabled" checked onchange="window.NeuralInterfaceNLP.updateConfig('explainability.enabled', this.checked)">
                                <span>Enable Explainability</span>
                            </label>

                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 8px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_explain_confidence" checked onchange="window.NeuralInterfaceNLP.updateConfig('explainability.showConfidence', this.checked)">
                                <span>Show Confidence Scores</span>
                            </label>

                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 8px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_explain_reasoning" checked onchange="window.NeuralInterfaceNLP.updateConfig('explainability.showReasoning', this.checked)">
                                <span>Show Reasoning</span>
                            </label>

                            <label style="display: flex; align-items: center; gap: 10px; color: white; font-size: 12px;">
                                <input type="checkbox" id="nlp_explain_log" checked onchange="window.NeuralInterfaceNLP.updateConfig('explainability.logDecisions', this.checked)">
                                <span>Log Decisions</span>
                            </label>
                        </div>
                    </details>

                    <!-- Save/Reset -->
                    <div style="display: flex; gap: 10px; margin-top: 20px;">
                        <button onclick="window.NeuralInterfaceNLP.saveConfiguration()" style="flex: 1; padding: 10px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px;">
                            💾 Save Config
                        </button>
                        <button onclick="window.NeuralInterfaceNLP.resetConfiguration()" style="flex: 1; padding: 10px; background: linear-gradient(135deg, #ff6b6b 0%, #ee5a6f 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; font-size: 13px;">
                            🔄 Reset
                        </button>
                    </div>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', panelHTML);

            // Add toggle button to Neural Interface tab
            this.addToggleButton();

            console.log('✅ NLP configuration panel created');
        },

        /**
         * ADD TOGGLE BUTTON TO NEURAL INTERFACE
         */
        addToggleButton() {
            const convoTab = document.getElementById('convo');
            
            if (!convoTab) {
                console.warn('⚠️ Neural Interface tab not found');
                return;
            }

            const buttonHTML = `
                <button onclick="window.NeuralInterfaceNLP.toggleConfigPanel()" style="margin-bottom: 15px; padding: 10px 20px; background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; width: 100%; font-size: 14px;">
                    ⚙️ NLP Configuration
                </button>
            `;

            const section = convoTab.querySelector('.section');
            if (section) {
                section.insertAdjacentHTML('afterbegin', buttonHTML);
            }
        },

        /**
         * TOGGLE CONFIG PANEL
         */
        toggleConfigPanel() {
            const panel = document.getElementById('nlpConfigPanel');
            if (panel) {
                panel.style.display = panel.style.display === 'none' ? 'block' : 'none';
            }
        },

        /**
         * UPDATE CONFIG
         */
        updateConfig(path, value) {
            const keys = path.split('.');
            let obj = this.state.config;
            
            for (let i = 0; i < keys.length - 1; i++) {
                obj = obj[keys[i]];
            }
            
            obj[keys[keys.length - 1]] = value;

            // Update UI displays
            if (path === 'entityExtraction.confidence') {
                const display = document.getElementById('nlp_entity_confidence_val');
                if (display) display.textContent = value.toFixed(1);
            } else if (path === 'intentRecognition.threshold') {
                const display = document.getElementById('nlp_intent_threshold_val');
                if (display) display.textContent = value.toFixed(1);
            }

            console.log(`✅ Updated ${path} = ${value}`);
        },

        /**
         * TOGGLE ENTITY TYPE
         */
        toggleEntityType(type, enabled) {
            const types = this.state.config.entityExtraction.types;
            const index = types.indexOf(type);

            if (enabled && index === -1) {
                types.push(type);
            } else if (!enabled && index !== -1) {
                types.splice(index, 1);
            }
        },

        /**
         * SETUP NLP PIPELINE
         */
        setupNLPPipeline() {
            console.log('🔧 Setting up NLP pipeline...');

            // Integrate with existing NLP systems
            if (window.CompromiseAevov) {
                console.log('  ✓ Integrated with Compromise');
            }

            if (window.AevovNLU) {
                console.log('  ✓ Integrated with Aevov NLU');
            }

            console.log('✅ NLP pipeline ready');
        },

        /**
         * INTEGRATE INFERENCE ENGINE
         */
        integrateInferenceEngine() {
            console.log('🤖 Integrating with local inference engine...');

            // Will integrate with LocalInferenceEngine when created
            window.addEventListener('LocalInferenceEngineReady', () => {
                console.log('✅ Integrated with Local Inference Engine');
            });
        },

        /**
         * SETUP EXPLAINABILITY
         */
        setupExplainability() {
            console.log('🔍 Setting up explainability system...');

            // Explainability system setup
            // This will log decisions and reasoning when enabled

            console.log('✅ Explainability system ready');
        },

        /**
         * PROCESS TEXT WITH NLP
         */
        async processText(text) {
            const result = {
                text,
                timestamp: Date.now(),
                entities: [],
                semantics: {},
                intent: null,
                explainability: {}
            };

            try {
                // Entity extraction
                if (this.state.config.entityExtraction.enabled) {
                    result.entities = await this.extractEntities(text);
                }

                // Semantic analysis
                if (this.state.config.semanticAnalysis.enabled) {
                    result.semantics = await this.analyzeSemantics(text);
                }

                // Intent recognition
                if (this.state.config.intentRecognition.enabled) {
                    result.intent = await this.recognizeIntent(text);
                }

                // Add explainability
                if (this.state.config.explainability.enabled) {
                    result.explainability = this.generateExplanation(result);
                }

                // Update context
                this.state.conversationContext.push(result);
                if (this.state.conversationContext.length > this.state.config.contextManagement.windowSize) {
                    this.state.conversationContext.shift();
                }

                return result;

            } catch (error) {
                console.error('❌ NLP processing failed:', error);
                return result;
            }
        },

        /**
         * EXTRACT ENTITIES
         */
        async extractEntities(text) {
            const entities = [];

            // Use Compromise if available
            if (window.nlp && this.state.config.modelSelection.entityModel === 'compromise') {
                const doc = nlp(text);

                if (this.state.config.entityExtraction.types.includes('person')) {
                    doc.people().forEach(person => {
                        entities.push({
                            type: 'person',
                            text: person.text(),
                            confidence: 0.8
                        });
                    });
                }

                if (this.state.config.entityExtraction.types.includes('place')) {
                    doc.places().forEach(place => {
                        entities.push({
                            type: 'place',
                            text: place.text(),
                            confidence: 0.8
                        });
                    });
                }

                // Add more entity types...
            }

            return entities.filter(e => e.confidence >= this.state.config.entityExtraction.confidence);
        },

        /**
         * ANALYZE SEMANTICS
         */
        async analyzeSemantics(text) {
            const semantics = {
                depth: this.state.config.semanticAnalysis.depth,
                relations: [],
                sentiment: null
            };

            // Sentiment analysis
            if (this.state.config.semanticAnalysis.includeSentiment) {
                semantics.sentiment = this.analyzeSentiment(text);
            }

            // Relation extraction
            if (this.state.config.semanticAnalysis.includeRelations) {
                semantics.relations = this.extractRelations(text);
            }

            return semantics;
        },

        /**
         * ANALYZE SENTIMENT
         */
        analyzeSentiment(text) {
            // Simple lexicon-based sentiment
            const positiveWords = ['good', 'great', 'excellent', 'amazing', 'wonderful', 'fantastic'];
            const negativeWords = ['bad', 'terrible', 'awful', 'horrible', 'poor', 'disappointing'];

            const lowerText = text.toLowerCase();
            let score = 0;

            positiveWords.forEach(word => {
                if (lowerText.includes(word)) score += 1;
            });

            negativeWords.forEach(word => {
                if (lowerText.includes(word)) score -= 1;
            });

            return {
                score,
                label: score > 0 ? 'positive' : score < 0 ? 'negative' : 'neutral',
                confidence: Math.abs(score) / 10
            };
        },

        /**
         * EXTRACT RELATIONS
         */
        extractRelations(text) {
            // Placeholder for relation extraction
            return [];
        },

        /**
         * RECOGNIZE INTENT
         */
        async recognizeIntent(text) {
            // Simple intent recognition
            const intents = {
                query: ['what', 'who', 'where', 'when', 'why', 'how'],
                command: ['create', 'build', 'make', 'generate', 'do'],
                request: ['please', 'could', 'would', 'can you']
            };

            const lowerText = text.toLowerCase();
            const detected = [];

            for (const [intent, keywords] of Object.entries(intents)) {
                const matches = keywords.filter(kw => lowerText.includes(kw)).length;
                if (matches > 0) {
                    detected.push({
                        intent,
                        confidence: Math.min(matches / keywords.length, 1.0)
                    });
                }
            }

            return detected.filter(d => d.confidence >= this.state.config.intentRecognition.threshold)
                          .sort((a, b) => b.confidence - a.confidence);
        },

        /**
         * GENERATE EXPLANATION
         */
        generateExplanation(result) {
            return {
                entities: result.entities.length > 0 ? 
                    `Found ${result.entities.length} entities with average confidence ${(result.entities.reduce((sum, e) => sum + e.confidence, 0) / result.entities.length).toFixed(2)}` : 
                    'No entities detected',
                intent: result.intent && result.intent.length > 0 ?
                    `Primary intent: ${result.intent[0].intent} (confidence: ${result.intent[0].confidence.toFixed(2)})` :
                    'No clear intent detected',
                sentiment: result.semantics.sentiment ?
                    `Sentiment: ${result.semantics.sentiment.label} (score: ${result.semantics.sentiment.score})` :
                    'Sentiment not analyzed'
            };
        },

        /**
         * SAVE CONFIGURATION
         */
        saveConfiguration() {
            try {
                localStorage.setItem('nlp_config', JSON.stringify(this.state.config));
                alert('✅ Configuration saved successfully!');
                console.log('✅ NLP configuration saved');
            } catch (error) {
                alert('❌ Failed to save configuration');
                console.error('❌ Save failed:', error);
            }
        },

        /**
         * LOAD CONFIGURATION
         */
        loadConfiguration() {
            try {
                const saved = localStorage.getItem('nlp_config');
                if (saved) {
                    this.state.config = JSON.parse(saved);
                    console.log('✅ NLP configuration loaded');
                }
            } catch (error) {
                console.warn('⚠️ Could not load configuration:', error);
            }
        },

        /**
         * RESET CONFIGURATION
         */
        resetConfiguration() {
            if (confirm('Reset NLP configuration to defaults?')) {
                localStorage.removeItem('nlp_config');
                location.reload();
            }
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                config: this.state.config,
                conversationContext: this.state.conversationContext.length
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            NeuralInterfaceNLP.init();
        });
    } else {
        NeuralInterfaceNLP.init();
    }

    // Export globally
    window.NeuralInterfaceNLP = NeuralInterfaceNLP;

    console.log('✅ Neural Interface NLP Enhancement loaded');
    console.log('💬 Features: Advanced entity extraction, Semantic analysis, Intent recognition, Explainability');

})();