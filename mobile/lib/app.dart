import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'core/router/app_router.dart';
import 'core/theme/tokens.dart';
import 'state/providers.dart';

class EliraApp extends ConsumerWidget {
  const EliraApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final auth = ref.watch(authProvider);
    if (!auth.ready) {
      return MaterialApp(
        theme: Tokens.theme(),
        debugShowCheckedModeBanner: false,
        home: const Scaffold(
          body: Center(child: CircularProgressIndicator(color: Tokens.accent)),
        ),
      );
    }
    return MaterialApp.router(
      title: 'ELIRA',
      debugShowCheckedModeBanner: false,
      theme: Tokens.theme(),
      routerConfig: ref.watch(routerProvider),
    );
  }
}
