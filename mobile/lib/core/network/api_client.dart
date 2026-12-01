import 'package:dio/dio.dart';

import '../../data/models.dart';
import '../storage/session_store.dart';

const _defaultBase = String.fromEnvironment(
  'ELIRA_API',
  defaultValue: 'http://10.0.2.2:8080/v1',
);

class ApiException implements Exception {
  ApiException(this.message, {this.code = 'network_error', this.status});

  final String message;
  final String code;
  final int? status;

  @override
  String toString() => message;
}

class Api {
  Api(this.session, {String? baseUrl}) {
    _dio = Dio(BaseOptions(
      baseUrl: baseUrl ?? _defaultBase,
      connectTimeout: const Duration(seconds: 12),
      receiveTimeout: const Duration(seconds: 20),
      headers: {'Accept': 'application/json'},
    ));

    _dio.interceptors.add(InterceptorsWrapper(
      onRequest: (options, handler) {
        final token = session.accessToken;
        if (token != null && token.isNotEmpty) {
          options.headers['Authorization'] = 'Bearer $token';
        }
        options.headers['X-Device-ID'] = session.deviceId;
        handler.next(options);
      },
      onError: (error, handler) async {
        final status = error.response?.statusCode;
        final path = error.requestOptions.path;
        final retried = error.requestOptions.extra['retried'] == true;
        if (status == 401 && !path.contains('/auth/') && !retried) {
          final refreshed = await _tryRefresh();
          if (refreshed) {
            final opts = error.requestOptions;
            opts.extra['retried'] = true;
            try {
              final response = await _dio.fetch(opts);
              handler.resolve(response);
              return;
            } catch (_) {
              // fall through to the original error
            }
          }
        }
        handler.next(error);
      },
    ));
  }

  late final Dio _dio;
  final SessionStore session;
  Future<bool>? _refreshInFlight;

  String get baseUrl => _dio.options.baseUrl;

  String wsUrl() {
    final root = baseUrl.replaceFirst('https://', 'wss://').replaceFirst('http://', 'ws://');
    return '$root/ws?token=${session.accessToken ?? ''}';
  }

  Future<bool> _tryRefresh() async {
    final refresh = session.refreshToken;
    if (refresh == null || refresh.isEmpty) return false;
    _refreshInFlight ??= _refresh(refresh);
    final result = await _refreshInFlight!;
    _refreshInFlight = null;
    return result;
  }

  Future<bool> _refresh(String refresh) async {
    try {
      final res = await _dio.post('/auth/refresh', data: {'refresh_token': refresh});
      final tokens = _map(res.data)['tokens'] as Map? ?? const {};
      final access = tokens['access_token'] as String?;
      final next = tokens['refresh_token'] as String?;
      if (access == null || next == null) return false;
      await session.saveTokens(access: access, refresh: next);
      return true;
    } catch (_) {
      await session.clear();
      return false;
    }
  }

  // --- Auth ---

  Future<Map<String, dynamic>> register({
    required String email,
    required String password,
    required String birthdate,
    String? phone,
  }) async {
    final res = await _dio.post('/auth/register', data: {
      'email': email,
      'password': password,
      'birthdate': birthdate,
      if (phone != null && phone.isNotEmpty) 'phone_number': phone,
    });
    await _persistSession(_map(res.data));
    return _map(res.data);
  }

  Future<Map<String, dynamic>> login({required String email, required String password}) async {
    final res = await _dio.post('/auth/login', data: {'email': email, 'password': password});
    await _persistSession(_map(res.data));
    return _map(res.data);
  }

  Future<void> _persistSession(Map<String, dynamic> data) async {
    final user = _map(data['user']);
    final tokens = _map(data['tokens']);
    final access = tokens['access_token'] as String?;
    final refresh = tokens['refresh_token'] as String?;
    if (access != null && refresh != null) {
      await session.saveTokens(
        access: access,
        refresh: refresh,
        userId: user['id'] as String?,
      );
    }
  }

  Future<void> logout() async {
    final refresh = session.refreshToken;
    try {
      if (refresh != null) {
        await _dio.post('/auth/logout', data: {'refresh_token': refresh});
      }
    } catch (_) {
      // Local sign-out must succeed even if the network does not.
    }
    await session.clear();
  }

  Future<void> changePassword(String current, String next) async {
    await _dio.post('/auth/change-password', data: {
      'current_password': current,
      'new_password': next,
    });
  }

  // --- Profile ---

  Future<ProfileModel> getProfile() async {
    final res = await _dio.get('/profile');
    return ProfileModel.fromJson(_map(_map(res.data)['profile']));
  }

