import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/network/api_client.dart';
import '../core/outbox/outbox.dart';
import '../core/storage/session_store.dart';
import 'auth_controller.dart';

final sessionStoreProvider = Provider<SessionStore>((ref) {
  throw UnimplementedError('SessionStore must be overridden in main()');
});

final apiProvider = Provider<Api>((ref) => Api(ref.watch(sessionStoreProvider)));

final outboxProvider = Provider<Outbox>((ref) => Outbox());

final authProvider = ChangeNotifierProvider<AuthController>((ref) {
  final controller = AuthController(ref.watch(apiProvider), ref.watch(sessionStoreProvider));
  controller.bootstrap();
  return controller;
});
