import 'package:pocketbase/pocketbase.dart';
import 'pattern/extractor.dart';
import 'pattern/validator.dart';
import 'pattern/searcher.dart';
import 'inference/engine.dart';
import '../models/pattern.dart';
import '../models/inference.dart';

/// AevovOP Dart SDK Client
class AevovOPClient {
  late final PocketBase pb;
  late final PatternExtractor patternExtractor;
  late final PatternValidator patternValidator;
  late final PatternSearcher patternSearcher;
  late final InferenceEngine inference;

  AevovOPClient(String baseUrl) {
    pb = PocketBase(baseUrl);
    patternExtractor = PatternExtractor(pb);
    patternValidator = PatternValidator(pb);
    patternSearcher = PatternSearcher(pb);
    inference = InferenceEngine(pb);
  }

  /// Authenticate with email and password
  Future<void> auth(String email, String password) async {
    await pb.collection('users').authWithPassword(email, password);
  }

  /// Check if authenticated
  bool get isAuthenticated => pb.authStore.isValid;

  /// Get current auth token
  String get token => pb.authStore.token;

  /// Logout
  void logout() {
    pb.authStore.clear();
  }

  /// Extract patterns from text
  Future<ExtractionResponse> extractPatterns(ExtractionRequest request) async {
    return await patternExtractor.extract(request);
  }

  /// Validate a pattern
  Future<ValidationResult> validatePattern(ValidationRequest request) async {
    return await patternValidator.validate(request);
  }

  /// Search patterns
  Future<SearchResponse> searchPatterns(SearchRequest request) async {
    return await patternSearcher.search(request);
  }

  /// Execute inference
  Future<InferenceResponse> executeInference(InferenceRequest request) async {
    return await inference.execute(request);
  }

  /// Get inference session
  Future<Map<String, dynamic>> getInferenceSession(String sessionId) async {
    return await inference.getSession(sessionId);
  }

  /// Get reasoning trace
  Future<ReasoningTrace?> getReasoningTrace(String sessionId) async {
    return await inference.getReasoningTrace(sessionId);
  }

  /// Subscribe to realtime updates
  void subscribe(String collection, void Function(dynamic) callback) {
    pb.collection(collection).subscribe('*', (e) {
      callback(e.record?.toJson());
    });
  }

  /// Unsubscribe from realtime updates
  Future<void> unsubscribe(String collection) async {
    await pb.collection(collection).unsubscribe();
  }
}
