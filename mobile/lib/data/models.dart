class UserModel {
  const UserModel({
    required this.id,
    required this.email,
    required this.isVerified,
    required this.verificationTier,
    required this.status,
  });

  final String id;
  final String email;
  final bool isVerified;
  final String verificationTier;
  final String status;

  factory UserModel.fromJson(Map<String, dynamic> json) => UserModel(
        id: json['id'] as String? ?? '',
        email: json['email'] as String? ?? '',
        isVerified: json['is_verified'] as bool? ?? false,
        verificationTier: json['verification_tier'] as String? ?? 'none',
        status: json['status'] as String? ?? 'active',
      );
}

class ProfileModel {
  const ProfileModel({
    required this.userId,
    required this.displayName,
    required this.gender,
    required this.intent,
    required this.bio,
    required this.city,
    required this.locationPrecision,
    required this.ghostMode,
    required this.interests,
    required this.photoUrls,
    this.lat,
    this.lng,
  });

  final String userId;
  final String displayName;
  final String gender;
  final String intent;
  final String bio;
  final String city;
  final String locationPrecision;
  final bool ghostMode;
  final List<String> interests;
  final List<String> photoUrls;
  final double? lat;
  final double? lng;

  factory ProfileModel.fromJson(Map<String, dynamic> json) => ProfileModel(
        userId: json['user_id'] as String? ?? '',
        displayName: json['display_name'] as String? ?? '',
        gender: json['gender'] as String? ?? '',
        intent: json['intent'] as String? ?? '',
        bio: json['bio'] as String? ?? '',
        city: json['city'] as String? ?? '',
        locationPrecision: json['location_precision'] as String? ?? 'city',
        ghostMode: json['ghost_mode'] as bool? ?? false,
        interests: _stringList(json['interests']),
        photoUrls: _stringList(json['photo_urls']),
        lat: (json['lat'] as num?)?.toDouble(),
        lng: (json['lng'] as num?)?.toDouble(),
      );
}

class DiscoveryCard {
  const DiscoveryCard({
    required this.userId,
    required this.displayName,
    required this.age,
    required this.city,
    required this.intent,
    required this.bio,
    required this.distanceKm,
    required this.verified,
    required this.online,
    required this.interests,
    required this.photoUrls,
  });

  final String userId;
  final String displayName;
  final int age;
  final String city;
  final String intent;
  final String bio;
  final double distanceKm;
  final bool verified;
  final bool online;
  final List<String> interests;
  final List<String> photoUrls;

  String get primaryPhoto => photoUrls.isNotEmpty ? photoUrls.first : '';
  String get distanceLabel => distanceKm < 1
      ? 'Less than 1 km away'
      : '${distanceKm.toStringAsFixed(0)} km away';

  factory DiscoveryCard.fromJson(Map<String, dynamic> json) => DiscoveryCard(
        userId: json['user_id'] as String? ?? '',
        displayName: json['display_name'] as String? ?? '',
        age: (json['age'] as num?)?.toInt() ?? 0,
        city: json['city'] as String? ?? '',
        intent: _humanIntent(json['intent'] as String? ?? ''),
        bio: json['bio'] as String? ?? '',
        distanceKm: (json['distance_km'] as num?)?.toDouble() ?? 0,
        verified: json['verified'] as bool? ?? false,
        online: json['online'] as bool? ?? false,
        interests: _stringList(json['interests']),
        photoUrls: _stringList(json['photo_urls']),
      );
}

class MatchModel {
  const MatchModel({
    required this.id,
    required this.otherUserId,
    required this.displayName,
    required this.photoUrl,
    required this.matchedAt,
    required this.expiresAt,
    required this.status,
    required this.conversationId,
  });

  final String id;
  final String otherUserId;
  final String displayName;
  final String photoUrl;
  final DateTime matchedAt;
  final DateTime expiresAt;
  final String status;
  final String conversationId;

  Duration get remaining => expiresAt.difference(DateTime.now().toUtc());

  factory MatchModel.fromJson(Map<String, dynamic> json) => MatchModel(
        id: json['id'] as String? ?? '',
        otherUserId: json['other_user_id'] as String? ?? '',
        displayName: json['display_name'] as String? ?? '',
        photoUrl: json['photo_url'] as String? ?? '',
        matchedAt: _date(json['matched_at']),
        expiresAt: _date(json['expires_at']),
        status: json['status'] as String? ?? 'active',
        conversationId: json['conversation_id'] as String? ?? '',
      );
}

class ConversationModel {
  const ConversationModel({
    required this.id,
    required this.otherUserId,
    required this.displayName,
    required this.photoUrl,
    required this.lastSeq,
    required this.unreadCount,
    required this.lastMessage,
    required this.expiresAt,
    required this.status,
    this.lastMessageAt,
  });

  final String id;
  final String otherUserId;
  final String displayName;
  final String photoUrl;
  final int lastSeq;
  final int unreadCount;
  final String lastMessage;
  final DateTime expiresAt;
  final String status;
  final DateTime? lastMessageAt;

  factory ConversationModel.fromJson(Map<String, dynamic> json) => ConversationModel(
        id: json['id'] as String? ?? '',
        otherUserId: json['other_user_id'] as String? ?? '',
        displayName: json['display_name'] as String? ?? '',
        photoUrl: json['photo_url'] as String? ?? '',
        lastSeq: (json['last_seq'] as num?)?.toInt() ?? 0,
        unreadCount: (json['unread_count'] as num?)?.toInt() ?? 0,
        lastMessage: json['last_message'] as String? ?? '',
        expiresAt: _date(json['expires_at']),
        status: json['status'] as String? ?? 'active',
        lastMessageAt: json['last_message_at'] == null ? null : _date(json['last_message_at']),
      );
}

