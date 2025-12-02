import crypto from 'crypto';

/**
 * Pattern extraction engine
 */
export class PatternExtractor {
  /**
   * @param {import('pocketbase').default} pb - PocketBase instance
   */
  constructor(pb) {
    this.pb = pb;
  }

  /**
   * Extract patterns from text
   * @param {import('../types.js').ExtractionRequest} request
   * @returns {Promise<import('../types.js').ExtractionResponse>}
   */
  async extract(request) {
    const startTime = Date.now();
    const { text, strategy = 'hybrid', model, options = {} } = request;

    let patterns;
    switch (strategy) {
      case 'keyword':
        patterns = await this.extractKeywordPatterns(text);
        break;
      case 'semantic':
        patterns = await this.extractSemanticPatterns(text);
        break;
      case 'structural':
        patterns = await this.extractStructuralPatterns(text);
        break;
      case 'hybrid':
      default:
        patterns = await this.extractHybridPatterns(text);
        break;
    }

    // Store patterns in database
    for (const pattern of patterns) {
      try {
        await this.storePattern(pattern);
      } catch (error) {
        console.error('Failed to store pattern:', error);
      }
    }

    const extractionTime = Date.now() - startTime;

    return {
      patterns,
      total_patterns: patterns.length,
      extraction_time_ms: extractionTime,
      strategy
    };
  }

  /**
   * Extract keyword-based patterns
   * @private
   */
  async extractKeywordPatterns(text) {
    const patterns = [];
    const words = text.split(/\s+/);
    const wordFreq = {};

    // Count word frequency
    for (const word of words) {
      const cleaned = word.toLowerCase().replace(/[^a-z0-9]/g, '');
      if (cleaned.length > 3) {
        wordFreq[cleaned] = (wordFreq[cleaned] || 0) + 1;
      }
    }

    // Create patterns from high-frequency keywords
    for (const [keyword, freq] of Object.entries(wordFreq)) {
      if (freq >= 2) {
        patterns.push({
          pattern_id: this.generatePatternID(keyword),
          category: 'nlp',
          subcategory: 'keyword',
          pattern_data: {
            keyword,
            frequency: freq,
            context: text
          },
          keywords: [keyword],
          confidence: freq / words.length,
          quality_score: 50.0,
          status: 'active',
          usage_count: 0,
          synced: false
        });
      }
    }

    return patterns;
  }

  /**
   * Extract semantic patterns
   * @private
   */
  async extractSemanticPatterns(text) {
    const patterns = [];

    // Simple sentence splitting
    const sentences = text.split(/[.!?]+/).filter(s => s.trim().length > 0);

    for (const sentence of sentences) {
      const trimmed = sentence.trim();
      if (trimmed.length > 20) {
        patterns.push({
          pattern_id: this.generatePatternID(trimmed),
          category: 'nlp',
          subcategory: 'semantic',
          pattern_data: {
            sentence: trimmed,
            length: trimmed.length
          },
          keywords: trimmed.split(/\s+/).slice(0, 5),
          confidence: 0.7,
          quality_score: 60.0,
          status: 'active',
          usage_count: 0,
          synced: false
        });
      }
    }

    return patterns;
  }

  /**
   * Extract structural patterns
   * @private
   */
  async extractStructuralPatterns(text) {
    const patterns = [];

    // Detect code blocks
    const codeBlockRegex = /```[\s\S]*?```|`[^`]+`/g;
    const codeBlocks = text.match(codeBlockRegex) || [];

    for (const block of codeBlocks) {
      patterns.push({
        pattern_id: this.generatePatternID(block),
        category: 'code',
        subcategory: 'structural',
        pattern_data: {
          code: block,
          type: block.startsWith('```') ? 'block' : 'inline'
        },
        keywords: [],
        confidence: 0.85,
        quality_score: 70.0,
        status: 'active',
        usage_count: 0,
        synced: false
      });
    }

    // Detect URLs
    const urlRegex = /https?:\/\/[^\s]+/g;
    const urls = text.match(urlRegex) || [];

    for (const url of urls) {
      patterns.push({
        pattern_id: this.generatePatternID(url),
        category: 'reference',
        subcategory: 'url',
        pattern_data: {
          url
        },
        keywords: [url],
        confidence: 0.95,
        quality_score: 80.0,
        status: 'active',
        usage_count: 0,
        synced: false
      });
    }

    return patterns;
  }

  /**
   * Extract patterns using hybrid approach
   * @private
   */
  async extractHybridPatterns(text) {
    const [keywords, semantic, structural] = await Promise.all([
      this.extractKeywordPatterns(text),
      this.extractSemanticPatterns(text),
      this.extractStructuralPatterns(text)
    ]);

    return [...keywords, ...semantic, ...structural];
  }

  /**
   * Store pattern in database
   * @private
   */
  async storePattern(pattern) {
    try {
      await this.pb.collection('patterns').create(pattern);
    } catch (error) {
      // Pattern might already exist, update it
      try {
        const existing = await this.pb.collection('patterns')
          .getFirstListItem(`pattern_id="${pattern.pattern_id}"`);
        await this.pb.collection('patterns').update(existing.id, {
          usage_count: existing.usage_count + 1
        });
      } catch (e) {
        throw error;
      }
    }
  }

  /**
   * Generate pattern ID
   * @private
   */
  generatePatternID(data) {
    const hash = crypto.createHash('sha256');
    hash.update(data + Date.now());
    return hash.digest('hex').substring(0, 16);
  }
}
