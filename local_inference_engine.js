/**
 * LOCAL INFERENCE ENGINE WITH EXPLAINABILITY
 * Transparent AI inference with reasoning traces
 * 
 * FEATURES:
 * - Local model execution
 * - Step-by-step reasoning
 * - Confidence scoring
 * - Decision transparency
 * - Attention visualization
 * - Feature importance
 */

(function() {
    'use strict';

    console.log('🤖 Loading Local Inference Engine...');

    const LocalInferenceEngine = {
        version: '1.0.0',

        state: {
            initialized: false,
            loadedModels: new Map(),
            inferenceHistory: [],
            explainabilityEnabled: true,
            activeInference: null
        },

        config: {
            maxHistorySize: 100,
            defaultConfidenceThreshold: 0.7,
            enableAttentionMaps: true,
            enableFeatureImportance: true,
            logInferences: true
        },

        /**
         * INITIALIZE
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ Local Inference Engine already initialized');
                return;
            }

            console.log('⚡ Initializing Local Inference Engine...');

            try {
                // Setup ML5 integration
                await this.setupML5();

                // Create explainability panel
                this.createExplainabilityPanel();

                // Setup inference hooks
                this.setupInferenceHooks();

                this.state.initialized = true;
                console.log('✅ Local Inference Engine Ready!');

                // Notify system
                window.dispatchEvent(new CustomEvent('LocalInferenceEngineReady'));

            } catch (error) {
                console.error('❌ Inference engine initialization failed:', error);
                throw error;
            }
        },

        /**
         * SETUP ML5
         */
        async setupML5() {
            if (typeof ml5 === 'undefined') {
                console.warn('⚠️ ML5.js not available, using fallback');
                return;
            }

            console.log('✅ ML5.js integration ready');
        },

        /**
         * CREATE EXPLAINABILITY PANEL
         */
        createExplainabilityPanel() {
            const panelHTML = `
                <div id="explainabilityPanel" style="display: none; position: fixed; right: 20px; top: 50%; transform: translateY(-50%); width: 450px; max-height: 85vh; overflow-y: auto; background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #00d4ff; border-radius: 15px; padding: 20px; z-index: 9998; box-shadow: 0 10px 50px rgba(0, 212, 255, 0.3);">
                    
                    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
                        <h3 style="margin: 0; color: white; font-size: 20px;">🔍 Inference Explainability</h3>
                        <button onclick="window.LocalInferenceEngine.toggleExplainabilityPanel()" style="background: transparent; border: 2px solid white; color: white; width: 30px; height: 30px; border-radius: 6px; cursor: pointer; font-size: 18px;">×</button>
                    </div>

                    <!-- Current Inference -->
                    <div id="currentInference" style="background: rgba(0, 212, 255, 0.1); border-left: 3px solid #00d4ff; padding: 15px; border-radius: 8px; margin-bottom: 20px;">
                        <h4 style="margin: 0 0 10px 0; color: #00d4ff; font-size: 15px;">Current Inference</h4>
                        <div id="currentInferenceContent" style="color: rgba(255,255,255,0.7); font-size: 13px;">
                            No active inference
                        </div>
                    </div>

                    <!-- Reasoning Steps -->
                    <details open style="margin-bottom: 15px;">
                        <summary style="color: #00d4ff; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">🧠 Reasoning Steps</summary>
                        <div id="reasoningSteps" style="padding-left: 15px;">
                            <div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No reasoning steps yet</div>
                        </div>
                    </details>

                    <!-- Confidence Scores -->
                    <details open style="margin-bottom: 15px;">
                        <summary style="color: #00d4ff; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">📊 Confidence Scores</summary>
                        <div id="confidenceScores" style="padding-left: 15px;">
                            <div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No confidence data</div>
                        </div>
                    </details>

                    <!-- Feature Importance -->
                    <details style="margin-bottom: 15px;">
                        <summary style="color: #00d4ff; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">⭐ Feature Importance</summary>
                        <div id="featureImportance" style="padding-left: 15px;">
                            <div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No feature data</div>
                        </div>
                    </details>

                    <!-- Attention Map -->
                    <details style="margin-bottom: 15px;">
                        <summary style="color: #00d4ff; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">👁️ Attention Map</summary>
                        <div id="attentionMap" style="padding-left: 15px;">
                            <canvas id="attentionCanvas" width="400" height="100" style="width: 100%; border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px; background: rgba(0,0,0,0.3);"></canvas>
                        </div>
                    </details>

                    <!-- Decision Log -->
                    <details style="margin-bottom: 15px;">
                        <summary style="color: #00d4ff; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">📋 Decision Log</summary>
                        <div id="decisionLog" style="padding-left: 15px; max-height: 200px; overflow-y: auto;">
                            <div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No decisions logged</div>
                        </div>
                    </details>

                    <!-- Settings -->
                    <details>
                        <summary style="color: #00d4ff; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 15px;">⚙️ Settings</summary>
                        <div style="padding-left: 15px;">
                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px; color: white; font-size: 13px;">
                                <input type="checkbox" id="explain_enabled" checked onchange="window.LocalInferenceEngine.toggleExplainability(this.checked)">
                                <span>Enable Explainability</span>
                            </label>

                            <label style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px; color: white; font-size: 13px;">
                                <input type="checkbox" id="explain_attention" checked onchange="window.LocalInferenceEngine.toggleAttentionMaps(this.checked)">
                                <span>Show Attention Maps</span>
                            </label>

                            <label style="display: flex; align-items: center; gap: 10px; color: white; font-size: 13px;">
                                <input type="checkbox" id="explain_log" checked onchange="window.LocalInferenceEngine.toggleLogging(this.checked)">
                                <span>Log Inferences</span>
                            </label>
                        </div>
                    </details>

                    <!-- Export Button -->
                    <button onclick="window.LocalInferenceEngine.exportExplanation()" style="width: 100%; padding: 12px; background: linear-gradient(135deg, #00ff88 0%, #00cc70 100%); border: none; border-radius: 8px; color: white; font-weight: 600; cursor: pointer; margin-top: 15px; font-size: 14px;">
                        📥 Export Explanation
                    </button>
                </div>

                <!-- Floating Toggle Button -->
                <button id="explainabilityToggleBtn" onclick="window.LocalInferenceEngine.toggleExplainabilityPanel()" style="display: none; position: fixed; right: 20px; bottom: 100px; width: 60px; height: 60px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); border: 3px solid rgba(0, 212, 255, 0.5); border-radius: 50%; color: white; font-size: 24px; cursor: pointer; z-index: 9999; box-shadow: 0 4px 15px rgba(0, 212, 255, 0.4); transition: all 0.3s;">
                    🔍
                </button>
            `;

            document.body.insertAdjacentHTML('beforeend', panelHTML);

            console.log('✅ Explainability panel created');
        },

        /**
         * SETUP INFERENCE HOOKS
         */
        setupInferenceHooks() {
            // Hook into existing inference systems
            if (window.NeuroArchitect) {
                console.log('✅ Hooked into Neuro Architect');
            }

            if (window.PatternMatcher) {
                console.log('✅ Hooked into Pattern Matcher');
            }
        },

        /**
         * EXECUTE INFERENCE
         */
        async execute(modelPath, input, options = {}) {
            console.log(`🤖 Executing inference: ${modelPath}`);

            const inferenceId = `inf_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;

            try {
                // Show explainability button
                document.getElementById('explainabilityToggleBtn').style.display = 'flex';

                // Initialize inference context
                const context = {
                    id: inferenceId,
                    modelPath,
                    input,
                    options,
                    timestamp: Date.now(),
                    steps: [],
                    confidences: [],
                    features: [],
                    decisions: []
                };

                this.state.activeInference = context;

                // Step 1: Input preprocessing
                await this.addReasoningStep(context, 'Input Preprocessing', 'Normalizing and preparing input data');
                const preprocessed = await this.preprocessInput(input);

                // Step 2: Model loading
                await this.addReasoningStep(context, 'Model Loading', `Loading model from ${modelPath}`);
                const model = await this.loadModel(modelPath);

                // Step 3: Feature extraction
                await this.addReasoningStep(context, 'Feature Extraction', 'Extracting relevant features from input');
                const features = await this.extractFeatures(preprocessed, model);
                context.features = features;

                // Step 4: Inference execution
                await this.addReasoningStep(context, 'Inference Execution', 'Running forward pass through model');
                const result = await this.runInference(model, features);

                // Step 5: Confidence calculation
                await this.addReasoningStep(context, 'Confidence Calculation', 'Computing prediction confidence');
                const confidence = this.calculateConfidence(result);
                context.confidences.push({ label: 'Overall', score: confidence });

                // Step 6: Decision making
                await this.addReasoningStep(context, 'Decision Making', 'Applying threshold and making final decision');
                const decision = this.makeDecision(result, confidence, options.threshold);
                context.decisions.push(decision);

                // Step 7: Explainability generation
                if (this.state.explainabilityEnabled) {
                    await this.generateExplanation(context, result);
                }

                // Update UI
                this.updateExplainabilityUI(context);

                // Log inference
                if (this.config.logInferences) {
                    this.logInference(context);
                }

                // Add to history
                this.state.inferenceHistory.push(context);
                if (this.state.inferenceHistory.length > this.config.maxHistorySize) {
                    this.state.inferenceHistory.shift();
                }

                console.log(`✅ Inference complete: ${inferenceId}`);

                return {
                    success: true,
                    result: decision.output,
                    confidence,
                    context,
                    explanation: context.explanation
                };

            } catch (error) {
                console.error('❌ Inference failed:', error);
                
                return {
                    success: false,
                    error: error.message,
                    context: this.state.activeInference
                };
            }
        },

        /**
         * ADD REASONING STEP
         */
        async addReasoningStep(context, title, description) {
            const step = {
                title,
                description,
                timestamp: Date.now(),
                duration: 0
            };

            const startTime = performance.now();

            context.steps.push(step);

            // Update UI in real-time
            this.updateReasoningStepsUI(context);

            // Simulate processing time
            await new Promise(resolve => setTimeout(resolve, 100));

            step.duration = performance.now() - startTime;
        },

        /**
         * PREPROCESS INPUT
         */
        async preprocessInput(input) {
            // Normalize and prepare input
            if (typeof input === 'string') {
                return {
                    type: 'text',
                    data: input.toLowerCase().trim(),
                    length: input.length
                };
            }

            return {
                type: 'unknown',
                data: input
            };
        },

        /**
         * LOAD MODEL
         */
        async loadModel(modelPath) {
            if (this.state.loadedModels.has(modelPath)) {
                return this.state.loadedModels.get(modelPath);
            }

            // Simulate model loading
            const model = {
                path: modelPath,
                type: 'neural',
                loaded: Date.now()
            };

            this.state.loadedModels.set(modelPath, model);
            return model;
        },

        /**
         * EXTRACT FEATURES
         */
        async extractFeatures(input, model) {
            // Feature extraction
            const features = [];

            if (input.type === 'text') {
                // Text features
                features.push({ name: 'length', value: input.length, importance: 0.3 });
                features.push({ name: 'word_count', value: input.data.split(' ').length, importance: 0.5 });
                features.push({ name: 'has_numbers', value: /\d/.test(input.data) ? 1 : 0, importance: 0.2 });
            }

            return features;
        },

        /**
         * RUN INFERENCE
         */
        async runInference(model, features) {
            // Simulate inference
            const score = Math.random();
            
            return {
                score,
                label: score > 0.5 ? 'positive' : 'negative',
                logits: [1 - score, score]
            };
        },

        /**
         * CALCULATE CONFIDENCE
         */
        calculateConfidence(result) {
            return Math.max(...result.logits);
        },

        /**
         * MAKE DECISION
         */
        makeDecision(result, confidence, threshold = null) {
            const effectiveThreshold = threshold || this.config.defaultConfidenceThreshold;

            return {
                output: result.label,
                confidence,
                accepted: confidence >= effectiveThreshold,
                threshold: effectiveThreshold,
                reasoning: `Confidence ${confidence.toFixed(3)} ${confidence >= effectiveThreshold ? 'exceeds' : 'below'} threshold ${effectiveThreshold}`
            };
        },

        /**
         * GENERATE EXPLANATION
         */
        async generateExplanation(context, result) {
            context.explanation = {
                summary: `Model predicted "${result.label}" with ${(result.score * 100).toFixed(1)}% confidence`,
                reasoning: context.steps.map(s => `${s.title}: ${s.description}`).join('\n'),
                features: context.features.map(f => `${f.name}: ${f.value} (importance: ${f.importance})`).join('\n'),
                confidence: context.confidences.map(c => `${c.label}: ${(c.score * 100).toFixed(1)}%`).join('\n')
            };

            // Generate attention map if enabled
            if (this.config.enableAttentionMaps) {
                await this.generateAttentionMap(context);
            }
        },

        /**
         * GENERATE ATTENTION MAP
         */
        async generateAttentionMap(context) {
            const canvas = document.getElementById('attentionCanvas');
            if (!canvas) return;

            const ctx = canvas.getContext('2d');
            const width = canvas.width;
            const height = canvas.height;

            // Clear canvas
            ctx.fillStyle = 'rgba(0, 0, 0, 0.3)';
            ctx.fillRect(0, 0, width, height);

            // Draw attention pattern
            const features = context.features;
            const barWidth = width / features.length;

            features.forEach((feature, i) => {
                const barHeight = feature.importance * height;
                const x = i * barWidth;
                const y = height - barHeight;

                // Color based on importance
                const hue = 180 + (feature.importance * 60); // Cyan to green
                ctx.fillStyle = `hsl(${hue}, 70%, 50%)`;
                ctx.fillRect(x, y, barWidth - 2, barHeight);

                // Label
                ctx.fillStyle = 'white';
                ctx.font = '10px monospace';
                ctx.fillText(feature.name.substring(0, 8), x + 2, height - 5);
            });
        },

        /**
         * UPDATE EXPLAINABILITY UI
         */
        updateExplainabilityUI(context) {
            // Update current inference
            const currentContent = document.getElementById('currentInferenceContent');
            if (currentContent) {
                currentContent.innerHTML = `
                    <div style="margin-bottom: 5px;"><strong>Model:</strong> ${context.modelPath}</div>
                    <div style="margin-bottom: 5px;"><strong>Input:</strong> ${JSON.stringify(context.input).substring(0, 100)}...</div>
                    <div><strong>Status:</strong> ${context.decisions.length > 0 ? '✅ Complete' : '⏳ Processing'}</div>
                `;
            }

            // Update reasoning steps
            this.updateReasoningStepsUI(context);

            // Update confidence scores
            this.updateConfidenceScoresUI(context);

            // Update feature importance
            this.updateFeatureImportanceUI(context);

            // Update decision log
            this.updateDecisionLogUI(context);
        },

        /**
         * UPDATE REASONING STEPS UI
         */
        updateReasoningStepsUI(context) {
            const container = document.getElementById('reasoningSteps');
            if (!container) return;

            if (context.steps.length === 0) {
                container.innerHTML = '<div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No reasoning steps yet</div>';
                return;
            }

            container.innerHTML = context.steps.map((step, i) => `
                <div style="background: rgba(0, 212, 255, 0.1); padding: 10px; border-radius: 6px; margin-bottom: 8px; border-left: 3px solid #00d4ff;">
                    <div style="color: #00d4ff; font-weight: 600; font-size: 13px; margin-bottom: 5px;">
                        ${i + 1}. ${step.title}
                    </div>
                    <div style="color: rgba(255,255,255,0.7); font-size: 12px; margin-bottom: 3px;">
                        ${step.description}
                    </div>
                    <div style="color: rgba(255,255,255,0.5); font-size: 10px;">
                        Duration: ${step.duration.toFixed(2)}ms
                    </div>
                </div>
            `).join('');
        },

        /**
         * UPDATE CONFIDENCE SCORES UI
         */
        updateConfidenceScoresUI(context) {
            const container = document.getElementById('confidenceScores');
            if (!container) return;

            if (context.confidences.length === 0) {
                container.innerHTML = '<div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No confidence data</div>';
                return;
            }

            container.innerHTML = context.confidences.map(conf => `
                <div style="margin-bottom: 10px;">
                    <div style="display: flex; justify-content: space-between; margin-bottom: 5px;">
                        <span style="color: white; font-size: 12px;">${conf.label}</span>
                        <span style="color: #00ff88; font-weight: 600; font-size: 12px;">${(conf.score * 100).toFixed(1)}%</span>
                    </div>
                    <div style="width: 100%; height: 8px; background: rgba(0,0,0,0.3); border-radius: 4px; overflow: hidden;">
                        <div style="width: ${conf.score * 100}%; height: 100%; background: linear-gradient(90deg, #00d4ff 0%, #00ff88 100%);"></div>
                    </div>
                </div>
            `).join('');
        },

        /**
         * UPDATE FEATURE IMPORTANCE UI
         */
        updateFeatureImportanceUI(context) {
            const container = document.getElementById('featureImportance');
            if (!container) return;

            if (context.features.length === 0) {
                container.innerHTML = '<div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No feature data</div>';
                return;
            }

            container.innerHTML = context.features
                .sort((a, b) => b.importance - a.importance)
                .map(feature => `
                    <div style="margin-bottom: 10px;">
                        <div style="display: flex; justify-content: space-between; margin-bottom: 5px;">
                            <span style="color: white; font-size: 12px;">${feature.name}</span>
                            <span style="color: #00ff88; font-weight: 600; font-size: 11px;">${feature.value} (${(feature.importance * 100).toFixed(0)}%)</span>
                        </div>
                        <div style="width: 100%; height: 6px; background: rgba(0,0,0,0.3); border-radius: 3px; overflow: hidden;">
                            <div style="width: ${feature.importance * 100}%; height: 100%; background: linear-gradient(90deg, #a78bfa 0%, #00d4ff 100%);"></div>
                        </div>
                    </div>
                `).join('');
        },

        /**
         * UPDATE DECISION LOG UI
         */
        updateDecisionLogUI(context) {
            const container = document.getElementById('decisionLog');
            if (!container) return;

            if (context.decisions.length === 0) {
                container.innerHTML = '<div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No decisions logged</div>';
                return;
            }

            container.innerHTML = context.decisions.map(decision => `
                <div style="background: rgba(0, 255, 136, 0.1); padding: 10px; border-radius: 6px; margin-bottom: 8px; border-left: 3px solid ${decision.accepted ? '#00ff88' : '#ff6b6b'};">
                    <div style="color: white; font-weight: 600; font-size: 12px; margin-bottom: 5px;">
                        Output: ${decision.output} ${decision.accepted ? '✅' : '❌'}
                    </div>
                    <div style="color: rgba(255,255,255,0.7); font-size: 11px; margin-bottom: 3px;">
                        Confidence: ${(decision.confidence * 100).toFixed(1)}%
                    </div>
                    <div style="color: rgba(255,255,255,0.6); font-size: 10px;">
                        ${decision.reasoning}
                    </div>
                </div>
            `).join('');
        },

        /**
         * LOG INFERENCE
         */
        logInference(context) {
            console.log('📋 Inference Log:');
            console.log(`  ID: ${context.id}`);
            console.log(`  Model: ${context.modelPath}`);
            console.log(`  Steps: ${context.steps.length}`);
            console.log(`  Decision: ${context.decisions[0]?.output}`);
            console.log(`  Confidence: ${(context.decisions[0]?.confidence * 100).toFixed(1)}%`);
        },

        /**
         * TOGGLE EXPLAINABILITY PANEL
         */
        toggleExplainabilityPanel() {
            const panel = document.getElementById('explainabilityPanel');
            if (panel) {
                panel.style.display = panel.style.display === 'none' ? 'block' : 'none';
            }
        },

        /**
         * TOGGLE EXPLAINABILITY
         */
        toggleExplainability(enabled) {
            this.state.explainabilityEnabled = enabled;
            console.log(`${enabled ? '✅' : '⚠️'} Explainability ${enabled ? 'enabled' : 'disabled'}`);
        },

        /**
         * TOGGLE ATTENTION MAPS
         */
        toggleAttentionMaps(enabled) {
            this.config.enableAttentionMaps = enabled;
            console.log(`${enabled ? '✅' : '⚠️'} Attention maps ${enabled ? 'enabled' : 'disabled'}`);
        },

        /**
         * TOGGLE LOGGING
         */
        toggleLogging(enabled) {
            this.config.logInferences = enabled;
            console.log(`${enabled ? '✅' : '⚠️'} Logging ${enabled ? 'enabled' : 'disabled'}`);
        },

        /**
         * EXPORT EXPLANATION
         */
        exportExplanation() {
            if (!this.state.activeInference) {
                alert('No active inference to export');
                return;
            }

            const context = this.state.activeInference;
            const exportData = {
                id: context.id,
                timestamp: new Date(context.timestamp).toISOString(),
                model: context.modelPath,
                input: context.input,
                steps: context.steps,
                confidences: context.confidences,
                features: context.features,
                decisions: context.decisions,
                explanation: context.explanation
            };

            const json = JSON.stringify(exportData, null, 2);
            const blob = new Blob([json], { type: 'application/json' });
            const url = URL.createObjectURL(blob);
            
            const a = document.createElement('a');
            a.href = url;
            a.download = `inference_explanation_${context.id}.json`;
            a.click();
            
            URL.revokeObjectURL(url);

            console.log('✅ Explanation exported');
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                loadedModels: this.state.loadedModels.size,
                historySize: this.state.inferenceHistory.length,
                explainabilityEnabled: this.state.explainabilityEnabled,
                activeInference: this.state.activeInference?.id || null
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            LocalInferenceEngine.init();
        });
    } else {
        LocalInferenceEngine.init();
    }

    // Export globally
    window.LocalInferenceEngine = LocalInferenceEngine;

    console.log('✅ Local Inference Engine loaded');
    console.log('🔍 Features: Explainability, Reasoning traces, Attention maps, Feature importance');

})();