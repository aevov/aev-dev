/**
 * AEVOV EXPLAINABILITY SYSTEM INTEGRATION
 * Connects the explainability module to the main Aevov pattern system
 * 
 * Add this script to your fixed_convobuilder.html AFTER all other scripts
 * Place before the closing </body> tag
 */

(function() {
    'use strict';

    console.log('🔗 Loading Explainability Integration...');

    const ExplainabilityIntegration = {
        initialized: false,

        /**
         * Initialize integration
         */
        async init() {
            if (this.initialized) return;

            console.log('🔧 Initializing Explainability Integration...');

            // Wait for required systems
            await this.waitForSystems();

            // Hook into inference engine
            this.hookInferenceEngine();

            // Hook into pattern system
            this.hookPatternSystem();

            // Hook into BLOOM engine
            this.hookBloomEngine();

            // Hook into Pattern Sync Protocol
            this.hookPatternSync();

            // Set up UI integration
            this.setupUIIntegration();

            this.initialized = true;
            console.log('✅ Explainability Integration complete');
        },

        /**
         * Wait for all required systems
         */
        async waitForSystems() {
            return new Promise((resolve) => {
                const checkSystems = () => {
                    if (window.AevovExplainability && 
                        (window.runInference || window.ComparatorEngine)) {
                        resolve();
                    } else {
                        setTimeout(checkSystems, 100);
                    }
                };
                checkSystems();
            });
        },

        /**
         * Hook into inference engine
         */
        hookInferenceEngine() {
            console.log('  🔌 Hooking inference engine...');

            // Hook main inference function
            if (window.runInference) {
                const original = window.runInference;

                window.runInference = async function(query) {
                    // Start explainability trace
                    const traceId = window.AevovExplainability.generateTraceId();
                    const trace = window.AevovExplainability.beginTrace(traceId, query);

                    const startTime = performance.now();

                    try {
                        // Add neural processing step
                        window.AevovExplainability.addTraceStep('neural', {
                            operation: 'embedding_generation',
                            input: query,
                            timestamp: performance.now()
                        });

                        // Run original inference
                        const result = await original.apply(this, arguments);

                        // Complete trace
                        const endTime = performance.now();
                        trace.duration = endTime - startTime;
                        trace.result = result;
                        trace.success = true;

                        // Add result step
                        window.AevovExplainability.addTraceStep('inference', {
                            operation: 'pattern_matching',
                            output: result.matches?.[0]?.pattern?.id || 'no_match',
                            confidence: result.matches?.[0]?.similarity || 0,
                            timestamp: performance.now()
                        });

                        // Generate explanation
                        const explanation = window.AevovExplainability.explainDecision(trace);

                        // Store decision
                        window.AevovExplainability.storeDecision(trace, explanation);

                        // Attach explanation to result
                        result.explanation = explanation;
                        result.traceId = traceId;

                        // Show notification
                        ExplainabilityIntegration.showExplanationNotification(traceId);

                        return result;
                    } catch (error) {
                        trace.error = error;
                        trace.success = false;
                        window.AevovExplainability.logError(trace, error);
                        throw error;
                    }
                };
            }

            // Hook ComparatorEngine if available
            if (window.ComparatorEngine && window.ComparatorEngine.findBestMatch) {
                const original = window.ComparatorEngine.findBestMatch;

                window.ComparatorEngine.findBestMatch = function(query, patterns) {
                    // Add consensus step
                    window.AevovExplainability?.addTraceStep('consensus', {
                        operation: 'consensus_voting',
                        input: query,
                        patternsEvaluated: patterns.length,
                        timestamp: performance.now()
                    });

                    const result = original.apply(this, arguments);

                    // Record consensus votes
                    if (window.AevovExplainability?.state.currentTrace) {
                        window.AevovExplainability.state.currentTrace.consensusVotes = [{
                            decision: result.pattern?.id || 'no_match',
                            confidence: result.similarity || 0,
                            node: 'local_node',
                            timestamp: performance.now()
                        }];

                        window.AevovExplainability.state.currentTrace.patternsConsidered = patterns;
                    }

                    return result;
                };
            }
        },

        /**
         * Hook into pattern system
         */
        hookPatternSystem() {
            console.log('  🔌 Hooking pattern system...');

            // Hook pattern extraction
            if (window.extractPatternsFromModel) {
                const original = window.extractPatternsFromModel;

                window.extractPatternsFromModel = function(model) {
                    const patterns = original.apply(this, arguments);

                    // Record lineage for each pattern
                    patterns.forEach(pattern => {
                        window.AevovExplainability?.recordPatternLineage(pattern, {
                            source: 'extraction',
                            model: model.name || 'unknown',
                            method: 'direct_extraction',
                            timestamp: new Date().toISOString(),
                            confidence: pattern.confidence || 0.5,
                            metadata: {
                                bloomEngine: true,
                                extractionMethod: 'neural_substrate'
                            }
                        });
                    });

                    return patterns;
                };
            }

            // Hook advanced pattern extraction
            if (window.processRealPatterns) {
                const original = window.processRealPatterns;

                window.processRealPatterns = function(patterns) {
                    const result = original.apply(this, arguments);

                    // Record lineage
                    patterns.forEach(pattern => {
                        window.AevovExplainability?.recordPatternLineage(pattern, {
                            source: 'advanced_extraction',
                            method: 'advanced_extractor',
                            timestamp: new Date().toISOString(),
                            confidence: pattern.confidence || 0.8,
                            metadata: {
                                advanced: true
                            }
                        });
                    });

                    return result;
                };
            }
        },

        /**
         * Hook into BLOOM engine
         */
        hookBloomEngine() {
            console.log('  🔌 Hooking BLOOM engine...');

            // Hook tensor chunk processing
            if (window.loadModel) {
                const original = window.loadModel;

                window.loadModel = async function() {
                    const result = await original.apply(this, arguments);

                    // Record BLOOM engine activity
                    window.AevovExplainability?.addTraceStep('neural', {
                        operation: 'bloom_model_load',
                        output: 'model_loaded',
                        metadata: {
                            bloomEngine: true,
                            tensorChunks: result?.chunks?.length || 0
                        },
                        timestamp: performance.now()
                    });

                    return result;
                };
            }
        },

        /**
         * Hook into Pattern Sync Protocol
         */
        hookPatternSync() {
            console.log('  🔌 Hooking Pattern Sync Protocol...');

            // Hook knowledge graph operations
            if (window.updateKnowledgeGraph) {
                const original = window.updateKnowledgeGraph;

                window.updateKnowledgeGraph = function(triple) {
                    // Record symbolic reasoning
                    window.AevovExplainability?.addTraceStep('symbolic', {
                        operation: 'knowledge_graph_update',
                        rule: 'triple_addition',
                        premise: triple,
                        conclusion: 'graph_updated',
                        timestamp: performance.now()
                    });

                    return original.apply(this, arguments);
                };
            }
        },

        /**
         * Set up UI integration
         */
        setupUIIntegration() {
            console.log('  🎨 Setting up UI integration...');

            // Add explainability button to main UI
            this.addExplainabilityButton();

            // Add keyboard shortcut info
            this.addKeyboardShortcutInfo();

            // Set up automatic explanations
            this.setupAutoExplanations();
        },

        /**
         * Add explainability button
         */
        addExplainabilityButton() {
            // Find a good place to add the button
            const inferenceSection = document.getElementById('inference');
            
            if (inferenceSection) {
                const btnContainer = document.createElement('div');
                btnContainer.style.cssText = `
                    position: fixed;
                    bottom: 20px;
                    right: 20px;
                    z-index: 9999;
                `;

                btnContainer.innerHTML = `
                    <button onclick="window.AevovExplainability?.showLastExplanation()" 
                            style="padding: 15px 25px;
                                   background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%);
                                   border: none;
                                   border-radius: 50px;
                                   color: #fff;
                                   font-weight: 600;
                                   cursor: pointer;
                                   box-shadow: 0 5px 20px rgba(0, 212, 255, 0.4);
                                   transition: transform 0.2s;"
                            onmouseover="this.style.transform='translateY(-2px)'"
                            onmouseout="this.style.transform='translateY(0)'">
                        🔍 Explain Last Decision
                    </button>
                `;

                document.body.appendChild(btnContainer);
            }

            // Add explainability tab to main interface
            const tabs = document.querySelector('.tabs');
            if (tabs) {
                const explainTab = document.createElement('div');
                explainTab.className = 'tab';
                explainTab.textContent = '🔍 Explainability';
                explainTab.onclick = () => {
                    window.open('explainability_dashboard.html', '_blank');
                };
                tabs.appendChild(explainTab);
            }
        },

        /**
         * Add keyboard shortcut info
         */
        addKeyboardShortcutInfo() {
            // Add info to UI
            const header = document.querySelector('.header .subtitle');
            if (header) {
                const shortcutInfo = document.createElement('div');
                shortcutInfo.style.cssText = `
                    margin-top: 10px;
                    font-size: 12px;
                    opacity: 0.8;
                    color: #00d4ff;
                `;
                shortcutInfo.textContent = '💡 Press Ctrl+Shift+E to view explanations | Full dashboard available';
                header.appendChild(shortcutInfo);
            }
        },

        /**
         * Set up automatic explanations
         */
        setupAutoExplanations() {
            // Show brief explanation after each inference
            if (window.addEventListener) {
                document.addEventListener('aevov:inference:complete', (e) => {
                    if (e.detail?.traceId) {
                        this.showBriefExplanation(e.detail.traceId);
                    }
                });
            }
        },

        /**
         * Show explanation notification
         */
        showExplanationNotification(traceId) {
            // Create floating notification
            const notification = document.createElement('div');
            notification.style.cssText = `
                position: fixed;
                top: 20px;
                right: 20px;
                background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%);
                color: #fff;
                padding: 15px 20px;
                border-radius: 8px;
                box-shadow: 0 5px 20px rgba(0, 212, 255, 0.4);
                z-index: 10001;
                cursor: pointer;
                transition: opacity 0.3s;
            `;

            notification.innerHTML = `
                <div style="font-weight: 600; margin-bottom: 5px;">✅ Decision Explained</div>
                <div style="font-size: 13px; opacity: 0.9;">Click to view full explanation</div>
            `;

            notification.onclick = () => {
                window.AevovExplainability.showExplanation(
                    window.AevovExplainability.state.decisionHistory.find(d => d.traceId === traceId)
                );
                document.body.removeChild(notification);
            };

            document.body.appendChild(notification);

            // Auto-remove after 5 seconds
            setTimeout(() => {
                notification.style.opacity = '0';
                setTimeout(() => {
                    if (notification.parentNode) {
                        document.body.removeChild(notification);
                    }
                }, 300);
            }, 5000);
        },

        /**
         * Show brief explanation
         */
        showBriefExplanation(traceId) {
            const decision = window.AevovExplainability.state.decisionHistory.find(d => d.traceId === traceId);
            
            if (!decision) return;

            const explanation = decision.explanation;
            const naturalLang = explanation.naturalLanguage;

            // Show in results area if available
            const resultsArea = document.getElementById('queryResults') || document.getElementById('inferenceResults');
            
            if (resultsArea) {
                const explanationDiv = document.createElement('div');
                explanationDiv.style.cssText = `
                    background: rgba(0, 212, 255, 0.1);
                    border: 1px solid rgba(0, 212, 255, 0.3);
                    border-radius: 8px;
                    padding: 15px;
                    margin-top: 15px;
                `;

                explanationDiv.innerHTML = `
                    <h4 style="color: #00d4ff; margin-bottom: 10px;">💡 Explanation</h4>
                    <p style="opacity: 0.9; margin-bottom: 10px;">${naturalLang.text}</p>
                    <button onclick="window.AevovExplainability.showExplanation(window.AevovExplainability.state.decisionHistory.find(d => d.traceId === '${traceId}'))"
                            style="padding: 8px 16px;
                                   background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%);
                                   border: none;
                                   border-radius: 6px;
                                   color: #fff;
                                   font-weight: 600;
                                   cursor: pointer;">
                        View Full Explanation
                    </button>
                `;

                resultsArea.appendChild(explanationDiv);
            }
        },

        /**
         * Export current explanation
         */
        exportExplanation(format = 'json') {
            const lastDecision = window.AevovExplainability.state.decisionHistory[
                window.AevovExplainability.state.decisionHistory.length - 1
            ];

            if (!lastDecision) {
                alert('No decisions to export');
                return;
            }

            if (format === 'json') {
                window.AevovExplainability.exportExplanation(lastDecision.traceId);
            } else if (format === 'dashboard') {
                window.open('explainability_dashboard.html', '_blank');
            }
        }
    };

    // Export to window
    window.ExplainabilityIntegration = ExplainabilityIntegration;

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            ExplainabilityIntegration.init();
        });
    } else {
        ExplainabilityIntegration.init();
    }

    console.log('✅ Explainability Integration loaded');

})();

/**
 * USAGE INSTRUCTIONS:
 * 
 * 1. Add the explainability module to your HTML:
 *    <script src="aevov_explainability_module.js"></script>
 * 
 * 2. Add this integration script:
 *    <script src="explainability_integration.js"></script>
 * 
 * 3. (Optional) Open the dashboard:
 *    <script>
 *      // Add dashboard button
 *      function openExplainabilityDashboard() {
 *          window.open('explainability_dashboard.html', '_blank');
 *      }
 *    </script>
 * 
 * 4. The system will automatically:
 *    - Trace all inference decisions
 *    - Record pattern lineage
 *    - Generate explanations
 *    - Show notifications
 *    - Enable Ctrl+Shift+E shortcut
 * 
 * 5. Access explanations:
 *    - Press Ctrl+Shift+E for popup
 *    - Click "Explain Last Decision" button
 *    - Open full dashboard for detailed analysis
 * 
 * 6. Export explanations:
 *    - Click export button in popup
 *    - Use dashboard export options
 *    - Access via window.AevovExplainability.exportExplanation()
 */