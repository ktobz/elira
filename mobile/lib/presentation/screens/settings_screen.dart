import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class SettingsScreen extends ConsumerStatefulWidget {
  const SettingsScreen({super.key});

  @override
  ConsumerState<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends ConsumerState<SettingsScreen> {
  ProfileModel? _profile;
  List<BlockedUser> _blocked = const [];
  Map<String, dynamic>? _verification;
  bool _loading = true;
  bool _busy = false;
  bool _paused = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final api = ref.read(apiProvider);
      final result = await guard(() async {
        ProfileModel? profile;
        try {
          profile = await api.getProfile();
        } on ApiException {
          profile = null;
        }
        final blocked = await api.blockedUsers();
        final verification = await api.verificationStatus();
        return (profile: profile, blocked: blocked, verification: verification);
      });
      if (!mounted) return;
      setState(() {
        _profile = result.profile;
        _blocked = result.blocked;
        _verification = result.verification;
        _loading = false;
      });
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.message;
        _loading = false;
      });
    }
  }

  Future<void> _setPrecision(String precision) async {
    setState(() => _busy = true);
    try {
      final updated = await guard(() => ref
          .read(apiProvider)
          .updateSettings(locationPrecision: precision));
      if (mounted) setState(() => _profile = updated);
    } on ApiException catch (e) {
      if (mounted) _snack(e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _toggleGhost(bool value) async {
    setState(() => _busy = true);
    try {
      final updated = await guard(() => ref.read(apiProvider).updateSettings(ghostMode: value));
      if (mounted) setState(() => _profile = updated);
    } on ApiException catch (e) {
      if (mounted) _snack(e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _unblock(BlockedUser user) async {
    try {
      await guard(() => ref.read(apiProvider).unblock(user.userId));
      setState(() => _blocked = _blocked.where((b) => b.userId != user.userId).toList());
    } on ApiException catch (e) {
      if (mounted) _snack(e.message);
    }
  }

  Future<void> _export() async {
    try {
      await guard(() => ref.read(apiProvider).requestExport());
      _snack('Export queued. Your archive will be ready within 48 hours.');
    } on ApiException catch (e) {
      if (mounted) _snack(e.message);
    }
  }

  Future<void> _pauseResume() async {
    try {
      if (_paused) {
        await guard(() => ref.read(apiProvider).resumeAccount());
        if (mounted) setState(() => _paused = false);
        _snack('Profile visible again.');
      } else {
        await guard(() => ref.read(apiProvider).pauseAccount());
        if (mounted) setState(() => _paused = true);
        _snack('Profile paused. Your data is untouched.');
      }
    } on ApiException catch (e) {
      if (mounted) _snack(e.message);
    }
  }

  Future<void> _delete() async {
    final controller = TextEditingController();
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: Tokens.surface,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(Tokens.radiusModal)),
        title: const Text('Delete your account'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              'Your profile hides immediately. After a 30-day cooling-off period we permanently remove your '
              'photos, messages and verification documents. Payment records are retained for seven years as law requires.',
            ),
            const SizedBox(height: 12),
            TextField(
              controller: controller,
              obscureText: true,
              decoration: const InputDecoration(labelText: 'Confirm your password'),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Keep my account')),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Delete', style: TextStyle(color: Tokens.error)),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await guard(() => ref.read(apiProvider).deleteAccount(controller.text));
      await ref.read(authProvider).signOut();
      if (mounted) context.go('/signin');
    } on ApiException catch (e) {
      if (mounted) _snack(e.message);
    }
  }

  void _snack(String message) {
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(message)));
  }

  String _verificationLabel() {
    final status = _verification?['status'] as String?;
    switch (status) {
      case 'approved':
        return 'Verified';
      case 'pending':
        return 'Review in progress';
      case 'rejected':
        return 'Needs attention';
      default:
        return 'Not verified';
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    if (_loading) {
      return const Center(child: CircularProgressIndicator(color: Tokens.accent));
    }
    final profile = _profile;
    return ListView(
      padding: const EdgeInsets.all(Tokens.spaceMd),
      children: [
        Text('Settings & privacy', style: theme.textTheme.titleLarge),
        const SizedBox(height: Tokens.spaceMd),
        if (_error != null) ...[
          ErrorBanner(message: _error!, onRetry: _load),
          const SizedBox(height: Tokens.spaceMd),
        ],
        const SectionLabel('Visibility'),
        const SizedBox(height: Tokens.spaceSm),
        _card(
          children: [
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              activeColor: Tokens.olive,
              value: profile?.ghostMode ?? false,
              onChanged: _busy ? null : _toggleGhost,
              title: const Text('Ghost mode'),
              subtitle: const Text('Hide your online status and presence from other members'),
            ),
            const Divider(),
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: const Text('Location precision'),
              subtitle: Text(
                profile?.locationPrecision == 'exact'
                    ? 'Exact distance shown'
                    : 'City only — distance is approximate',
              ),
            ),
            SegmentedButton<String>(
              segments: const [
                ButtonSegment(value: 'city', label: Text('City only')),
                ButtonSegment(value: 'exact', label: Text('Exact km')),
              ],
              selected: {profile?.locationPrecision ?? 'city'},
              onSelectionChanged: _busy ? null : (v) => _setPrecision(v.first),
            ),
          ],
        ),
        const SizedBox(height: Tokens.spaceMd),
        const SectionLabel('Trust'),
        const SizedBox(height: Tokens.spaceSm),
        _tile(
          icon: Icons.verified_user_outlined,
          title: 'Verification',
          subtitle: _verificationLabel(),
          onTap: () => context.go('/onboarding'),
        ),
        _tile(
          icon: Icons.auto_awesome_outlined,
          title: 'Membership',
          subtitle: 'Curated and Preferred tiers',
          onTap: () => context.push('/membership'),
        ),
        _tile(
          icon: Icons.shield_outlined,
          title: 'Safety centre',
          subtitle: 'Community standards, reporting, blocking',
          onTap: () => context.push('/safety', extra: const {'reported_id': ''}),
        ),
        const SizedBox(height: Tokens.spaceMd),
        const SectionLabel('Blocked members'),
        const SizedBox(height: Tokens.spaceSm),
        if (_blocked.isEmpty)
          Text('You have not blocked anyone.', style: theme.textTheme.bodySmall)
        else
          for (final user in _blocked)
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: AvatarCircle(url: user.photoUrl, radius: 20),
              title: Text(user.displayName),
              trailing: TextButton(onPressed: () => _unblock(user), child: const Text('Unblock')),
            ),
        const SizedBox(height: Tokens.spaceMd),
        const SectionLabel('Your data'),
        const SizedBox(height: Tokens.spaceSm),
        _tile(
          icon: Icons.download_outlined,
          title: 'Download my data',
          subtitle: 'A private archive, ready within 48 hours',
          onTap: _export,
        ),
        _tile(
          icon: Icons.pause_circle_outline,
          title: 'Pause profile',
          subtitle: 'Hide without deleting anything',
          onTap: _pauseResume,
        ),
        _tile(
          icon: Icons.delete_outline,
          title: 'Delete account',
          subtitle: '30-day cooling-off, then permanent removal',
          onTap: _delete,
          destructive: true,
        ),
        const SizedBox(height: Tokens.spaceMd),
        _tile(
          icon: Icons.logout,
          title: 'Sign out',
          subtitle: 'Revokes this device’s refresh token',
          onTap: () async {
            await ref.read(authProvider).signOut();
            if (mounted) context.go('/signin');
          },
        ),
        const SizedBox(height: Tokens.spaceMd),
        Center(
          child: Text('ELIRA · v1.0.0 · Made with intention',
              style: theme.textTheme.bodySmall?.copyWith(fontSize: 11)),
        ),
      ],
    );
  }

  Widget _card({required List<Widget> children}) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: Tokens.spaceMd),
      decoration: BoxDecoration(
        color: Tokens.surfaceCard,
        borderRadius: BorderRadius.circular(Tokens.radiusCard),
        border: Border.all(color: Tokens.stone),
      ),
      child: Column(children: children),
    );
  }

  Widget _tile({
    required IconData icon,
    required String title,
    required String subtitle,
    required VoidCallback onTap,
    bool destructive = false,
  }) {
    return Card(
      margin: const EdgeInsets.only(bottom: Tokens.spaceSm),
      color: Tokens.surfaceCard,
      elevation: 0,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(Tokens.radiusCard),
        side: const BorderSide(color: Tokens.stone),
      ),
      child: ListTile(
        onTap: onTap,
        leading: Icon(icon, color: destructive ? Tokens.error : Tokens.accent),
        title: Text(title, style: TextStyle(color: destructive ? Tokens.error : Tokens.ink)),
        subtitle: Text(subtitle),
        trailing: const Icon(Icons.chevron_right, color: Tokens.taupe),
      ),
    );
  }
}
