import 'package:flutter/foundation.dart';

import '../core/network/api_client.dart';
import '../core/storage/session_store.dart';
import '../data/models.dart';
import 'auth_refresh.dart';

class AuthController extends ChangeNotifier {
  AuthController(this.api, this.session);

  final Api api;
  final SessionStore session;

  bool ready = false;
  bool authenticated = false;
  bool busy = false;
  String? error;
  UserModel? user;

  Future<void> bootstrap() async {
    authenticated = session.isAuthenticated;
    ready = true;
    authRefresh.value = authenticated;
    notifyListeners();
    if (authenticated) {
      try {
        await api.getProfile();
      } catch (_) {
        // A stale profile is not a reason to force sign-out here; the session
        // interceptor decides whether the refresh token is still valid.
      }
    }
  }

  Future<bool> signIn(String email, String password) async {
    busy = true;
    error = null;
    notifyListeners();
    try {
      final data = await guard(() => api.login(email: email, password: password));
      user = UserModel.fromJson((data['user'] as Map).cast<String, dynamic>());
      authenticated = true;
      authRefresh.value = true;
      return true;
    } on ApiException catch (e) {
      error = e.message;
      return false;
    } finally {
      busy = false;
      notifyListeners();
    }
  }

  Future<bool> register({
    required String email,
    required String password,
    required String birthdate,
  }) async {
    busy = true;
    error = null;
    notifyListeners();
    try {
      final data = await guard(() => api.register(
            email: email,
            password: password,
            birthdate: birthdate,
          ));
      user = UserModel.fromJson((data['user'] as Map).cast<String, dynamic>());
      authenticated = true;
      authRefresh.value = true;
      return true;
    } on ApiException catch (e) {
      error = e.message;
      return false;
    } finally {
      busy = false;
      notifyListeners();
    }
  }

  Future<void> signOut() async {
    await api.logout();
    authenticated = false;
    user = null;
    authRefresh.value = false;
    notifyListeners();
  }

  Future<String?> completeOnboarding() async {
    await session.setOnboarded(true);
    return null;
  }
}
