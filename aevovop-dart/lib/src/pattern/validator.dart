import 'package:pocketbase/pocketbase.dart';
import '../../models/pattern.dart';

/// Pattern validation engine
class PatternValidator {
  final PocketBase pb;

  PatternValidator(this.pb);

  /// Validate a pattern
  Future<ValidationResult> validate(ValidationRequest request) async {
    Pattern targetPattern;

    if (request.pattern != null) {
      targetPattern = request.pattern!;
    } else {
      final record = await pb.collection('patterns').getFirstListItem(
        filter: 'pattern_id="${request.patternId}"',
      );
      targetPattern = Pattern.fromJson(record.toJson());
    }

    // Perform validation checks
    final checks = {
      'hasValidData': _validateData(targetPattern),
      'hasKeywords': _validateKeywords(targetPattern),
      'hasConfidence': _validateConfidence(targetPattern),
      'hasCategory': _validateCategory(targetPattern),
    };

    final passedChecks = checks.values.where((c) => c).length;
    final totalChecks = checks.length;

    final isValid = passedChecks >= totalChecks * 0.75;
    final confidence = passedChecks / totalChecks;

    final result = ValidationResult(
      patternId: targetPattern.patternId,
      isValid: isValid,
      confidence: confidence,
      consensus: confidence >= 0.8,
      validators: 1,
      timestamp: DateTime.now(),
    );

    // Store validation result
    try {
      await pb.collection('consensus_validations').create(body: {
        'pattern_id': result.patternId,
        'is_valid': result.isValid,
        'confidence': result.confidence,
        'consensus': result.consensus,
        'validators': result.validators,
        'timestamp': result.timestamp.toIso8601String(),
      });
    } catch (e) {
      // Continue even if storage fails
    }

    return result;
  }

  bool _validateData(Pattern pattern) {
    return pattern.patternData.isNotEmpty;
  }

  bool _validateKeywords(Pattern pattern) {
    return pattern.keywords != null && pattern.keywords!.isNotEmpty;
  }

  bool _validateConfidence(Pattern pattern) {
    return pattern.confidence >= 0 && pattern.confidence <= 1;
  }

  bool _validateCategory(Pattern pattern) {
    const validCategories = ['nlp', 'code', 'reference', 'data', 'system'];
    return validCategories.contains(pattern.category);
  }
}