  Future<ProfileModel> putProfile({
    required String displayName,
    required String gender,
    required String intent,
    String bio = '',
    String city = '',
    double? lat,
    double? lng,
    List<String> interests = const [],
    List<String> photoUrls = const [],
    String locationPrecision = 'city',
  }) async {
    final res = await _dio.put('/profile', data: {
      'display_name': displayName,
      'gender': gender,
      'intent': intent,
      'bio': bio,
      'city': city,
      if (lat != null) 'lat': lat,
      if (lng != null) 'lng': lng,
      'interests': interests,
      'photo_urls': photoUrls,
      'location_precision': locationPrecision,
    });
    return ProfileModel.fromJson(_map(_map(res.data)['profile']));
  }

  Future<ProfileModel> updateSettings({bool? ghostMode, String? locationPrecision}) async {
    final res = await _dio.patch('/profile/settings', data: {
      if (ghostMode != null) 'ghost_mode': ghostMode,
      if (locationPrecision != null) 'location_precision': locationPrecision,
    });
    return ProfileModel.fromJson(_map(_map(res.data)['profile']));
  }

  // --- Discovery & matching ---

  Future<({List<DiscoveryCard> cards, String nextCursor})> discovery({
    double? radiusKm,
    int? minAge,
    int? maxAge,
    String? intent,
    List<String> interests = const [],
    bool verifiedOnly = false,
    bool onlineOnly = false,
    String? cursor,
    int limit = 7,
  }) async {
    final res = await _dio.get('/discovery', queryParameters: {
      if (radiusKm != null) 'radius_km': radiusKm,
      if (minAge != null) 'min_age': minAge,
      if (maxAge != null) 'max_age': maxAge,
      if (intent != null && intent.isNotEmpty) 'intent': intent,
      if (interests.isNotEmpty) 'interests': interests.join(','),
      if (verifiedOnly) 'verified': 'true',
      if (onlineOnly) 'online': 'true',
      if (cursor != null && cursor.isNotEmpty) 'cursor': cursor,
      'limit': limit,
    });
    final data = _map(res.data);
    final cards = _list(data['data'])
        .map((e) => DiscoveryCard.fromJson(_map(e)))
        .toList(growable: false);
    return (cards: cards, nextCursor: data['next_cursor'] as String? ?? '');
  }

  Future<({bool matched, String conversationId, String matchId})> interact({
    required String targetId,
    required String action,
    String? note,
    required String idempotencyKey,
  }) async {
    final res = await _dio.post('/interactions', data: {
      'target_id': targetId,
      'action': action,
      if (note != null && note.isNotEmpty) 'note': note,
      'idempotency_key': idempotencyKey,
    });
    final data = _map(res.data);
    return (
      matched: data['matched'] as bool? ?? false,
      conversationId: data['conversation_id'] as String? ?? '',
      matchId: data['match_id'] as String? ?? '',
    );
  }

  Future<List<MatchModel>> matches() async {
    final res = await _dio.get('/matches');
    return _list(_map(res.data)['data'])
        .map((e) => MatchModel.fromJson(_map(e)))
        .toList(growable: false);
  }

  // --- Messaging ---

  Future<List<ConversationModel>> conversations() async {
    final res = await _dio.get('/conversations');
    return _list(_map(res.data)['data'])
        .map((e) => ConversationModel.fromJson(_map(e)))
        .toList(growable: false);
  }

  Future<({List<ChatMessage> messages, String nextCursor})> history(
    String conversationId, {
    int beforeSeq = 0,
    int limit = 30,
  }) async {
    final res = await _dio.get('/conversations/$conversationId/messages', queryParameters: {
      if (beforeSeq > 0) 'before_seq': beforeSeq,
      'limit': limit,
    });
    final data = _map(res.data);
    final messages = _list(data['data'])
        .map((e) => ChatMessage.fromJson(_map(e)))
        .toList(growable: false);
    return (messages: messages, nextCursor: data['next_cursor'] as String? ?? '');
  }

  Future<ChatMessage> sendMessage(
    String conversationId, {
    required String clientMsgId,
    required String body,
  }) async {
    final res = await _dio.post('/conversations/$conversationId/messages', data: {
      'client_msg_id': clientMsgId,
      'content_type': 'text',
      'body': body,
    });
    return ChatMessage.fromJson(_map(_map(res.data)['message']));
  }

  Future<({List<ChatMessage> messages, int lastSeq})> sync(
    String conversationId, {
    required int afterSeq,
  }) async {
    final res = await _dio.get('/messages/sync', queryParameters: {
      'conversation_id': conversationId,
      'after_seq': afterSeq,
    });
    final data = _map(res.data);
    final messages = _list(data['messages'])
        .map((e) => ChatMessage.fromJson(_map(e)))
        .toList(growable: false);
    return (messages: messages, lastSeq: (data['last_seq'] as num?)?.toInt() ?? afterSeq);
  }

