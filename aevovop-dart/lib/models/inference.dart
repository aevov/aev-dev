/// Inference request
class InferenceRequest {
  final String modelId;
  final String query;
  final Map<String, dynamic>? context;
  final int? maxTokens;
  final bool? stream;

  InferenceRequest({
    required this.modelId,
    required this.query,
    this.context,
    this.maxTokens,
    this.stream,
  });

  Map<String, dynamic> toJson() {
    return {
      'model_id': modelId,
      'query': query,
      if (context != null) 'context': context,
      if (maxTokens != null) 'max_tokens': maxTokens,
      if (stream != null) 'stream': stream,
    };
  }
}

/// Reasoning step
class ReasoningStep {
  final int stepNumber;
  final String description;
  final String? patternUsed;
  final double confidence;
  final Map<String, dynamic>? data;

  ReasoningStep({
    required this.stepNumber,
    required this.description,
    this.patternUsed,
    required this.confidence,
    this.data,
  });

  factory ReasoningStep.fromJson(Map<String, dynamic> json) {
    return ReasoningStep(
      stepNumber: json['step_number'] ?? json['stepNumber'] ?? 0,
      description: json['description'] ?? '',
      patternUsed: json['pattern_used'] ?? json['patternUsed'],
      confidence: (json['confidence'] ?? 0).toDouble(),
      data: json['data'],
    );
  }
}

/// Reasoning trace
class ReasoningTrace {
  final List<ReasoningStep> steps;
  final String explanation;

  ReasoningTrace({
    required this.steps,
    required this.explanation,
  });

  factory ReasoningTrace.fromJson(Map<String, dynamic> json) {
    return ReasoningTrace(
      steps: (json['steps'] as List)
          .map((s) => ReasoningStep.fromJson(s))
          .toList(),
      explanation: json['explanation'] ?? '',
    );
  }
}

/// Inference response
class InferenceResponse {
  final String sessionId;
  final String query;
  final String response;
  final List<String> matchedPatterns;
  final double confidence;
  final int executionTimeMs;
  final ReasoningTrace? reasoningTrace;

  InferenceResponse({
    required this.sessionId,
    required this.query,
    required this.response,
    required this.matchedPatterns,
    required this.confidence,
    required this.executionTimeMs,
    this.reasoningTrace,
  });

  factory InferenceResponse.fromJson(Map<String, dynamic> json) {
    return InferenceResponse(
      sessionId: json['session_id'] ?? json['sessionId'] ?? '',
      query: json['query'] ?? '',
      response: json['response'] ?? '',
      matchedPatterns: (json['matched_patterns'] ?? json['matchedPatterns'] ?? [])
          .cast<String>(),
      confidence: (json['confidence'] ?? 0).toDouble(),
      executionTimeMs: json['execution_time_ms'] ?? json['executionTimeMs'] ?? 0,
      reasoningTrace: json['reasoning_trace'] != null || json['reasoningTrace'] != null
          ? ReasoningTrace.fromJson(json['reasoning_trace'] ?? json['reasoningTrace'])
          : null,
    );
  }
}

/// Pattern match
class PatternMatch {
  final String patternId;
  final String category;
  final double similarity;
  final Map<String, dynamic> data;

  PatternMatch({
    required this.patternId,
    required this.category,
    required this.similarity,
    required this.data,
  });

  factory PatternMatch.fromJson(Map<String, dynamic> json) {
    return PatternMatch(
      patternId: json['pattern_id'] ?? json['patternId'] ?? '',
      category: json['category'] ?? '',
      similarity: (json['similarity'] ?? 0).toDouble(),
      data: json['data'] ?? {},
    );
  }
}
