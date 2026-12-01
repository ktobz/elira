import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class MemberProfileScreen extends ConsumerStatefulWidget {
  const MemberProfileScreen({super.key});

  @override
  ConsumerState<MemberProfileScreen> createState() => _MemberProfileScreenState();
}

class _MemberProfileScreenState extends ConsumerState<MemberProfileScreen> {
  bool _busy = false;

  Future<void> _act(DiscoveryCard card, String action) async {
    setState(() => _busy = true);
    try {
      final result = await guard(() => ref.read(apiProvider).interact(
            targetId: card.userId,
            action: action,
            idempotencyKey: 'profile-${card.userId}-$action-${DateTime.now().millisecondsSinceEpoch}',
          ));
      if (!mounted) return;
      if (result.matched) {
        context.pushReplacement('/match', extra: {
          'conversation_id': result.conversationId,
          'name': card.displayName,
          'photo': card.primaryPhoto,
          'other_user_id': card.userId,
        });
      } else {
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(
          content: Text(action == 'pass' ? 'Not for you. Onward.' : 'Your interest was sent.'),
        ));
      }
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.message)));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final card = GoRouterState.of(context).extra as DiscoveryCard?;
    if (card == null) {
      return const Scaffold(body: Center(child: Text('Profile unavailable')));
    }
    final theme = Theme.of(context);
    final photos = card.photoUrls.isEmpty ? [''] : card.photoUrls;

    return Scaffold(
      appBar: AppBar(
        actions: [
          IconButton(
            tooltip: 'Report or block',
            onPressed: () => context.push('/safety', extra: {
              'reported_id': card.userId,
              'name': card.displayName,
            }),
            icon: const Icon(Icons.shield_outlined),
          ),
        ],
      ),
      body: Column(
        children: [
          Expanded(
            child: ListView(
              padding: const EdgeInsets.fromLTRB(Tokens.spaceMd, 0, Tokens.spaceMd, Tokens.spaceMd),
              children: [
                SizedBox(
                  height: 460,
                  child: PageView(
                    children: [
                      for (final photo in photos)
                        ClipRRect(
                          borderRadius: BorderRadius.circular(Tokens.radiusCard),
                          child: photo.isEmpty
                              ? Container(color: Tokens.stoneSoft)
                              : CachedNetworkImage(
                                  imageUrl: photo,
                                  fit: BoxFit.cover,
                                  memCacheWidth: 900,
                                  placeholder: (_, __) => Container(color: Tokens.stoneSoft),
                                  errorWidget: (_, __, ___) => Container(color: Tokens.stoneSoft),
                                ),
                        ),
                    ],
                  ),
                ),
                const SizedBox(height: Tokens.spaceLg),
                Row(
                  children: [
                    Text('${card.displayName}, ${card.age}', style: theme.textTheme.displayMedium),
                    const SizedBox(width: Tokens.spaceSm),
                    if (card.verified) const VerifiedBadge(),
                  ],
                ),
                const SizedBox(height: 4),
                Text('${card.intent} · ${card.city} · ${card.distanceLabel}',
                    style: theme.textTheme.bodySmall),
                if (card.online) ...[
                  const SizedBox(height: 6),
                  const Row(
                    children: [
                      Icon(Icons.circle, size: 8, color: Tokens.olive),
                      SizedBox(width: 6),
                      Text('Active now', style: TextStyle(color: Tokens.olive, fontSize: 12)),
                    ],
                  ),
                ],
                const SizedBox(height: Tokens.spaceLg),
                const SectionLabel('About'),
                const SizedBox(height: Tokens.spaceSm),
                Text(card.bio.isEmpty ? 'No bio yet.' : card.bio,
                    style: theme.textTheme.bodyMedium?.copyWith(height: 1.6)),
                if (card.interests.isNotEmpty) ...[
                  const SizedBox(height: Tokens.spaceLg),
                  const SectionLabel('Resonance'),
                  const SizedBox(height: Tokens.spaceSm),
                  Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      for (final interest in card.interests)
                        Chip(label: Text(interest), side: const BorderSide(color: Tokens.stone)),
                    ],
                  ),
                ],
                const SizedBox(height: Tokens.spaceLg),
                Container(
                  padding: const EdgeInsets.all(Tokens.spaceMd),
                  decoration: BoxDecoration(
                    color: Tokens.surfaceCard,
                    borderRadius: BorderRadius.circular(Tokens.radiusCard),
                    border: Border.all(color: Tokens.stone),
                  ),
                  child: Row(
                    children: [
                      const Icon(Icons.shield_outlined, color: Tokens.olive),
                      const SizedBox(width: Tokens.spaceSm),
                      Expanded(
                        child: Text(
                          'Verified members only. Report anything that feels off — '
                          'our safety team reviews severe reports within the hour.',
                          style: theme.textTheme.bodySmall,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          Container(
            padding: const EdgeInsets.all(Tokens.spaceMd),
            decoration: const BoxDecoration(
              color: Tokens.surface,
              border: Border(top: BorderSide(color: Tokens.stoneSoft)),
            ),
            child: Row(
              children: [
                Expanded(
                  child: PillButton(
                    label: 'Pass',
                    secondary: true,
                    onPressed: _busy ? null : () => _act(card, 'pass'),
                  ),
                ),
                const SizedBox(width: Tokens.spaceSm),
                Expanded(
                  flex: 2,
                  child: PillButton(
                    label: 'Like',
                    icon: Icons.favorite_border,
                    loading: _busy,
                    onPressed: () => _act(card, 'like'),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class MyProfileScreen extends ConsumerStatefulWidget {
  const MyProfileScreen({super.key});

  @override
  ConsumerState<MyProfileScreen> createState() => _MyProfileScreenState();
}

class _MyProfileScreenState extends ConsumerState<MyProfileScreen> {
  ProfileModel? _profile;
  bool _loading = true;
  bool _editing = false;
  bool _busy = false;
  String? _error;

  final _name = TextEditingController();
  final _city = TextEditingController();
  final _bio = TextEditingController();
  final _interests = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _name.dispose();
    _city.dispose();
    _bio.dispose();
    _interests.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final profile = await guard(() => ref.read(apiProvider).getProfile());
      if (!mounted) return;
      _name.text = profile.displayName;
      _city.text = profile.city;
      _bio.text = profile.bio;
      _interests.text = profile.interests.join(', ');
      setState(() {
        _profile = profile;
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

  Future<void> _save() async {
    final current = _profile;
    if (current == null) return;
    setState(() => _busy = true);
    try {
      final updated = await guard(() => ref.read(apiProvider).putProfile(
            displayName: _name.text.trim(),
            gender: current.gender,
            intent: current.intent,
            bio: _bio.text.trim(),
            city: _city.text.trim(),
            lat: current.lat,
            lng: current.lng,
            interests: _interests.text.split(',').map((e) => e.trim()).where((e) => e.isNotEmpty).toList(),
            photoUrls: current.photoUrls,
            locationPrecision: current.locationPrecision,
          ));
      if (!mounted) return;
      setState(() {
        _profile = updated;
        _editing = false;
      });
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.message)));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    if (_loading) {
      return const Center(child: CircularProgressIndicator(color: Tokens.accent));
    }
    if (_profile == null) {
      return EmptyState(
        icon: Icons.person_outline,
        title: 'Your profile is waiting',
        body: _error ?? 'Complete your profile so members can meet the real you.',
        action: PillButton(
          label: 'Complete onboarding',
          onPressed: () => context.go('/onboarding'),
        ),
      );
    }
    final profile = _profile!;
    return ListView(
      padding: const EdgeInsets.all(Tokens.spaceMd),
      children: [
        Row(
          children: [
            Expanded(child: Text('My profile', style: theme.textTheme.titleLarge)),
            TextButton(
              onPressed: () => setState(() => _editing = !_editing),
              child: Text(_editing ? 'Cancel' : 'Edit'),
            ),
          ],
        ),
        const SizedBox(height: Tokens.spaceSm),
        if (_editing) ...[
          TextField(controller: _name, decoration: const InputDecoration(labelText: 'Name')),
          const SizedBox(height: Tokens.spaceSm),
          TextField(controller: _city, decoration: const InputDecoration(labelText: 'City')),
          const SizedBox(height: Tokens.spaceSm),
          TextField(
            controller: _bio,
            maxLines: 4,
            maxLength: 1000,
            decoration: const InputDecoration(labelText: 'About you'),
          ),
          TextField(
            controller: _interests,
            decoration: const InputDecoration(labelText: 'Interests (comma separated)'),
          ),
          const SizedBox(height: Tokens.spaceMd),
          PillButton(label: 'Save profile', loading: _busy, onPressed: _save),
        ] else ...[
          Container(
            padding: const EdgeInsets.all(Tokens.spaceMd),
            decoration: BoxDecoration(
              color: Tokens.surfaceCard,
              borderRadius: BorderRadius.circular(Tokens.radiusCard),
              border: Border.all(color: Tokens.stone),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Text(profile.displayName, style: theme.textTheme.displayMedium),
                    const SizedBox(width: Tokens.spaceSm),
                    const VerifiedBadge(),
                  ],
                ),
                const SizedBox(height: 4),
                Text('${profile.city} · ${profile.intent.replaceAll('_', ' ')}',
                    style: theme.textTheme.bodySmall),
                const SizedBox(height: Tokens.spaceMd),
                Text(profile.bio.isEmpty ? 'Add a few lines about yourself.' : profile.bio,
                    style: theme.textTheme.bodyMedium?.copyWith(height: 1.6)),
                if (profile.interests.isNotEmpty) ...[
                  const SizedBox(height: Tokens.spaceMd),
                  Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      for (final i in profile.interests)
                        Chip(label: Text(i), side: const BorderSide(color: Tokens.stone)),
                    ],
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(height: Tokens.spaceMd),
          _tile(
            icon: Icons.auto_awesome_outlined,
            title: 'Membership',
            subtitle: 'Curated and Preferred tiers',
            onTap: () => context.push('/membership'),
          ),
          _tile(
            icon: Icons.verified_user_outlined,
            title: 'Verification',
            subtitle: 'Your trust badge and documents',
            onTap: () => context.push('/settings'),
          ),
          _tile(
            icon: Icons.shield_outlined,
            title: 'Safety centre',
            subtitle: 'Report, block and community standards',
            onTap: () => context.push('/safety', extra: const {'reported_id': ''}),
          ),
        ],
      ],
    );
  }

  Widget _tile({
    required IconData icon,
    required String title,
    required String subtitle,
    required VoidCallback onTap,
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
        leading: Icon(icon, color: Tokens.accent),
        title: Text(title),
        subtitle: Text(subtitle),
        trailing: const Icon(Icons.chevron_right, color: Tokens.taupe),
      ),
    );
  }
}
