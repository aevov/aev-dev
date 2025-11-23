import PocketBase from 'pocketbase';
import { PatternExtractor } from './pattern/extractor.js';
import { PatternValidator } from './pattern/validator.js';
import { PatternSearcher } from './pattern/searcher.js';
import { InferenceEngine } from './inference/engine.js';

/**
 * AevovOP JavaScript SDK Client
 */
export class AevovOPClient {
  /**
   * Create a new AevovOP client
   * @param {string} baseUrl - PocketBase server URL
   */
  constructor(baseUrl = 'http://localhost:8090') {
    this.pb = new PocketBase(baseUrl);

    // Initialize engines
    this.pattern = {
      extractor: new PatternExtractor(this.pb),
      validator: new PatternValidator(this.pb),
      searcher: new PatternSearcher(this.pb)
    };

    this.inference = new InferenceEngine(this.pb);
  }

  /**
   * Authenticate with email and password
   * @param {string} email
   * @param {string} password
   */
  async auth(email, password) {
    return await this.pb.collection('users').authWithPassword(email, password);
  }

  /**
   * Check if authenticated
   */
  get isAuthenticated() {
    return this.pb.authStore.isValid;
  }

  /**
   * Get current auth token
   */
  get token() {
    return this.pb.authStore.token;
  }

  /**
   * Logout
   */
  logout() {
    this.pb.authStore.clear();
  }

  /**
   * Extract patterns from text
   * @param {import('./types.js').ExtractionRequest} request
   * @returns {Promise<import('./types.js').ExtractionResponse>}
   */
  async extractPatterns(request) {
    return await this.pattern.extractor.extract(request);
  }

  /**
   * Validate a pattern
   * @param {import('./types.js').ValidationRequest} request
   * @returns {Promise<import('./types.js').ValidationResult>}
   */
  async validatePattern(request) {
    return await this.pattern.validator.validate(request);
  }

  /**
   * Search patterns
   * @param {import('./types.js').SearchRequest} request
   * @returns {Promise<import('./types.js').SearchResponse>}
   */
  async searchPatterns(request) {
    return await this.pattern.searcher.search(request);
  }

  /**
   * Execute inference
   * @param {import('./types.js').InferenceRequest} request
   * @returns {Promise<import('./types.js').InferenceResponse>}
   */
  async executeInference(request) {
    return await this.inference.execute(request);
  }

  /**
   * Get inference session
   * @param {string} sessionId
   */
  async getInferenceSession(sessionId) {
    return await this.inference.getSession(sessionId);
  }

  /**
   * Get reasoning trace
   * @param {string} sessionId
   */
  async getReasoningTrace(sessionId) {
    return await this.inference.getReasoningTrace(sessionId);
  }

  /**
   * Subscribe to realtime updates
   * @param {string} collection - Collection name
   * @param {Function} callback - Callback function
   */
  subscribe(collection, callback) {
    return this.pb.collection(collection).subscribe('*', callback);
  }

  /**
   * Unsubscribe from realtime updates
   * @param {string} collection - Collection name
   */
  async unsubscribe(collection) {
    await this.pb.collection(collection).unsubscribe();
  }
}

export default AevovOPClient;
