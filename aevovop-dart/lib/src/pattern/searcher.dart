import 'package:pocketbase/pocketbase.dart';
import '../../models/pattern.dart';

/// Pattern search engine
class PatternSearcher {
  final PocketBase pb;

  PatternSearcher(this.pb);

  /// Search for patterns
  Future<SearchResponse> search(SearchRequest request) async {
    final filters = <String>[];

    if (request.category != null) {
      filters.add('category="${request.category}"');
    }

    if (request.minConfidence != null && request.minConfidence! > 0) {
      filters.add('confidence>=${request.minConfidence}');
    }

    if (request.query.isNotEmpty) {
      filters.add('(keywords~"${request.query}" || pattern_id~"${request.query}")');
    }

    final filter = filters.isNotEmpty ? filters.join(' && ') : '';
    final page = request.offset != null && request.limit != null
        ? (request.offset! / request.limit!).floor() + 1
        : 1;
    final perPage = request.limit ?? 20;

    final result = await pb.collection('patterns').getList(
      page: page,
      perPage: perPage,
      filter: filter,
      sort: '-confidence,-created',
    );

    final patterns = result.items.map((item) => Pattern.fromJson(item.toJson())).toList();

    return SearchResponse(
      patterns: patterns,
      total: result.totalItems,
      query: request.query,
    );
  }

  /// Find similar patterns
  Future<List<Pattern>> findSimilar(String patternId, {int limit = 10}) async {
    final sourcePattern = await pb.collection('patterns').getFirstListItem(
      filter: 'pattern_id="$patternId"',
    );

    final result = await pb.collection('patterns').getList(
      page: 1,
      perPage: limit,
      filter: 'category="${sourcePattern.data['category']}" && pattern_id!="$patternId"',
      sort: '-confidence,-quality_score',
    );

    return result.items.map((item) => Pattern.fromJson(item.toJson())).toList();
  }
}