  Future<void> markRead(String conversationId, int upToSeq) async {
    await _dio.post('/conversations/$conversationId/read', data: {'up_to_seq': upToSeq});
  }

  // --- Safety ---

  Future<SafetyReport> report({
    required String reportedId,
    required String reason,
    String notes = '',
    bool includeEvidence = false,
    String? conversationId,
  }) async {
    final res = await _dio.post('/safety/report', data: {
      'reported_id': reportedId,
      'reason': reason,
      if (notes.isNotEmpty) 'notes': notes,
      'include_evidence': includeEvidence,
      if (conversationId != null) 'conversation_id': conversationId,
    });
    return SafetyReport.fromJson(_map(_map(res.data)['report']));
  }

  Future<void> block(String userId) async {
    await _dio.post('/safety/block', data: {'user_id': userId});
  }

  Future<void> unblock(String userId) async {
    await _dio.delete('/safety/block/$userId');
  }

  Future<List<BlockedUser>> blockedUsers() async {
    final res = await _dio.get('/safety/blocked');
    return _list(_map(res.data)['data'])
        .map((e) => BlockedUser.fromJson(_map(e)))
        .toList(growable: false);
  }

  // --- Verification ---

  Future<void> submitVerification({required String selfieKey, required String idDocKey}) async {
    await _dio.post('/verification/submit', data: {
      'selfie_key': selfieKey,
      'id_doc_key': idDocKey,
    });
  }

  Future<Map<String, dynamic>?> verificationStatus() async {
    final res = await _dio.get('/verification/status');
    final sub = _map(res.data)['submission'];
    return sub == null ? null : _map(sub);
  }

  // --- Payments ---

  Future<CheckoutResult> checkout({
    required String tier,
    required String currency,
    required String idempotencyKey,
  }) async {
    final res = await _dio.post('/payments/checkout', data: {
      'tier': tier,
      'currency': currency,
      'idempotency_key': idempotencyKey,
    });
    return CheckoutResult.fromJson(_map(res.data));
  }

  Future<SubscriptionModel?> subscription() async {
    final res = await _dio.get('/payments/subscription');
    final sub = _map(res.data)['subscription'];
    return sub == null ? null : SubscriptionModel.fromJson(_map(sub));
  }

  Future<SubscriptionModel> cancelSubscription() async {
    final res = await _dio.post('/payments/cancel');
    return SubscriptionModel.fromJson(_map(_map(res.data)['subscription']));
  }

  Future<SubscriptionModel> restore({required String provider, required String receipt}) async {
    final res = await _dio.post('/payments/restore', data: {
      'provider': provider,
      'receipt': receipt,
    });
    return SubscriptionModel.fromJson(_map(_map(res.data)['subscription']));
  }

  // --- Account lifecycle ---

  Future<void> requestExport() async {
    await _dio.post('/account/export');
  }

  Future<void> pauseAccount() async {
    await _dio.post('/account/pause');
  }

  Future<void> resumeAccount() async {
    await _dio.post('/account/resume');
  }

  Future<void> deleteAccount(String password) async {
    await _dio.delete('/account', data: {'password': password});
  }

  // --- Helpers ---

  Map<String, dynamic> _map(dynamic raw) {
    if (raw is Map<String, dynamic>) return raw;
    if (raw is Map) return raw.cast<String, dynamic>();
    return const {};
  }

  List<dynamic> _list(dynamic raw) => raw is List ? raw : const [];
}

/// Wraps every call so screens can render a single, human error string.
Future<T> guard<T>(Future<T> Function() action) async {
  try {
    return await action();
  } on DioException catch (e) {
    throw _toApi(e);
  }
}

ApiException _toApi(DioException e) {
  final data = e.response?.data;
  if (data is Map && data['error'] is Map) {
    final err = (data['error'] as Map).cast<String, dynamic>();
    return ApiException(
      err['message'] as String? ?? 'Something went wrong.',
      code: err['code'] as String? ?? 'error',
      status: e.response?.statusCode,
    );
  }
  if (e.type == DioExceptionType.connectionError ||
      e.type == DioExceptionType.connectionTimeout ||
      e.type == DioExceptionType.receiveTimeout) {
    return ApiException(
      'You appear to be offline. Your changes will sync when you reconnect.',
      code: 'offline',
    );
  }
  return ApiException('Something went wrong. Please try again.', status: e.response?.statusCode);
}
