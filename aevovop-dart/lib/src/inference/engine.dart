import 'dart:convert';
import 'package:crypto/crypto.dart';
import 'package:pocketbase/pocketbase.dart';
import '../../models/inference.dart';
import '../../models/pattern.dart';

/// AI Inference engine
class InferenceEngine {
  final PocketBase pb;
  final Map<String, dynamic> _modelCache = {};

  InferenceEngine(this.pb);

  /// Execute inference
  Future<InferenceResponse> execute(InferenceRequest request) async {
    final startTime = DateTime.now();

    // Load model
    final model = await _loadModel(request.modelId);

    // Match patterns
    final matches = await _matchPatterns(request.query, model);

    // Generate response
    final result = await _generateResponse(matches, request.query, request.context ?? {});

    // Calculate confidence
    final confidence = _calculateConfidence(matches);

    // Generate session ID
    final sessionId = _generateSessionID(request.query);

    final executionTime = DateTime.now().difference(startTime).inMilliseconds;

    final response = InferenceResponse(
      sessionId: sessionId,
      query: request.query,
      response: result['response'],
      matchedPatterns: matches.map((m) => m.patternId).toList(),
      confidence: confidence,
      executionTimeMs: executionTime,
      reasoningTrace: result['reasoning'],
    );

    // Store session
    try {
      await _storeSession(request, response, model['id']);
    } catch (e) {
      // Continue even if storage fails
    }

    return response;
  }

  Future<Map<String, dynamic>> _loadModel(String modelId) async {
    if (_modelCache.containsKey(modelId)) {
      return _modelCache[modelId];
    }

    try {
      final record = await pb.collection('aev_models').getFirstListItem(
        filter: 'model_name="$modelId" || id="$modelId"',
      );

      final model = {
        'id': record.id,
        'name': record.data['model_name'],
        'version': record.data['version'] ?? '1.0.0',
        'type': record.data['model_type'],
        'pattern_refs': record.data['pattern_refs'] ?? [],
        'model_data': record.data['model_data'] ?? {},
        'loaded_at': DateTime.now(),
      };

      _modelCache[modelId] = model;
      return model;
    } catch (e) {
      final defaultModel = {
        'id': 'default',
        'name': 'Default Model',
        'version': '1.0.0',
        'type': 'pattern-based',
        'pattern_refs': [],
        'model_data': {},
        'loaded_at': DateTime.now(),
      };

      _modelCache[modelId] = defaultModel;
      return defaultModel;
    }
  }

  Future<List<PatternMatch>> _matchPatterns(String query, Map<String, dynamic> model) async {
    final matches = <PatternMatch>[];
    final queryWords = query.toLowerCase().split(RegExp(r'\s+'));

    final result = await pb.collection('patterns').getList(
      page: 1,
      perPage: 50,
      filter: 'status="active"',
      sort: '-confidence',
    );

    for (final item in result.items) {
      final pattern = Pattern.fromJson(item.toJson());
      final similarity = _calculateSimilarity(queryWords, pattern);

      if (similarity > 0.3) {
        matches.add(PatternMatch(
          patternId: pattern.patternId,
          category: pattern.category,
          similarity: similarity,
          data: pattern.patternData,
        ));
      }
    }

    matches.sort((a, b) => b.similarity.compareTo(a.similarity));
    return matches.take(10).toList();
  }

  double _calculateSimilarity(List<String> queryWords, Pattern pattern) {
    if (pattern.keywords == null || pattern.keywords!.isEmpty) {
      return 0;
    }

    var matchCount = 0;
    final patternKeywords = pattern.keywords!.map((k) => k.toLowerCase()).toList();

    for (final word in queryWords) {
      if (patternKeywords.any((k) => k.contains(word) || word.contains(k))) {
        matchCount++;
      }
    }

    return matchCount / queryWords.length.clamp(1, double.infinity);
  }

  Future<Map<String, dynamic>> _generateResponse(
    List<PatternMatch> matches,
    String query,
    Map<String, dynamic> context,
  ) async {
    final steps = <ReasoningStep>[];

    // Step 1: Analyze query
    steps.add(ReasoningStep(
      stepNumber: 1,
      description: 'Analyzed query and identified key concepts',
      confidence: 0.9,
      data: {'query': query, 'word_count': query.split(RegExp(r'\s+')).length},
    ));

    // Step 2: Pattern matching
    steps.add(ReasoningStep(
      stepNumber: 2,
      description: 'Found ${matches.length} relevant patterns',
      patternUsed: matches.isNotEmpty ? matches.first.patternId : null,
      confidence: matches.isNotEmpty ? matches.first.similarity : 0,
      data: {'match_count': matches.length},
    ));

    // Step 3: Response synthesis
    String response;
    if (matches.isNotEmpty) {
      final topMatches = matches.take(3).toList();
      final contexts = topMatches
          .map((m) => m.data['context'] ?? m.data['sentence'] ?? '')
          .where((c) => c.toString().isNotEmpty)
          .toList();

      if (contexts.isNotEmpty) {
        response = 'Based on the available patterns, ${contexts.first}';
      } else {
        response = 'I found ${matches.length} related patterns about "$query". '
            'The most relevant pattern suggests this is related to ${matches.first.category}.';
      }
    } else {
      response = 'I don\'t have enough patterns to provide a detailed answer about "$query". '
          'This might be a new concept that needs more pattern data.';
    }

    steps.add(ReasoningStep(
      stepNumber: 3,
      description: 'Synthesized response from matched patterns',
      confidence: matches.isNotEmpty ? 0.8 : 0.4,
      data: {'response_length': response.length},
    ));

    return {
      'response': response,
      'reasoning': ReasoningTrace(
        steps: steps,
        explanation: 'Processed query through ${steps.length} reasoning steps '
            'with ${matches.length} pattern matches.',
      ),
    };
  }

  double _calculateConfidence(List<PatternMatch> matches) {
    if (matches.isEmpty) return 0;

    final avgSimilarity = matches.map((m) => m.similarity).reduce((a, b) => a + b) / matches.length;
    return (avgSimilarity * 1.2).clamp(0, 1.0);
  }

  String _generateSessionID(String query) {
    final bytes = utf8.encode(query + DateTime.now().toString());
    final hash = sha256.convert(bytes);
    return hash.toString().substring(0, 16);
  }

  Future<void> _storeSession(
    InferenceRequest request,
    InferenceResponse response,
    String modelId,
  ) async {
    await pb.collection('inference_sessions').create(body: {
      'session_id': response.sessionId,
      'model_id': modelId,
      'query': request.query,
      'response': response.response,
      'matched_patterns': response.matchedPatterns,
      'confidence': response.confidence,
      'execution_time_ms': response.executionTimeMs,
      'reasoning_trace': response.reasoningTrace != null
          ? {
              'steps': response.reasoningTrace!.steps
                  .map((s) => {
                        'step_number': s.stepNumber,
                        'description': s.description,
                        'pattern_used': s.patternUsed,
                        'confidence': s.confidence,
                        'data': s.data,
                      })
                  .toList(),
              'explanation': response.reasoningTrace!.explanation,
            }
          : null,
      'context': request.context ?? {},
    });
  }

  Future<Map<String, dynamic>> getSession(String sessionId) async {
    final record = await pb.collection('inference_sessions').getFirstListItem(
      filter: 'session_id="$sessionId"',
    );
    return record.toJson();
  }

  Future<ReasoningTrace?> getReasoningTrace(String sessionId) async {
    final session = await getSession(sessionId);
    final trace = session['reasoning_trace'];
    return trace != null ? ReasoningTrace.fromJson(trace) : null;
  }
}
