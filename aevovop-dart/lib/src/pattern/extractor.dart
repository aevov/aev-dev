import 'dart:convert';
import 'package:crypto/crypto.dart';
import 'package:pocketbase/pocketbase.dart';
import '../../models/pattern.dart';

/// Pattern extraction engine
class PatternExtractor {
  final PocketBase pb;

  PatternExtractor(this.pb);

  /// Extract patterns from text
  Future<ExtractionResponse> extract(ExtractionRequest request) async {
    final startTime = DateTime.now();
    final text = request.text;
    final strategy = request.strategy;

    List<Pattern> patterns;
    switch (strategy) {
      case 'keyword':
        patterns = await _extractKeywordPatterns(text);
        break;
      case 'semantic':
        patterns = await _extractSemanticPatterns(text);
        break;
      case 'structural':
        patterns = await _extractStructuralPatterns(text);
        break;
      case 'hybrid':
      default:
        patterns = await _extractHybridPatterns(text);
        break;
    }

    // Store patterns in database
    for (final pattern in patterns) {
      try {
        await _storePattern(pattern);
      } catch (e) {
        // Continue with other patterns
      }
    }

    final extractionTime = DateTime.now().difference(startTime).inMilliseconds;

    return ExtractionResponse(
      patterns: patterns,
      totalPatterns: patterns.length,
      extractionTimeMs: extractionTime,
      strategy: strategy,
    );
  }

  Future<List<Pattern>> _extractKeywordPatterns(String text) async {
    final patterns = <Pattern>[];
    final words = text.split(RegExp(r'\s+'));
    final wordFreq = <String, int>{};

    for (final word in words) {
      final cleaned = word.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]'), '');
      if (cleaned.length > 3) {
        wordFreq[cleaned] = (wordFreq[cleaned] ?? 0) + 1;
      }
    }

    for (final entry in wordFreq.entries) {
      if (entry.value >= 2) {
        patterns.add(Pattern(
          patternId: _generatePatternID(entry.key),
          category: 'nlp',
          subcategory: 'keyword',
          patternData: {
            'keyword': entry.key,
            'frequency': entry.value,
            'context': text,
          },
          keywords: [entry.key],
          confidence: entry.value / words.length,
          qualityScore: 50.0,
          status: 'active',
          usageCount: 0,
          synced: false,
        ));
      }
    }

    return patterns;
  }

  Future<List<Pattern>> _extractSemanticPatterns(String text) async {
    final patterns = <Pattern>[];
    final sentences = text.split(RegExp(r'[.!?]+')).where((s) => s.trim().isNotEmpty);

    for (final sentence in sentences) {
      final trimmed = sentence.trim();
      if (trimmed.length > 20) {
        patterns.add(Pattern(
          patternId: _generatePatternID(trimmed),
          category: 'nlp',
          subcategory: 'semantic',
          patternData: {
            'sentence': trimmed,
            'length': trimmed.length,
          },
          keywords: trimmed.split(RegExp(r'\s+')).take(5).toList(),
          confidence: 0.7,
          qualityScore: 60.0,
          status: 'active',
          usageCount: 0,
          synced: false,
        ));
      }
    }

    return patterns;
  }

  Future<List<Pattern>> _extractStructuralPatterns(String text) async {
    final patterns = <Pattern>[];

    // Detect code blocks
    final codeBlockRegex = RegExp(r'```[\s\S]*?```|`[^`]+`');
    final codeBlocks = codeBlockRegex.allMatches(text);

    for (final match in codeBlocks) {
      final block = match.group(0)!;
      patterns.add(Pattern(
        patternId: _generatePatternID(block),
        category: 'code',
        subcategory: 'structural',
        patternData: {
          'code': block,
          'type': block.startsWith('```') ? 'block' : 'inline',
        },
        keywords: [],
        confidence: 0.85,
        qualityScore: 70.0,
        status: 'active',
        usageCount: 0,
        synced: false,
      ));
    }

    // Detect URLs
    final urlRegex = RegExp(r'https?://[^\s]+');
    final urls = urlRegex.allMatches(text);

    for (final match in urls) {
      final url = match.group(0)!;
      patterns.add(Pattern(
        patternId: _generatePatternID(url),
        category: 'reference',
        subcategory: 'url',
        patternData: {'url': url},
        keywords: [url],
        confidence: 0.95,
        qualityScore: 80.0,
        status: 'active',
        usageCount: 0,
        synced: false,
      ));
    }

    return patterns;
  }

  Future<List<Pattern>> _extractHybridPatterns(String text) async {
    final results = await Future.wait([
      _extractKeywordPatterns(text),
      _extractSemanticPatterns(text),
      _extractStructuralPatterns(text),
    ]);

    return [...results[0], ...results[1], ...results[2]];
  }

  Future<void> _storePattern(Pattern pattern) async {
    try {
      await pb.collection('patterns').create(body: pattern.toJson());
    } catch (e) {
      // Pattern might already exist, update it
      try {
        final existing = await pb.collection('patterns').getFirstListItem(
          filter: 'pattern_id="${pattern.patternId}"',
        );
        await pb.collection('patterns').update(existing.id, body: {
          'usage_count': existing.data['usage_count'] + 1,
        });
      } catch (_) {
        rethrow;
      }
    }
  }

  String _generatePatternID(String data) {
    final bytes = utf8.encode(data + DateTime.now().toString());
    final hash = sha256.convert(bytes);
    return hash.toString().substring(0, 16);
  }
}
