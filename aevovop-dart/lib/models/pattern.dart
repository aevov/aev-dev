/// Pattern model
class Pattern {
  final String? id;
  final String patternId;
  final String category;
  final String? subcategory;
  final Map<String, dynamic> patternData;
  final List<String>? keywords;
  final List<double>? embedding;
  final double confidence;
  final String? sourceModel;
  final double qualityScore;
  final int usageCount;
  final bool synced;
  final String status;
  final DateTime? created;
  final DateTime? updated;

  Pattern({
    this.id,
    required this.patternId,
    required this.category,
    this.subcategory,
    required this.patternData,
    this.keywords,
    this.embedding,
    required this.confidence,
    this.sourceModel,
    required this.qualityScore,
    required this.usageCount,
    required this.synced,
    required this.status,
    this.created,
    this.updated,
  });

  factory Pattern.fromJson(Map<String, dynamic> json) {
    return Pattern(
      id: json['id'],
      patternId: json['pattern_id'] ?? json['patternId'] ?? '',
      category: json['category'] ?? '',
      subcategory: json['subcategory'],
      patternData: json['pattern_data'] ?? json['patternData'] ?? {},
      keywords: (json['keywords'] as List?)?.cast<String>(),
      embedding: (json['embedding'] as List?)?.cast<double>(),
      confidence: (json['confidence'] ?? 0).toDouble(),
      sourceModel: json['source_model'] ?? json['sourceModel'],
      qualityScore: (json['quality_score'] ?? json['qualityScore'] ?? 0).toDouble(),
      usageCount: json['usage_count'] ?? json['usageCount'] ?? 0,
      synced: json['synced'] ?? false,
      status: json['status'] ?? 'active',
      created: json['created'] != null ? DateTime.parse(json['created']) : null,
      updated: json['updated'] != null ? DateTime.parse(json['updated']) : null,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      if (id != null) 'id': id,
      'pattern_id': patternId,
      'category': category,
      if (subcategory != null) 'subcategory': subcategory,
      'pattern_data': patternData,
      if (keywords != null) 'keywords': keywords,
      if (embedding != null) 'embedding': embedding,
      'confidence': confidence,
      if (sourceModel != null) 'source_model': sourceModel,
      'quality_score': qualityScore,
      'usage_count': usageCount,
      'synced': synced,
      'status': status,
    };
  }
}

/// Extraction request
class ExtractionRequest {
  final String text;
  final String strategy;
  final String? model;
  final Map<String, dynamic>? options;

  ExtractionRequest({
    required this.text,
    this.strategy = 'hybrid',
    this.model,
    this.options,
  });

  Map<String, dynamic> toJson() {
    return {
      'text': text,
      'strategy': strategy,
      if (model != null) 'model': model,
      if (options != null) 'options': options,
    };
  }
}

/// Extraction response
class ExtractionResponse {
  final List<Pattern> patterns;
  final int totalPatterns;
  final int extractionTimeMs;
  final String strategy;

  ExtractionResponse({
    required this.patterns,
    required this.totalPatterns,
    required this.extractionTimeMs,
    required this.strategy,
  });

  factory ExtractionResponse.fromJson(Map<String, dynamic> json) {
    return ExtractionResponse(
      patterns: (json['patterns'] as List)
          .map((p) => Pattern.fromJson(p))
          .toList(),
      totalPatterns: json['total_patterns'] ?? json['totalPatterns'] ?? 0,
      extractionTimeMs: json['extraction_time_ms'] ?? json['extractionTimeMs'] ?? 0,
      strategy: json['strategy'] ?? 'hybrid',
    );
  }
}

/// Validation request
class ValidationRequest {
  final String patternId;
  final Pattern? pattern;
  final Map<String, dynamic>? options;

  ValidationRequest({
    required this.patternId,
    this.pattern,
    this.options,
  });

  Map<String, dynamic> toJson() {
    return {
      'pattern_id': patternId,
      if (pattern != null) 'pattern': pattern!.toJson(),
      if (options != null) 'options': options,
    };
  }
}

/// Validation result
class ValidationResult {
  final String patternId;
  final bool isValid;
  final double confidence;
  final bool consensus;
  final int validators;
  final DateTime timestamp;

  ValidationResult({
    required this.patternId,
    required this.isValid,
    required this.confidence,
    required this.consensus,
    required this.validators,
    required this.timestamp,
  });

  factory ValidationResult.fromJson(Map<String, dynamic> json) {
    return ValidationResult(
      patternId: json['pattern_id'] ?? json['patternId'] ?? '',
      isValid: json['is_valid'] ?? json['isValid'] ?? false,
      confidence: (json['confidence'] ?? 0).toDouble(),
      consensus: json['consensus'] ?? false,
      validators: json['validators'] ?? 0,
      timestamp: DateTime.parse(json['timestamp']),
    );
  }
}

/// Search request
class SearchRequest {
  final String query;
  final String? category;
  final double? minConfidence;
  final int? limit;
  final int? offset;

  SearchRequest({
    required this.query,
    this.category,
    this.minConfidence,
    this.limit,
    this.offset,
  });

  Map<String, dynamic> toJson() {
    return {
      'query': query,
      if (category != null) 'category': category,
      if (minConfidence != null) 'min_confidence': minConfidence,
      if (limit != null) 'limit': limit,
      if (offset != null) 'offset': offset,
    };
  }
}

/// Search response
class SearchResponse {
  final List<Pattern> patterns;
  final int total;
  final String query;

  SearchResponse({
    required this.patterns,
    required this.total,
    required this.query,
  });

  factory SearchResponse.fromJson(Map<String, dynamic> json) {
    return SearchResponse(
      patterns: (json['patterns'] as List)
          .map((p) => Pattern.fromJson(p))
          .toList(),
      total: json['total'] ?? 0,
      query: json['query'] ?? '',
    );
  }
}
