/**
 * Pattern search engine
 */
export class PatternSearcher {
  /**
   * @param {import('pocketbase').default} pb - PocketBase instance
   */
  constructor(pb) {
    this.pb = pb;
  }

  /**
   * Search for patterns
   * @param {import('../types.js').SearchRequest} request
   * @returns {Promise<import('../types.js').SearchResponse>}
   */
  async search(request) {
    const {
      query,
      category,
      min_confidence = 0,
      limit = 20,
      offset = 0
    } = request;

    // Build filter
    const filters = [];

    if (category) {
      filters.push(`category="${category}"`);
    }

    if (min_confidence > 0) {
      filters.push(`confidence>=${min_confidence}`);
    }

    // Search in keywords and pattern_data
    if (query) {
      filters.push(`(keywords~"${query}" || pattern_id~"${query}")`);
    }

    const filter = filters.length > 0 ? filters.join(' && ') : '';

    // Execute search
    const result = await this.pb.collection('patterns').getList(
      Math.floor(offset / limit) + 1,
      limit,
      {
        filter,
        sort: '-confidence,-created'
      }
    );

    return {
      patterns: result.items,
      total: result.totalItems,
      query
    };
  }

  /**
   * Find similar patterns
   * @param {string} patternId
   * @param {number} limit
   * @returns {Promise<import('../types.js').Pattern[]>}
   */
  async findSimilar(patternId, limit = 10) {
    // Get the source pattern
    const sourcePattern = await this.pb.collection('patterns')
      .getFirstListItem(`pattern_id="${patternId}"`);

    // Find patterns with same category
    const result = await this.pb.collection('patterns').getList(1, limit, {
      filter: `category="${sourcePattern.category}" && pattern_id!="${patternId}"`,
      sort: '-confidence,-quality_score'
    });

    return result.items;
  }
}
