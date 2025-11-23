/**
 * Pattern validation engine
 */
export class PatternValidator {
  /**
   * @param {import('pocketbase').default} pb - PocketBase instance
   */
  constructor(pb) {
    this.pb = pb;
  }

  /**
   * Validate a pattern
   * @param {import('../types.js').ValidationRequest} request
   * @returns {Promise<import('../types.js').ValidationResult>}
   */
  async validate(request) {
    const { pattern_id, pattern, options = {} } = request;

    let targetPattern = pattern;

    // Load pattern if not provided
    if (!targetPattern) {
      targetPattern = await this.pb.collection('patterns')
        .getFirstListItem(`pattern_id="${pattern_id}"`);
    }

    // Perform validation checks
    const checks = {
      hasValidData: this.validateData(targetPattern),
      hasKeywords: this.validateKeywords(targetPattern),
      hasConfidence: this.validateConfidence(targetPattern),
      hasCategory: this.validateCategory(targetPattern)
    };

    const passedChecks = Object.values(checks).filter(c => c).length;
    const totalChecks = Object.keys(checks).length;

    const isValid = passedChecks >= totalChecks * 0.75; // 75% threshold
    const confidence = passedChecks / totalChecks;

    // Store validation result
    const result = {
      pattern_id: targetPattern.pattern_id || pattern_id,
      is_valid: isValid,
      confidence,
      consensus: confidence >= 0.8,
      validators: 1,
      timestamp: new Date().toISOString()
    };

    try {
      await this.pb.collection('consensus_validations').create(result);
    } catch (error) {
      console.error('Failed to store validation:', error);
    }

    return result;
  }

  /**
   * Validate pattern data
   * @private
   */
  validateData(pattern) {
    return pattern.pattern_data &&
           Object.keys(pattern.pattern_data).length > 0;
  }

  /**
   * Validate keywords
   * @private
   */
  validateKeywords(pattern) {
    return pattern.keywords && pattern.keywords.length > 0;
  }

  /**
   * Validate confidence score
   * @private
   */
  validateConfidence(pattern) {
    return typeof pattern.confidence === 'number' &&
           pattern.confidence >= 0 &&
           pattern.confidence <= 1;
  }

  /**
   * Validate category
   * @private
   */
  validateCategory(pattern) {
    const validCategories = ['nlp', 'code', 'reference', 'data', 'system'];
    return validCategories.includes(pattern.category);
  }
}
