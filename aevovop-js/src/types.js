/**
 * @typedef {Object} Pattern
 * @property {string} id - Record ID
 * @property {string} pattern_id - Unique pattern identifier
 * @property {string} category - Pattern category
 * @property {string} [subcategory] - Pattern subcategory
 * @property {Object} pattern_data - Pattern data
 * @property {string[]} [keywords] - Keywords
 * @property {number[]} [embedding] - Vector embedding
 * @property {number} confidence - Confidence score
 * @property {string} [source_model] - Source model
 * @property {number} quality_score - Quality score
 * @property {number} usage_count - Usage count
 * @property {boolean} synced - Sync status
 * @property {string} status - Pattern status
 * @property {string} created - Creation timestamp
 * @property {string} updated - Update timestamp
 */

/**
 * @typedef {Object} ExtractionRequest
 * @property {string} text - Text to extract patterns from
 * @property {string} strategy - Extraction strategy (keyword, semantic, structural, hybrid)
 * @property {string} [model] - Model to use
 * @property {Object} [options] - Additional options
 */

/**
 * @typedef {Object} ExtractionResponse
 * @property {Pattern[]} patterns - Extracted patterns
 * @property {number} total_patterns - Total number of patterns
 * @property {number} extraction_time_ms - Extraction time in milliseconds
 * @property {string} strategy - Strategy used
 */

/**
 * @typedef {Object} ValidationRequest
 * @property {string} pattern_id - Pattern ID to validate
 * @property {Pattern} [pattern] - Pattern object
 * @property {Object} [options] - Validation options
 */

/**
 * @typedef {Object} ValidationResult
 * @property {string} pattern_id - Pattern ID
 * @property {boolean} is_valid - Validation result
 * @property {number} confidence - Confidence score
 * @property {boolean} consensus - Consensus achieved
 * @property {number} validators - Number of validators
 * @property {string} timestamp - Validation timestamp
 */

/**
 * @typedef {Object} InferenceRequest
 * @property {string} model_id - Model ID
 * @property {string} query - Query text
 * @property {Object} [context] - Context data
 * @property {number} [max_tokens] - Max tokens
 * @property {boolean} [stream] - Stream response
 */

/**
 * @typedef {Object} ReasoningStep
 * @property {number} step_number - Step number
 * @property {string} description - Step description
 * @property {string} [pattern_used] - Pattern used
 * @property {number} confidence - Confidence score
 * @property {Object} [data] - Additional data
 */

/**
 * @typedef {Object} ReasoningTrace
 * @property {ReasoningStep[]} steps - Reasoning steps
 * @property {string} explanation - Overall explanation
 */

/**
 * @typedef {Object} InferenceResponse
 * @property {string} session_id - Session ID
 * @property {string} query - Original query
 * @property {string} response - Generated response
 * @property {string[]} matched_patterns - Matched pattern IDs
 * @property {number} confidence - Confidence score
 * @property {number} execution_time_ms - Execution time
 * @property {ReasoningTrace} [reasoning_trace] - Reasoning trace
 */

/**
 * @typedef {Object} SearchRequest
 * @property {string} query - Search query
 * @property {string} [category] - Filter by category
 * @property {number} [min_confidence] - Minimum confidence
 * @property {number} [limit] - Result limit
 * @property {number} [offset] - Result offset
 */

/**
 * @typedef {Object} SearchResponse
 * @property {Pattern[]} patterns - Found patterns
 * @property {number} total - Total results
 * @property {string} query - Original query
 */

export {
  // Just for documentation, no actual exports needed for JSDoc types
};
