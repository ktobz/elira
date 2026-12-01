import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:uuid/uuid.dart';

/// Tokens and the device identifier live in the platform keystore. The device
/// identifier binds refresh tokens server-side, so copying tokens to another
/// handset cannot mint a session.
class SessionStore {
  SessionStore(this._storage);

  final FlutterSecureStorage _storage;

  static const _kDeviceId = 'elira.device_id';
  static const _kAccess = 'elira.access_token';
  static const _kRefresh = 'elira.refresh_token';
  static const _kUserId = 'elira.user_id';
  static const _kOnboarded = 'elira.onboarded';

  String? accessToken;
  String? refreshToken;
  String? userId;
  String deviceId = '';
  bool onboarded = false;

  bool get isAuthenticated => accessToken != null;

  Future<void> init() async {
    deviceId = await _storage.read(key: _kDeviceId) ?? '';
    if (deviceId.isEmpty) {
      deviceId = const Uuid().v4();
      await _storage.write(key: _kDeviceId, value: deviceId);
    }
    accessToken = await _storage.read(key: _kAccess);
    refreshToken = await _storage.read(key: _kRefresh);
    userId = await _storage.read(key: _kUserId);
    onboarded = (await _storage.read(key: _kOnboarded)) == '1';
  }

  Future<void> saveTokens({
    required String access,
    required String refresh,
    String? userId,
  }) async {
    accessToken = access;
    refreshToken = refresh;
    if (userId != null) this.userId = userId;
    await _storage.write(key: _kAccess, value: access);
    await _storage.write(key: _kRefresh, value: refresh);
    if (this.userId != null) {
      await _storage.write(key: _kUserId, value: this.userId);
    }
  }

  Future<void> setOnboarded(bool value) async {
    onboarded = value;
    await _storage.write(key: _kOnboarded, value: value ? '1' : '0');
  }

  Future<void> clear() async {
    accessToken = null;
    refreshToken = null;
    userId = null;
    await _storage.delete(key: _kAccess);
    await _storage.delete(key: _kRefresh);
    await _storage.delete(key: _kUserId);
  }
}
