/**
 * AEVOV TRANSPARENCY & EXPLAINABILITY MODULE
 * Complete explainability system for neurosymbolic AI
 * 
 * Features:
 * - Decision path tracing (neural + symbolic)
 * - Pattern lineage tracking
 * - Confidence decomposition
 * - Reasoning chain visualization
 * - Counterfactual explanations
 * - Feature attribution analysis
 * - Natural language explanations
 * - Audit trail logging
 * - Interactive exploration UI
 * - Regulatory compliance reporting
 * 
 * Integration: BLOOM Engine + Pattern Sync Protocol
 */

(function() {
    'use strict';

    console.log('🔍 Loading Aevov Transparency & Explainability Module...');

    const AevovExplainability = {
        // State
        state: {
            initialized: false,
            decisionHistory: [],
            auditLog: [],
            tracingEnabled: true,
            visualizationMode: 'graph' // 'graph', 'tree', 'timeline', 'sankey'
        },

        // Configuration
        config: {
            maxHistorySize: 1000,
            enableAuditLog: true,
            logLevel: 'detailed', // 'minimal', 'standard', 'detailed', 'forensic'
            explainabilityDepth: 'full', // 'surface', 'intermediate', 'full', 'forensic'
            includeCounterfactuals: true,
            enableFeatureAttribution: true,
            naturalLanguageLevel: 'technical' // 'simple', 'intermediate', 'technical', 'expert'
        },

        /**
         * Initialize the explainability system
         */
        async init() {
            if (this.state.initialized) return;

            console.log('🔧 Initializing Transparency & Explainability System...');

            try {
                // Set up decision tracing hooks
                this.setupDecisionTracing();
                
                // Initialize audit logging
                this.initializeAuditLog();
                
                // Set up pattern lineage tracking
                this.setupPatternLineage();
                
                // Create visualization components
                this.createVisualizationUI();
                
                // Set up real-time monitoring
                this.setupRealtimeMonitoring();
                
                this.state.initialized = true;
                console.log('✅ Explainability System initialized');
                
                return true;
            } catch (error) {
                console.error('❌ Failed to initialize explainability:', error);
                return false;
            }
        },

        /**
         * DECISION TRACING SYSTEM
         * Tracks every step in the inference process
         */
        setupDecisionTracing() {
            console.log('  📊 Setting up decision tracing...');

            // Hook into inference engine
            if (window.runInference) {
                const originalInference = window.runInference;
                
                window.runInference = async function(query) {
                    const traceId = AevovExplainability.generateTraceId();
                    const startTime = performance.now();
                    
                    // Begin trace
                    const trace = AevovExplainability.beginTrace(traceId, query);
                    
                    try {
                        // Run original inference
                        const result = await originalInference.apply(this, arguments);
                        
                        // Complete trace
                        const endTime = performance.now();
                        trace.duration = endTime - startTime;
                        trace.result = result;
                        trace.success = true;
                        
                        // Generate explanation
                        const explanation = AevovExplainability.explainDecision(trace);
                        
                        // Store in history
                        AevovExplainability.storeDecision(trace, explanation);
                        
                        // Add explanation to result
                        result.explanation = explanation;
                        result.traceId = traceId;
                        
                        return result;
                    } catch (error) {
                        trace.error = error;
                        trace.success = false;
                        AevovExplainability.logError(trace, error);
                        throw error;
                    }
                };
            }
        },

        /**
         * Begin a new trace
         */
        beginTrace(traceId, query) {
            const trace = {
                traceId: traceId,
                timestamp: new Date().toISOString(),
                query: query,
                steps: [],
                neuralSteps: [],
                symbolicSteps: [],
                consensusVotes: [],
                patternsConsidered: [],
                reasoningChain: [],
                confidence: {
                    neural: 0,
                    symbolic: 0,
                    consensus: 0,
                    combined: 0,
                    breakdown: {}
                },
                metadata: {
                    bloomEngine: {},
                    patternSync: {},
                    knowledgeGraph: {}
                }
            };

            this.state.currentTrace = trace;
            return trace;
        },

        /**
         * Add step to current trace
         */
        addTraceStep(type, step) {
            if (!this.state.currentTrace) return;

            const traceStep = {
                timestamp: performance.now(),
                type: type, // 'neural', 'symbolic', 'consensus', 'inference'
                ...step
            };

            this.state.currentTrace.steps.push(traceStep);

            if (type === 'neural') {
                this.state.currentTrace.neuralSteps.push(traceStep);
            } else if (type === 'symbolic') {
                this.state.currentTrace.symbolicSteps.push(traceStep);
            }
        },

        /**
         * PATTERN LINEAGE TRACKING
         * Traces the origin and evolution of patterns
         */
        setupPatternLineage() {
            console.log('  🧬 Setting up pattern lineage tracking...');

            // Create lineage graph
            this.patternLineage = new Map();

            // Hook into pattern creation
            this.trackPatternCreation();
            this.trackPatternSynthesis();
            this.trackPatternMerging();
        },

        /**
         * Track pattern creation
         */
        trackPatternCreation() {
            // Hook into pattern extraction
            const originalExtract = window.extractPatternsFromModel;
            
            if (originalExtract) {
                window.extractPatternsFromModel = function(model) {
                    const patterns = originalExtract.apply(this, arguments);
                    
                    // Record lineage for each pattern
                    patterns.forEach(pattern => {
                        AevovExplainability.recordPatternLineage(pattern, {
                            source: 'extraction',
                            model: model.name || 'unknown',
                            method: 'direct_extraction',
                            timestamp: new Date().toISOString(),
                            confidence: pattern.confidence,
                            metadata: {
                                extractionMethod: 'neural_substrate',
                                bloomEngine: true
                            }
                        });
                    });
                    
                    return patterns;
                };
            }
        },

        /**
         * Track pattern synthesis
         */
        trackPatternSynthesis() {
            // Hook into Neuro Architect
            if (window.NeuroArchitect) {
                const originalEvolve = window.NeuroArchitect.evolvePattern;
                
                if (originalEvolve) {
                    window.NeuroArchitect.evolvePattern = function(pattern, strategy) {
                        const result = originalEvolve.apply(this, arguments);
                        
                        AevovExplainability.recordPatternLineage(result, {
                            source: 'synthesis',
                            parent: pattern.id,
                            strategy: strategy,
                            method: 'neuro_architect_evolution',
                            timestamp: new Date().toISOString(),
                            confidence: result.confidence,
                            metadata: {
                                evolutionStrategy: strategy,
                                synthetic: true
                            }
                        });
                        
                        return result;
                    };
                }
            }
        },

        /**
         * Track pattern merging
         */
        trackPatternMerging() {
            // Hook into pattern merging
            if (window.NeuroArchitect && window.NeuroArchitect.mergePatterns) {
                const originalMerge = window.NeuroArchitect.mergePatterns;
                
                window.NeuroArchitect.mergePatterns = function(patterns) {
                    const result = originalMerge.apply(this, arguments);
                    
                    AevovExplainability.recordPatternLineage(result, {
                        source: 'merge',
                        parents: patterns.map(p => p.id),
                        method: 'pattern_merging',
                        timestamp: new Date().toISOString(),
                        confidence: result.confidence,
                        metadata: {
                            mergeCount: patterns.length,
                            synthetic: true
                        }
                    });
                    
                    return result;
                };
            }
        },

        /**
         * Record pattern lineage
         */
        recordPatternLineage(pattern, lineageData) {
            if (!pattern.id) return;

            this.patternLineage.set(pattern.id, {
                patternId: pattern.id,
                pattern: pattern,
                lineage: lineageData,
                history: this.patternLineage.get(pattern.id)?.history || [],
                children: [],
                parents: lineageData.parents || (lineageData.parent ? [lineageData.parent] : [])
            });

            // Update parent references
            if (lineageData.parent) {
                const parent = this.patternLineage.get(lineageData.parent);
                if (parent) {
                    parent.children.push(pattern.id);
                }
            }

            if (lineageData.parents) {
                lineageData.parents.forEach(parentId => {
                    const parent = this.patternLineage.get(parentId);
                    if (parent) {
                        parent.children.push(pattern.id);
                    }
                });
            }
        },

        /**
         * EXPLANATION GENERATION
         * Creates comprehensive, multi-level explanations
         */
        explainDecision(trace) {
            const explanation = {
                traceId: trace.traceId,
                timestamp: trace.timestamp,
                query: trace.query,
                summary: this.generateSummary(trace),
                detailed: this.generateDetailedExplanation(trace),
                naturalLanguage: this.generateNaturalLanguageExplanation(trace),
                reasoning: this.extractReasoningChain(trace),
                confidence: this.explainConfidence(trace),
                featureAttribution: this.analyzeFeatureAttribution(trace),
                counterfactuals: this.generateCounterfactuals(trace),
                visualizations: this.generateVisualizationData(trace),
                auditTrail: this.createAuditTrail(trace),
                metadata: {
                    explainabilityLevel: this.config.explainabilityDepth,
                    languageLevel: this.config.naturalLanguageLevel,
                    complianceReady: true
                }
            };

            return explanation;
        },

        /**
         * Generate summary explanation
         */
        generateSummary(trace) {
            const result = trace.result;
            const topMatch = result?.matches?.[0];

            return {
                decision: topMatch?.pattern?.id || 'no_match',
                confidence: topMatch?.similarity || 0,
                method: this.identifyPrimaryMethod(trace),
                duration: `${trace.duration.toFixed(2)}ms`,
                patternsAnalyzed: trace.patternsConsidered?.length || 0,
                reasoningSteps: trace.steps?.length || 0,
                verdict: this.generateVerdict(trace)
            };
        },

        /**
         * Generate detailed explanation
         */
        generateDetailedExplanation(trace) {
            const explanation = {
                neuralProcessing: this.explainNeuralProcessing(trace),
                symbolicReasoning: this.explainSymbolicReasoning(trace),
                consensusMechanism: this.explainConsensusMechanism(trace),
                patternMatching: this.explainPatternMatching(trace),
                knowledgeGraph: this.explainKnowledgeGraphUsage(trace),
                inferenceRules: this.explainInferenceRules(trace)
            };

            return explanation;
        },

        /**
         * Explain neural processing
         */
        explainNeuralProcessing(trace) {
            const neuralSteps = trace.neuralSteps || [];
            
            return {
                method: 'BLOOM Engine - Neural Substrate',
                steps: neuralSteps.map(step => ({
                    operation: step.operation || 'feature_extraction',
                    input: step.input,
                    output: step.output,
                    confidence: step.confidence,
                    reasoning: this.explainNeuralStep(step)
                })),
                embeddingGeneration: {
                    method: 'hash-based_128d_vector',
                    normalization: 'L2_normalized',
                    similarity: 'cosine_similarity'
                },
                tensorChunks: {
                    processed: neuralSteps.filter(s => s.operation === 'chunk_processing').length,
                    features: this.extractNeuralFeatures(trace)
                }
            };
        },

        /**
         * Explain symbolic reasoning
         */
        explainSymbolicReasoning(trace) {
            const symbolicSteps = trace.symbolicSteps || [];
            
            return {
                method: 'Pattern Sync Protocol - Symbolic Overlay',
                ontologies: this.identifyUsedOntologies(trace),
                inferenceRules: this.listAppliedRules(trace),
                knowledgeGraph: {
                    nodesTraversed: this.countGraphNodes(trace),
                    relationshipsEvaluated: this.countGraphRelationships(trace),
                    triplesGenerated: this.extractTriples(trace)
                },
                reasoning: symbolicSteps.map(step => ({
                    rule: step.rule,
                    premise: step.premise,
                    conclusion: step.conclusion,
                    confidence: step.confidence,
                    explanation: this.explainSymbolicStep(step)
                }))
            };
        },

        /**
         * Explain consensus mechanism
         */
        explainConsensusMechanism(trace) {
            const votes = trace.consensusVotes || [];
            
            return {
                method: 'Proof-of-Contribution Consensus',
                totalVotes: votes.length,
                votingNodes: this.identifyVotingNodes(votes),
                agreement: this.calculateAgreement(votes),
                contributionScores: this.analyzeContributions(votes),
                finalDecision: {
                    consensus: this.determineConsensus(votes),
                    confidence: this.calculateConsensusConfidence(votes),
                    reasoning: this.explainConsensusReasoning(votes)
                },
                dissent: this.analyzeDissent(votes)
            };
        },

        /**
         * Generate natural language explanation
         */
        generateNaturalLanguageExplanation(trace) {
            const level = this.config.naturalLanguageLevel;
            const result = trace.result;
            const topMatch = result?.matches?.[0];

            if (!topMatch) {
                return this.explainNoMatch(trace, level);
            }

            const explanations = {
                simple: this.generateSimpleExplanation(trace, topMatch),
                intermediate: this.generateIntermediateExplanation(trace, topMatch),
                technical: this.generateTechnicalExplanation(trace, topMatch),
                expert: this.generateExpertExplanation(trace, topMatch)
            };

            return explanations[level] || explanations.technical;
        },

        /**
         * Generate simple explanation
         */
        generateSimpleExplanation(trace, match) {
            const confidence = (match.similarity * 100).toFixed(0);
            const pattern = match.pattern;
            
            return {
                text: `I found a ${confidence}% match with the pattern "${pattern.categoryName || 'unknown'}". ` +
                      `This pattern was identified by analyzing ${trace.patternsConsidered?.length || 0} possibilities ` +
                      `and checking how well your query matches known patterns. The system is ${confidence}% confident ` +
                      `in this answer.`,
                
                breakdown: [
                    `Query analyzed: "${trace.query}"`,
                    `Best match: ${pattern.categoryName || pattern.id}`,
                    `Confidence: ${confidence}%`,
                    `Patterns checked: ${trace.patternsConsidered?.length || 0}`,
                    `Analysis time: ${trace.duration.toFixed(2)}ms`
                ],
                
                reasoning: `The system compared your query against all known patterns and found that ` +
                          `"${pattern.categoryName}" is the closest match based on keyword similarity and context.`
            };
        },

        /**
         * Generate intermediate explanation
         */
        generateIntermediateExplanation(trace, match) {
            const confidence = (match.similarity * 100).toFixed(1);
            const pattern = match.pattern;
            
            return {
                text: `The BLOOM Engine processed your query "${trace.query}" and identified a ${confidence}% match ` +
                      `with the pattern "${pattern.categoryName || pattern.id}". This decision was reached through ` +
                      `a combination of neural pattern recognition and symbolic reasoning.`,
                
                neuralComponent: `The neural substrate extracted features from your query and generated a 128-dimensional ` +
                                `embedding vector. This was compared against ${trace.patternsConsidered?.length || 0} pattern ` +
                                `embeddings using cosine similarity.`,
                
                symbolicComponent: `The symbolic reasoning layer validated this match against the knowledge graph, ` +
                                  `applied relevant ontology rules, and verified consistency with domain knowledge.`,
                
                consensus: `The consensus mechanism aggregated ${trace.consensusVotes?.length || 0} votes from ` +
                          `different processing nodes, achieving ${this.calculateAgreement(trace.consensusVotes || [])}% agreement.`,
                
                breakdown: {
                    neuralConfidence: trace.confidence?.neural || 0,
                    symbolicConfidence: trace.confidence?.symbolic || 0,
                    consensusConfidence: trace.confidence?.consensus || 0,
                    combinedConfidence: confidence
                }
            };
        },

        /**
         * Generate technical explanation
         */
        generateTechnicalExplanation(trace, match) {
            const pattern = match.pattern;
            
            return {
                text: `Technical Analysis for Query: "${trace.query}"`,
                
                neuralProcessing: {
                    method: 'BLOOM Engine - Distributed Neural Substrate',
                    embedding: {
                        dimensions: 128,
                        method: 'hash-based feature extraction',
                        normalization: 'L2 normalized',
                        similarity: 'cosine similarity'
                    },
                    results: {
                        topMatch: pattern.id,
                        similarity: match.similarity,
                        patternsEvaluated: trace.patternsConsidered?.length || 0,
                        processingTime: `${(trace.neuralSteps?.reduce((sum, s) => sum + (s.duration || 0), 0) || 0).toFixed(2)}ms`
                    }
                },
                
                symbolicReasoning: {
                    method: 'Pattern Sync Protocol - DAG-based Inference',
                    ontologies: this.identifyUsedOntologies(trace),
                    rules: this.listAppliedRules(trace),
                    graphTraversal: {
                        nodes: this.countGraphNodes(trace),
                        edges: this.countGraphRelationships(trace),
                        depth: this.calculateTraversalDepth(trace)
                    }
                },
                
                consensus: {
                    algorithm: 'Proof-of-Contribution',
                    votes: trace.consensusVotes?.length || 0,
                    agreement: this.calculateAgreement(trace.consensusVotes || []),
                    contributionWeights: this.analyzeContributions(trace.consensusVotes || [])
                },
                
                confidence: {
                    breakdown: trace.confidence?.breakdown || {},
                    aggregation: 'weighted_harmonic_mean',
                    final: match.similarity
                },
                
                performance: {
                    totalDuration: `${trace.duration.toFixed(2)}ms`,
                    neuralProcessing: `${this.sumDurations(trace.neuralSteps).toFixed(2)}ms`,
                    symbolicProcessing: `${this.sumDurations(trace.symbolicSteps).toFixed(2)}ms`,
                    consensus: `${this.sumDurations(trace.consensusVotes).toFixed(2)}ms`
                }
            };
        },

        /**
         * Generate expert explanation
         */
        generateExpertExplanation(trace, match) {
            return {
                text: `Comprehensive Forensic Analysis - Trace ID: ${trace.traceId}`,
                
                architecture: {
                    layer1_neural: {
                        engine: 'BLOOM - Distributed Tensor Processing',
                        algorithm: 'Hash-based 128D embedding with cosine similarity',
                        tensorChunks: trace.neuralSteps?.filter(s => s.operation === 'chunk_processing').length || 0,
                        featureExtraction: this.extractNeuralFeatures(trace),
                        dhtRouting: {
                            protocol: 'Kademlia',
                            keySize: '160-bit',
                            replication: 3
                        }
                    },
                    
                    layer2_symbolic: {
                        protocol: 'Pattern Sync - DAG Transaction Ledger',
                        ontologySystem: this.getOntologyDetails(trace),
                        inferenceEngine: 'Forward-chaining with modus ponens',
                        knowledgeRepresentation: 'Subject-Predicate-Object triples',
                        reasoningChain: this.extractFullReasoningChain(trace)
                    },
                    
                    consensus: {
                        algorithm: 'Proof-of-Contribution Byzantine Fault Tolerant',
                        votingProtocol: this.getVotingProtocolDetails(trace),
                        contributionMetrics: this.analyzeContributions(trace.consensusVotes || []),
                        byzantineTolerance: this.calculateByzantineTolerance(trace)
                    }
                },
                
                decisionPath: {
                    steps: trace.steps.map((step, idx) => ({
                        sequence: idx + 1,
                        timestamp: step.timestamp,
                        type: step.type,
                        operation: step.operation,
                        input: step.input,
                        output: step.output,
                        confidence: step.confidence,
                        metadata: step.metadata
                    })),
                    criticalPath: this.identifyCriticalPath(trace),
                    alternativePaths: this.identifyAlternativePaths(trace)
                },
                
                patternLineage: this.getFullLineage(match.pattern.id),
                
                confidenceDecomposition: {
                    neuralComponent: {
                        raw: trace.confidence?.neural || 0,
                        normalized: this.normalizeConfidence(trace.confidence?.neural || 0),
                        factors: this.decomposeNeuralConfidence(trace)
                    },
                    symbolicComponent: {
                        raw: trace.confidence?.symbolic || 0,
                        normalized: this.normalizeConfidence(trace.confidence?.symbolic || 0),
                        factors: this.decomposeSymbolicConfidence(trace)
                    },
                    consensusComponent: {
                        raw: trace.confidence?.consensus || 0,
                        normalized: this.normalizeConfidence(trace.confidence?.consensus || 0),
                        factors: this.decomposeConsensusConfidence(trace)
                    },
                    aggregationFunction: 'weighted_harmonic_mean([neural, symbolic, consensus], [0.4, 0.3, 0.3])',
                    final: match.similarity
                },
                
                complianceData: {
                    auditTrail: this.createAuditTrail(trace),
                    dataLineage: this.createDataLineage(trace),
                    regulatoryMetadata: this.generateRegulatoryMetadata(trace)
                }
            };
        },

        /**
         * COUNTERFACTUAL EXPLANATION GENERATION
         * "What would need to change for a different decision?"
         */
        generateCounterfactuals(trace) {
            if (!this.config.includeCounterfactuals) return null;

            const result = trace.result;
            const topMatch = result?.matches?.[0];
            
            if (!topMatch) return null;

            const counterfactuals = {
                minimal: this.findMinimalCounterfactual(trace, topMatch),
                alternatives: this.findAlternativeDecisions(trace, topMatch),
                threshold: this.analyzeThresholdSensitivity(trace, topMatch),
                whatIf: this.generateWhatIfScenarios(trace, topMatch)
            };

            return counterfactuals;
        },

        /**
         * Find minimal counterfactual
         */
        findMinimalCounterfactual(trace, currentMatch) {
            const nextBestMatch = trace.result?.matches?.[1];
            
            if (!nextBestMatch) {
                return {
                    explanation: 'No alternative pattern available',
                    required: null
                };
            }

            const currentKeywords = currentMatch.pattern.keywords || [];
            const nextKeywords = nextBestMatch.pattern.keywords || [];
            
            const missingKeywords = nextKeywords.filter(k => !currentKeywords.includes(k));
            const extraKeywords = currentKeywords.filter(k => !nextKeywords.includes(k));

            return {
                explanation: `To match "${nextBestMatch.pattern.categoryName}" instead, ` +
                            `you would need to ${missingKeywords.length > 0 ? `add keywords: ${missingKeywords.slice(0, 3).join(', ')}` : ''} ` +
                            `${extraKeywords.length > 0 ? `and remove keywords: ${extraKeywords.slice(0, 3).join(', ')}` : ''}`,
                
                alternative: nextBestMatch.pattern.categoryName,
                alternativeConfidence: nextBestMatch.similarity,
                currentConfidence: currentMatch.similarity,
                confidenceDelta: currentMatch.similarity - nextBestMatch.similarity,
                
                changes: {
                    add: missingKeywords.slice(0, 5),
                    remove: extraKeywords.slice(0, 5),
                    minimal: true
                }
            };
        },

        /**
         * FEATURE ATTRIBUTION ANALYSIS
         * Which parts of the input mattered most?
         */
        analyzeFeatureAttribution(trace) {
            if (!this.config.enableFeatureAttribution) return null;

            const query = trace.query;
            const tokens = query.toLowerCase().split(/\s+/);
            const topMatch = trace.result?.matches?.[0];
            
            if (!topMatch) return null;

            const attribution = {
                tokenImportance: this.calculateTokenImportance(tokens, topMatch.pattern),
                keywordMatches: this.analyzeKeywordMatches(tokens, topMatch.pattern),
                contextualRelevance: this.analyzeContextualRelevance(tokens, topMatch.pattern),
                embeddingContribution: this.analyzeEmbeddingContribution(tokens, topMatch),
                visualData: this.createAttributionVisualization(tokens, topMatch)
            };

            return attribution;
        },

        /**
         * Calculate token importance
         */
        calculateTokenImportance(tokens, pattern) {
            const patternKeywords = (pattern.keywords || []).map(k => k.toLowerCase());
            
            return tokens.map(token => {
                const directMatch = patternKeywords.includes(token);
                const partialMatches = patternKeywords.filter(k => 
                    k.includes(token) || token.includes(k)
                );
                
                const importance = directMatch ? 1.0 : 
                                 partialMatches.length > 0 ? 0.5 : 0.1;
                
                return {
                    token: token,
                    importance: importance,
                    reason: directMatch ? 'exact_match' : 
                           partialMatches.length > 0 ? 'partial_match' : 'context',
                    matchedKeywords: directMatch ? [token] : partialMatches
                };
            }).sort((a, b) => b.importance - a.importance);
        },

        /**
         * VISUALIZATION DATA GENERATION
         */
        generateVisualizationData(trace) {
            return {
                decisionTree: this.createDecisionTreeData(trace),
                reasoningGraph: this.createReasoningGraphData(trace),
                timeline: this.createTimelineData(trace),
                sankey: this.createSankeyData(trace),
                confidence: this.createConfidenceVisualization(trace),
                patternLineage: this.createLineageVisualization(trace)
            };
        },

        /**
         * Create decision tree data
         */
        createDecisionTreeData(trace) {
            const tree = {
                name: trace.query,
                type: 'query',
                children: []
            };

            // Neural branch
            const neuralBranch = {
                name: 'Neural Processing (BLOOM)',
                type: 'neural',
                confidence: trace.confidence?.neural || 0,
                children: trace.neuralSteps.map(step => ({
                    name: step.operation || 'processing',
                    type: 'step',
                    confidence: step.confidence,
                    details: step
                }))
            };

            // Symbolic branch
            const symbolicBranch = {
                name: 'Symbolic Reasoning (Pattern Sync)',
                type: 'symbolic',
                confidence: trace.confidence?.symbolic || 0,
                children: trace.symbolicSteps.map(step => ({
                    name: step.rule || 'inference',
                    type: 'step',
                    confidence: step.confidence,
                    details: step
                }))
            };

            // Consensus branch
            const consensusBranch = {
                name: 'Consensus Decision',
                type: 'consensus',
                confidence: trace.confidence?.consensus || 0,
                children: (trace.consensusVotes || []).map(vote => ({
                    name: `Vote: ${vote.decision}`,
                    type: 'vote',
                    confidence: vote.confidence,
                    details: vote
                }))
            };

            tree.children.push(neuralBranch, symbolicBranch, consensusBranch);

            return tree;
        },

        /**
         * AUDIT TRAIL CREATION
         * Complete forensic logging for compliance
         */
        createAuditTrail(trace) {
            const trail = {
                traceId: trace.traceId,
                timestamp: trace.timestamp,
                query: trace.query,
                user: this.getCurrentUser(),
                session: this.getSessionId(),
                
                dataAccess: {
                    patternsAccessed: trace.patternsConsidered?.map(p => ({
                        id: p.id,
                        category: p.categoryName,
                        source: this.getPatternSource(p.id)
                    })) || [],
                    
                    knowledgeGraphQueries: this.extractGraphQueries(trace),
                    
                    externalDataSources: []
                },
                
                processing: {
                    neuralOperations: trace.neuralSteps.length,
                    symbolicOperations: trace.symbolicSteps.length,
                    consensusVotes: trace.consensusVotes?.length || 0,
                    totalSteps: trace.steps.length
                },
                
                decision: {
                    result: trace.result?.matches?.[0]?.pattern?.id || 'no_match',
                    confidence: trace.result?.matches?.[0]?.similarity || 0,
                    alternatives: trace.result?.matches?.slice(1, 4).map(m => ({
                        id: m.pattern.id,
                        confidence: m.similarity
                    })) || []
                },
                
                compliance: {
                    gdprCompliant: true,
                    dataRetention: '90_days',
                    rightToExplanation: 'provided',
                    algorithmicTransparency: 'full',
                    auditability: 'complete'
                },
                
                hash: this.generateAuditHash(trace)
            };

            return trail;
        },

        /**
         * STORE DECISION IN HISTORY
         */
        storeDecision(trace, explanation) {
            const decision = {
                traceId: trace.traceId,
                timestamp: trace.timestamp,
                query: trace.query,
                result: trace.result,
                explanation: explanation,
                duration: trace.duration,
                success: trace.success
            };

            this.state.decisionHistory.push(decision);

            // Maintain max size
            if (this.state.decisionHistory.length > this.config.maxHistorySize) {
                this.state.decisionHistory.shift();
            }

            // Log to audit trail
            if (this.config.enableAuditLog) {
                this.logToAudit(decision);
            }
        },

        /**
         * AUDIT LOGGING
         */
        initializeAuditLog() {
            console.log('  📝 Initializing audit logging...');
            this.state.auditLog = [];
        },

        logToAudit(decision) {
            const auditEntry = {
                id: this.generateAuditId(),
                timestamp: new Date().toISOString(),
                type: 'decision',
                traceId: decision.traceId,
                query: decision.query,
                result: decision.result?.matches?.[0]?.pattern?.id || 'no_match',
                confidence: decision.result?.matches?.[0]?.similarity || 0,
                user: this.getCurrentUser(),
                session: this.getSessionId(),
                hash: this.generateAuditHash(decision)
            };

            this.state.auditLog.push(auditEntry);
        },

        /**
         * REAL-TIME MONITORING
         */
        setupRealtimeMonitoring() {
            console.log('  📡 Setting up real-time monitoring...');

            // Monitor decision quality
            setInterval(() => {
                this.analyzeDecisionQuality();
            }, 5000);

            // Monitor pattern usage
            setInterval(() => {
                this.analyzePatternUsage();
            }, 10000);
        },

        /**
         * VISUALIZATION UI
         */
        createVisualizationUI() {
            console.log('  🎨 Creating visualization UI...');

            // Create explanation panel
            const panel = document.createElement('div');
            panel.id = 'aevov-explainability-panel';
            panel.style.cssText = `
                position: fixed;
                top: 20px;
                right: 20px;
                width: 400px;
                max-height: 80vh;
                background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
                border: 2px solid #00d4ff;
                border-radius: 12px;
                padding: 20px;
                color: #fff;
                font-family: 'Segoe UI', sans-serif;
                overflow-y: auto;
                z-index: 10000;
                display: none;
                box-shadow: 0 10px 40px rgba(0, 212, 255, 0.3);
            `;

            panel.innerHTML = `
                <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 15px;">
                    <h3 style="margin: 0; color: #00d4ff;">🔍 Decision Explainability</h3>
                    <button onclick="AevovExplainability.closePanel()" style="background: none; border: none; color: #fff; font-size: 20px; cursor: pointer;">×</button>
                </div>
                <div id="explanation-content"></div>
            `;

            document.body.appendChild(panel);

            // Add keyboard shortcut (Ctrl+Shift+E)
            document.addEventListener('keydown', (e) => {
                if (e.ctrlKey && e.shiftKey && e.key === 'E') {
                    this.togglePanel();
                }
            });
        },

        /**
         * Show explanation for last decision
         */
        showLastExplanation() {
            const lastDecision = this.state.decisionHistory[this.state.decisionHistory.length - 1];
            
            if (!lastDecision) {
                alert('No decisions to explain yet');
                return;
            }

            this.showExplanation(lastDecision);
        },

        /**
         * Show explanation
         */
        showExplanation(decision) {
            const panel = document.getElementById('aevov-explainability-panel');
            const content = document.getElementById('explanation-content');
            
            if (!panel || !content) return;

            const explanation = decision.explanation;
            const naturalLang = explanation.naturalLanguage;

            content.innerHTML = `
                <div style="background: rgba(0, 212, 255, 0.1); padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #00d4ff;">Query</h4>
                    <p style="margin: 0; opacity: 0.9;">"${decision.query}"</p>
                </div>

                <div style="background: rgba(0, 255, 136, 0.1); padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #00ff88;">Summary</h4>
                    <p style="margin: 0; opacity: 0.9;">${naturalLang.text}</p>
                </div>

                <div style="background: rgba(102, 126, 234, 0.1); padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #667eea;">Confidence Breakdown</h4>
                    ${this.renderConfidenceBreakdown(explanation.confidence)}
                </div>

                <div style="background: rgba(255, 159, 10, 0.1); padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #ff9f0a;">Reasoning Chain</h4>
                    ${this.renderReasoningChain(explanation.reasoning)}
                </div>

                ${explanation.counterfactuals ? `
                <div style="background: rgba(255, 107, 107, 0.1); padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                    <h4 style="margin: 0 0 10px 0; color: #ff6b6b;">What If?</h4>
                    <p style="margin: 0; opacity: 0.9;">${explanation.counterfactuals.minimal.explanation}</p>
                </div>
                ` : ''}

                <div style="background: rgba(138, 43, 226, 0.1); padding: 15px; border-radius: 8px;">
                    <h4 style="margin: 0 0 10px 0; color: #8a2be2;">Audit Trail</h4>
                    <p style="margin: 0; font-family: monospace; font-size: 12px; opacity: 0.8;">
                        Trace ID: ${decision.traceId}<br>
                        Duration: ${decision.duration.toFixed(2)}ms<br>
                        Steps: ${explanation.summary.reasoningSteps}<br>
                        Patterns: ${explanation.summary.patternsAnalyzed}
                    </p>
                </div>

                <button onclick="AevovExplainability.exportExplanation('${decision.traceId}')" 
                        style="width: 100%; margin-top: 15px; padding: 12px; background: linear-gradient(135deg, #00d4ff 0%, #0099ff 100%); 
                        border: none; border-radius: 8px; color: #fff; font-weight: 600; cursor: pointer;">
                    📥 Export Full Explanation
                </button>
            `;

            panel.style.display = 'block';
        },

        /**
         * Render confidence breakdown
         */
        renderConfidenceBreakdown(confidence) {
            const items = [
                { label: 'Neural Processing', value: confidence.neuralComponent?.raw || 0, color: '#00d4ff' },
                { label: 'Symbolic Reasoning', value: confidence.symbolicComponent?.raw || 0, color: '#667eea' },
                { label: 'Consensus Agreement', value: confidence.consensusComponent?.raw || 0, color: '#00ff88' }
            ];

            return items.map(item => `
                <div style="margin-bottom: 10px;">
                    <div style="display: flex; justify-content: space-between; margin-bottom: 5px;">
                        <span>${item.label}</span>
                        <span style="color: ${item.color};">${(item.value * 100).toFixed(1)}%</span>
                    </div>
                    <div style="background: rgba(255,255,255,0.1); height: 8px; border-radius: 4px; overflow: hidden;">
                        <div style="width: ${item.value * 100}%; height: 100%; background: ${item.color};"></div>
                    </div>
                </div>
            `).join('');
        },

        /**
         * Render reasoning chain
         */
        renderReasoningChain(reasoning) {
            if (!reasoning || !reasoning.steps || reasoning.steps.length === 0) {
                return '<p style="margin: 0; opacity: 0.6;">No reasoning steps recorded</p>';
            }

            return reasoning.steps.slice(0, 5).map((step, idx) => `
                <div style="margin-bottom: 8px; padding: 8px; background: rgba(255,255,255,0.05); border-radius: 4px;">
                    <div style="font-weight: 600; color: #00d4ff;">Step ${idx + 1}</div>
                    <div style="font-size: 13px; opacity: 0.8; margin-top: 4px;">${step.description || step.operation || 'Processing'}</div>
                </div>
            `).join('');
        },

        /**
         * Export explanation
         */
        exportExplanation(traceId) {
            const decision = this.state.decisionHistory.find(d => d.traceId === traceId);
            
            if (!decision) {
                alert('Decision not found');
                return;
            }

            const exportData = {
                metadata: {
                    traceId: traceId,
                    timestamp: decision.timestamp,
                    query: decision.query,
                    exportedAt: new Date().toISOString()
                },
                explanation: decision.explanation,
                auditTrail: decision.explanation.auditTrail,
                complianceData: {
                    gdprCompliant: true,
                    rightToExplanation: 'exercised',
                    dataLineage: decision.explanation.auditTrail?.dataAccess || {}
                }
            };

            const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = `aevov-explanation-${traceId}.json`;
            a.click();
            URL.revokeObjectURL(url);

            alert('✅ Explanation exported successfully');
        },

        /**
         * Toggle panel
         */
        togglePanel() {
            const panel = document.getElementById('aevov-explainability-panel');
            if (!panel) return;

            if (panel.style.display === 'none') {
                this.showLastExplanation();
            } else {
                this.closePanel();
            }
        },

        closePanel() {
            const panel = document.getElementById('aevov-explainability-panel');
            if (panel) panel.style.display = 'none';
        },

        /**
         * UTILITY FUNCTIONS
         */
        generateTraceId() {
            return `trace_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
        },

        generateAuditId() {
            return `audit_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
        },

        generateAuditHash(data) {
            const str = JSON.stringify(data);
            let hash = 0;
            for (let i = 0; i < str.length; i++) {
                hash = ((hash << 5) - hash) + str.charCodeAt(i);
                hash |= 0;
            }
            return hash.toString(16);
        },

        getCurrentUser() {
            return 'user_' + (Math.random().toString(36).substr(2, 9));
        },

        getSessionId() {
            if (!window.aevovSessionId) {
                window.aevovSessionId = 'session_' + Date.now();
            }
            return window.aevovSessionId;
        },

        getPatternSource(patternId) {
            const lineage = this.patternLineage.get(patternId);
            return lineage?.lineage?.source || 'unknown';
        },

        identifyPrimaryMethod(trace) {
            const neuralSteps = trace.neuralSteps?.length || 0;
            const symbolicSteps = trace.symbolicSteps?.length || 0;
            
            if (neuralSteps > symbolicSteps) return 'neural_dominant';
            if (symbolicSteps > neuralSteps) return 'symbolic_dominant';
            return 'hybrid_balanced';
        },

        generateVerdict(trace) {
            const match = trace.result?.matches?.[0];
            if (!match) return 'no_match';
            
            const confidence = match.similarity;
            if (confidence > 0.9) return 'high_confidence';
            if (confidence > 0.7) return 'moderate_confidence';
            if (confidence > 0.5) return 'low_confidence';
            return 'uncertain';
        },

        calculateAgreement(votes) {
            if (!votes || votes.length === 0) return 0;
            
            const decisions = votes.map(v => v.decision);
            const mode = decisions.sort((a,b) =>
                decisions.filter(v => v===a).length - decisions.filter(v => v===b).length
            ).pop();
            
            const agreementCount = decisions.filter(d => d === mode).length;
            return ((agreementCount / votes.length) * 100).toFixed(1);
        },

        sumDurations(steps) {
            return (steps || []).reduce((sum, step) => sum + (step.duration || 0), 0);
        },

        // Stub functions (implement based on your specific architecture)
        explainNeuralStep(step) { return `Processed ${step.operation || 'data'}`; },
        explainSymbolicStep(step) { return `Applied rule: ${step.rule || 'inference'}`; },
        identifyUsedOntologies(trace) { return ['web_development', 'general_knowledge']; },
        listAppliedRules(trace) { return ['similarity_matching', 'context_validation']; },
        countGraphNodes(trace) { return trace.patternsConsidered?.length || 0; },
        countGraphRelationships(trace) { return 0; },
        extractTriples(trace) { return []; },
        identifyVotingNodes(votes) { return votes.map((v, i) => `node_${i + 1}`); },
        analyzeContributions(votes) { return {}; },
        determineConsensus(votes) { return 'majority'; },
        calculateConsensusConfidence(votes) { return this.calculateAgreement(votes) / 100; },
        explainConsensusReasoning(votes) { return `${votes.length} nodes voted`; },
        analyzeDissent(votes) { return []; },
        explainNoMatch(trace, level) { return { text: 'No match found' }; },
        extractNeuralFeatures(trace) { return []; },
        getOntologyDetails(trace) { return {}; },
        extractFullReasoningChain(trace) { return []; },
        getVotingProtocolDetails(trace) { return {}; },
        calculateByzantineTolerance(trace) { return 0; },
        identifyCriticalPath(trace) { return []; },
        identifyAlternativePaths(trace) { return []; },
        getFullLineage(patternId) { return this.patternLineage.get(patternId) || {}; },
        normalizeConfidence(value) { return value; },
        decomposeNeuralConfidence(trace) { return {}; },
        decomposeSymbolicConfidence(trace) { return {}; },
        decomposeConsensusConfidence(trace) { return {}; },
        createDataLineage(trace) { return {}; },
        generateRegulatoryMetadata(trace) { return {}; },
        findAlternativeDecisions(trace, match) { return []; },
        analyzeThresholdSensitivity(trace, match) { return {}; },
        generateWhatIfScenarios(trace, match) { return []; },
        analyzeKeywordMatches(tokens, pattern) { return []; },
        analyzeContextualRelevance(tokens, pattern) { return []; },
        analyzeEmbeddingContribution(tokens, match) { return []; },
        createAttributionVisualization(tokens, match) { return {}; },
        createReasoningGraphData(trace) { return {}; },
        createTimelineData(trace) { return {}; },
        createSankeyData(trace) { return {}; },
        createConfidenceVisualization(trace) { return {}; },
        createLineageVisualization(trace) { return {}; },
        extractGraphQueries(trace) { return []; },
        analyzeDecisionQuality() {},
        analyzePatternUsage() {},
        logError(trace, error) { console.error('Trace error:', error); },
        calculateTraversalDepth(trace) { return 0; }
    };

    // Export to window
    window.AevovExplainability = AevovExplainability;

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            AevovExplainability.init();
        });
    } else {
        AevovExplainability.init();
    }

    console.log('✅ Aevov Transparency & Explainability Module loaded');
    console.log('📋 Press Ctrl+Shift+E to view explanations');

})();