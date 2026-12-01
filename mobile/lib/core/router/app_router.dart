import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../presentation/screens/chat_screen.dart';
import '../../presentation/screens/connections_screen.dart';
import '../../presentation/screens/discover_screen.dart';
import '../../presentation/screens/match_screen.dart';
import '../../presentation/screens/membership_screen.dart';
import '../../presentation/screens/onboarding_screen.dart';
import '../../presentation/screens/profile_screen.dart';
import '../../presentation/screens/safety_screen.dart';
import '../../presentation/screens/settings_screen.dart';
import '../../presentation/screens/sign_in_screen.dart';
import '../../presentation/widgets/app_shell.dart';
import '../../state/auth_refresh.dart';

final routerProvider = Provider<GoRouter>((ref) {
  return GoRouter(
    initialLocation: '/discover',
    refreshListenable: authRefresh,
    redirect: (context, state) {
      final authenticated = authRefresh.value;
      final path = state.matchedLocation;
      final isPublic = path == '/signin';
      if (!authenticated && !isPublic) return '/signin';
      if (authenticated && isPublic) return '/discover';
      return null;
    },
    routes: [
      GoRoute(path: '/signin', builder: (context, state) => const SignInScreen()),
      GoRoute(path: '/onboarding', builder: (context, state) => const OnboardingScreen()),
      ShellRoute(
        builder: (context, state, child) => AppShell(
          location: state.matchedLocation,
          child: child,
        ),
        routes: [
          GoRoute(path: '/discover', builder: (context, state) => const DiscoverScreen()),
          GoRoute(path: '/connections', builder: (context, state) => const ConnectionsScreen()),
          GoRoute(path: '/me', builder: (context, state) => const MyProfileScreen()),
          GoRoute(path: '/settings', builder: (context, state) => const SettingsScreen()),
        ],
      ),
      GoRoute(path: '/profile', builder: (context, state) => const MemberProfileScreen()),
      GoRoute(path: '/chat', builder: (context, state) => const ChatScreen()),
      GoRoute(path: '/match', builder: (context, state) => const MatchCelebrationScreen()),
      GoRoute(path: '/safety', builder: (context, state) => const SafetyScreen()),
      GoRoute(path: '/membership', builder: (context, state) => const MembershipScreen()),
    ],
  );
});
