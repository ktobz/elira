import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';

class AppShell extends StatelessWidget {
  const AppShell({super.key, required this.child, required this.location});

  final Widget child;
  final String location;

  static const _destinations = [
    (path: '/discover', icon: Icons.explore_outlined, active: Icons.explore, label: 'Discover'),
    (path: '/connections', icon: Icons.forum_outlined, active: Icons.forum, label: 'Connections'),
    (path: '/me', icon: Icons.person_outline, active: Icons.person, label: 'Profile'),
    (path: '/settings', icon: Icons.tune_outlined, active: Icons.tune, label: 'Settings'),
  ];

  int get _index {
    for (var i = 0; i < _destinations.length; i++) {
      if (location.startsWith(_destinations[i].path)) return i;
    }
    return 0;
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(child: child),
      bottomNavigationBar: Container(
        decoration: const BoxDecoration(
          border: Border(top: BorderSide(color: Tokens.stoneSoft)),
        ),
        child: NavigationBar(
          height: 68,
          backgroundColor: Tokens.surface,
          indicatorColor: Tokens.oliveSurface,
          selectedIndex: _index,
          onDestinationSelected: (i) => context.go(_destinations[i].path),
          destinations: [
            for (final d in _destinations)
              NavigationDestination(
                icon: Icon(d.icon),
                selectedIcon: Icon(d.active, color: Tokens.ink),
                label: d.label,
              ),
          ],
        ),
      ),
    );
  }
}
