import 'package:flutter/foundation.dart';

/// Bridges Riverpod state to go_router's refreshListenable.
final ValueNotifier<bool> authRefresh = ValueNotifier<bool>(false);
