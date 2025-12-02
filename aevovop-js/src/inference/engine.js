import crypto from 'crypto';

/**
 * AI Inference engine
 */
export class InferenceEngine {
  /**
   * @param {import('pocketbase').default} pb - PocketBase instance
   */
  constructor(pb) {
    this.pb = pb;
    this.modelCache = new Map();
  }

  /**
   * Execute inference
   * @param {import('../types.js').InferenceRequest} request
   * @returns {Promise<import('../types.js').InferenceResponse>}
   */
  async execute(request) {
    const startTime = Date.now();
    const { model_id, query, context = {}, max_tokens = 1000 } = request;

    // Load model
    const model = await this.loadModel(model_id);

    // Match patterns
    const matches = await this.matchPatterns(query, model);

    // Generate response
    const { response, reasoning } = await this.generateResponse(
      matches,
      query,
      context
    );

    // Calculate confidence
    const confidence = this.calculateConfidence(matches);

    // Generate session ID
    const sessionId = this.generateSessionID(query);

    const executionTime = Date.now() - startTime;

    const result = {
      session_id: sessionId,
      query,
      response,
      matched_patterns: matches.map(m => m.pattern_id),
      confidence,
      execution_time_ms: executionTime,
      reasoning_trace: reasoning
    };

    // Store session
    try {
      await this.storeSession(request, result, model.id);
    } catch (error) {
      console.error('Failed to store session:', error);
    }

    return result;
  }

  /**
   * Load model into cache
   * @private
   */
  async loadModel(modelId) {
    // Check cache
    if (this.modelCache.has(modelId)) {
      return this.modelCache.get(modelId);
    }

    // Load from database
    try {
      const record = await this.pb.collection('aev_models')
        .getFirstListItem(`model_name="${modelId}" || id="${modelId}"`);

      const model = {
        id: record.id,
        name: record.model_name,
        version: record.version || '1.0.0',
        type: record.model_type,
        pattern_refs: record.pattern_refs || [],
        model_data: record.model_data || {},
        loaded_at: new Date()
      };

      this.modelCache.set(modelId, model);
      return model;
    } catch (error) {
      // Create default model
      const defaultModel = {
        id: 'default',
        name: 'Default Model',
        version: '1.0.0',
        type: 'pattern-based',
        pattern_refs: [],
        model_data: {},
        loaded_at: new Date()
      };

      this.modelCache.set(modelId, defaultModel);
      return defaultModel;
    }
  }

  /**
   * Match patterns for query
   * @private
   */
  async matchPatterns(query, model) {
    const matches = [];
    const queryWords = query.toLowerCase().split(/\s+/);

    // Search in patterns
    const patterns = await this.pb.collection('patterns').getList(1, 50, {
      filter: 'status="active"',
      sort: '-confidence'
    });

    for (const pattern of patterns.items) {
      const similarity = this.calculateSimilarity(queryWords, pattern);

      if (similarity > 0.3) {
        matches.push({
          pattern_id: pattern.pattern_id,
          category: pattern.category,
          similarity,
          data: pattern.pattern_data
        });
      }
    }

    // Sort by similarity
    matches.sort((a, b) => b.similarity - a.similarity);
    return matches.slice(0, 10);
  }

  /**
   * Calculate similarity between query and pattern
   * @private
   */
  calculateSimilarity(queryWords, pattern) {
    if (!pattern.keywords || pattern.keywords.length === 0) {
      return 0;
    }

    let matchCount = 0;
    const patternKeywords = pattern.keywords.map(k => k.toLowerCase());

    for (const word of queryWords) {
      if (patternKeywords.some(k => k.includes(word) || word.includes(k))) {
        matchCount++;
      }
    }

    return matchCount / Math.max(queryWords.length, patternKeywords.length);
  }

  /**
   * Generate response from matches
   * @private
   */
  async generateResponse(matches, query, context) {
    const steps = [];

    // Step 1: Analyze query
    steps.push({
      step_number: 1,
      description: 'Analyzed query and identified key concepts',
      confidence: 0.9,
      data: { query, word_count: query.split(/\s+/).length }
    });

    // Step 2: Pattern matching
    steps.push({
      step_number: 2,
      description: `Found ${matches.length} relevant patterns`,
      pattern_used: matches[0]?.pattern_id,
      confidence: matches[0]?.similarity || 0,
      data: { match_count: matches.length }
    });

    // Step 3: Response synthesis
    let response;
    if (matches.length > 0) {
      const topMatches = matches.slice(0, 3);
      const contexts = topMatches
        .map(m => m.data?.context || m.data?.sentence || '')
        .filter(c => c);

      if (contexts.length > 0) {
        response = `Based on the available patterns, ${contexts[0]}`;
      } else {
        response = `I found ${matches.length} related patterns about "${query}". The most relevant pattern suggests this is related to ${matches[0].category}.`;
      }
    } else {
      response = `I don't have enough patterns to provide a detailed answer about "${query}". This might be a new concept that needs more pattern data.`;
    }

    steps.push({
      step_number: 3,
      description: 'Synthesized response from matched patterns',
      confidence: matches.length > 0 ? 0.8 : 0.4,
      data: { response_length: response.length }
    });

    return {
      response,
      reasoning: {
        steps,
        explanation: `Processed query through ${steps.length} reasoning steps with ${matches.length} pattern matches.`
      }
    };
  }

  /**
   * Calculate overall confidence
   * @private
   */
  calculateConfidence(matches) {
    if (matches.length === 0) return 0;

    const avgSimilarity = matches.reduce((sum, m) => sum + m.similarity, 0) / matches.length;
    return Math.min(avgSimilarity * 1.2, 1.0);
  }

  /**
   * Generate session ID
   * @private
   */
  generateSessionID(query) {
    const hash = crypto.createHash('sha256');
    hash.update(query + Date.now());
    return hash.digest('hex').substring(0, 16);
  }

  /**
   * Store inference session
   * @private
   */
  async storeSession(request, result, modelId) {
    await this.pb.collection('inference_sessions').create({
      session_id: result.session_id,
      model_id: modelId,
      query: request.query,
      response: result.response,
      matched_patterns: result.matched_patterns,
      confidence: result.confidence,
      execution_time_ms: result.execution_time_ms,
      reasoning_trace: result.reasoning_trace,
      context: request.context || {}
    });
  }

  /**
   * Get session by ID
   * @param {string} sessionId
   */
  async getSession(sessionId) {
    return await this.pb.collection('inference_sessions')
      .getFirstListItem(`session_id="${sessionId}"`);
  }

  /**
   * Get reasoning trace for session
   * @param {string} sessionId
   */
  async getReasoningTrace(sessionId) {
    const session = await this.getSession(sessionId);
    return session.reasoning_trace;
  }
}