class ChatMessage {
  const ChatMessage({
    required this.id,
    required this.conversationId,
    required this.senderId,
    required this.clientMsgId,
    required this.seq,
    required this.contentType,
    required this.body,
    required this.createdAt,
    this.mediaUrl = '',
    this.deliveredAt,
    this.readAt,
    this.pending = false,
    this.failed = false,
  });

  final String id;
  final String conversationId;
  final String senderId;
  final String clientMsgId;
  final int seq;
  final String contentType;
  final String body;
  final String mediaUrl;
  final DateTime createdAt;
  final DateTime? deliveredAt;
  final DateTime? readAt;
  final bool pending;
  final bool failed;

  ChatMessage copyWith({bool? pending, bool? failed, int? seq, String? id}) => ChatMessage(
        id: id ?? this.id,
        conversationId: conversationId,
        senderId: senderId,
        clientMsgId: clientMsgId,
        seq: seq ?? this.seq,
        contentType: contentType,
        body: body,
        mediaUrl: mediaUrl,
        createdAt: createdAt,
        deliveredAt: deliveredAt,
        readAt: readAt,
        pending: pending ?? this.pending,
        failed: failed ?? this.failed,
      );

  factory ChatMessage.fromJson(Map<String, dynamic> json) => ChatMessage(
        id: json['id'] as String? ?? '',
        conversationId: json['conversation_id'] as String? ?? '',
        senderId: json['sender_id'] as String? ?? '',
        clientMsgId: json['client_msg_id'] as String? ?? '',
        seq: (json['seq'] as num?)?.toInt() ?? 0,
        contentType: json['content_type'] as String? ?? 'text',
        body: json['body'] as String? ?? '',
        mediaUrl: json['media_url'] as String? ?? '',
        createdAt: _date(json['created_at']),
        deliveredAt: json['delivered_at'] == null ? null : _date(json['delivered_at']),
        readAt: json['read_at'] == null ? null : _date(json['read_at']),
      );
}

class SubscriptionModel {
  const SubscriptionModel({
    required this.id,
    required this.tier,
    required this.status,
    required this.provider,
    required this.currency,
    required this.priceMinor,
    required this.currentPeriodEnd,
    required this.cancelAtPeriodEnd,
  });

  final String id;
  final String tier;
  final String status;
  final String provider;
  final String currency;
  final int priceMinor;
  final DateTime currentPeriodEnd;
  final bool cancelAtPeriodEnd;

  String get priceLabel {
    final amount = priceMinor / 100;
    return currency == 'NGN'
        ? '₦${amount.toStringAsFixed(0)}'
        : '\$${amount.toStringAsFixed(2)}';
  }

  factory SubscriptionModel.fromJson(Map<String, dynamic> json) => SubscriptionModel(
        id: json['id'] as String? ?? '',
        tier: json['tier'] as String? ?? 'essential',
        status: json['status'] as String? ?? 'active',
        provider: json['provider'] as String? ?? '',
        currency: json['currency'] as String? ?? 'USD',
        priceMinor: (json['price_minor'] as num?)?.toInt() ?? 0,
        currentPeriodEnd: _date(json['current_period_end']),
        cancelAtPeriodEnd: json['cancel_at_period_end'] as bool? ?? false,
      );
}

class CheckoutResult {
  const CheckoutResult({
    required this.reference,
    required this.amountMinor,
    required this.currency,
    required this.authorizationUrl,
  });

  final String reference;
  final int amountMinor;
  final String currency;
  final String authorizationUrl;

  factory CheckoutResult.fromJson(Map<String, dynamic> json) {
    final payment = (json['payment'] as Map?)?.cast<String, dynamic>() ?? const {};
    return CheckoutResult(
      reference: payment['reference'] as String? ?? '',
      amountMinor: (payment['amount_minor'] as num?)?.toInt() ?? 0,
      currency: payment['currency'] as String? ?? 'USD',
      authorizationUrl: json['authorization_url'] as String? ?? '',
    );
  }
}

class SafetyReport {
  const SafetyReport({
    required this.id,
    required this.severity,
    required this.slaDeadline,
    required this.evidenceIncluded,
  });

  final String id;
  final String severity;
  final DateTime slaDeadline;
  final bool evidenceIncluded;

  factory SafetyReport.fromJson(Map<String, dynamic> json) => SafetyReport(
        id: json['id'] as String? ?? '',
        severity: json['severity'] as String? ?? 'normal',
        slaDeadline: _date(json['sla_deadline']),
        evidenceIncluded: json['evidence_included'] as bool? ?? false,
      );
}

class BlockedUser {
  const BlockedUser({required this.userId, required this.displayName, required this.photoUrl});

  final String userId;
  final String displayName;
  final String photoUrl;

  factory BlockedUser.fromJson(Map<String, dynamic> json) => BlockedUser(
        userId: json['user_id'] as String? ?? '',
        displayName: json['display_name'] as String? ?? '',
        photoUrl: json['photo_url'] as String? ?? '',
      );
}

List<String> _stringList(dynamic raw) {
  if (raw is List) return raw.map((e) => e.toString()).toList();
  return const [];
}

DateTime _date(dynamic raw) {
  if (raw is String) return DateTime.tryParse(raw)?.toLocal() ?? DateTime.now();
  return DateTime.now();
}

String _humanIntent(String raw) {
  switch (raw) {
    case 'long_term':
      return 'Seeking a long-term life partner';
    case 'short_term':
      return 'Open to something casual';
    case 'friendship':
      return 'Seeking genuine friendship';
    default:
      return raw.isEmpty ? 'Open to connection' : raw;
  }
}
