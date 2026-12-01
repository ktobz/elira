import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:uuid/uuid.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';
import '../widgets/editorial_card.dart';

class DiscoverScreen extends ConsumerStatefulWidget {
  const DiscoverScreen({super.key});

  @override
  ConsumerState<DiscoverScreen> createState() => _DiscoverScreenState();
}

class _DiscoverScreenState extends ConsumerState<DiscoverScreen> {
  List<DiscoveryCard> _cards = const [];
  int _index = 0;
  bool _loading = true;
  bool _acting = false;
  String? _error;

  double _radius = 25;
  int _minAge = 18;
  int _maxAge = 45;
  bool _verifiedOnly = false;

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
      final result = await guard(() => ref.read(apiProvider).discovery(
            radiusKm: _radius,
            minAge: _minAge,
            maxAge: _maxAge,
            verifiedOnly: _verifiedOnly,
            limit: 7,
          ));
      if (!mounted) return;
      setState(() {
        _cards = result.cards;
        _index = 0;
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

  Future<void> _act(DiscoveryCard card, String action) async {
    if (_acting) return;
    setState(() => _acting = true);
    try {
      final result = await guard(() => ref.read(apiProvider).interact(
            targetId: card.userId,
            action: action,
            idempotencyKey: const Uuid().v4(),
          ));
      if (!mounted) return;
      setState(() => _index++);
      if (result.matched && result.conversationId.isNotEmpty) {
        context.push('/match', extra: {
          'conversation_id': result.conversationId,
          'name': card.displayName,
          'photo': card.primaryPhoto,
          'other_user_id': card.userId,
        });
      }
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.message)));
    } finally {
      if (mounted) setState(() => _acting = false);
    }
  }

  Future<void> _openFilters() async {
    var radius = _radius;
    var minAge = _minAge.toDouble();
    var maxAge = _maxAge.toDouble();
    var verifiedOnly = _verifiedOnly;
    final applied = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      backgroundColor: Tokens.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(Tokens.radiusModal)),
      ),
      builder: (context) => StatefulBuilder(
        builder: (context, setSheet) => Padding(
          padding: EdgeInsets.only(
            left: Tokens.spaceLg,
            right: Tokens.spaceLg,
            top: Tokens.spaceLg,
            bottom: MediaQuery.of(context).viewInsets.bottom + Tokens.spaceLg,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text('Refine your introductions',
                      style: Theme.of(context).textTheme.titleLarge),
                  IconButton(
                    onPressed: () => Navigator.pop(context, false),
                    icon: const Icon(Icons.close),
                  ),
                ],
              ),
              const SizedBox(height: Tokens.spaceMd),
              Text('Distance · ${radius.toStringAsFixed(0)} km',
                  style: Theme.of(context).textTheme.labelLarge),
              Slider(
                value: radius,
                min: 1,
                max: 100,
                divisions: 99,
                activeColor: Tokens.accent,
                onChanged: (v) => setSheet(() => radius = v),
              ),
              Text('Age · ${minAge.toStringAsFixed(0)} to ${maxAge.toStringAsFixed(0)}',
                  style: Theme.of(context).textTheme.labelLarge),
              RangeSlider(
                values: RangeValues(minAge, maxAge),
                min: 18,
                max: 80,
                divisions: 62,
                activeColor: Tokens.accent,
                labels: RangeLabels(minAge.toStringAsFixed(0), maxAge.toStringAsFixed(0)),
                onChanged: (v) => setSheet(() {
                  minAge = v.start;
                  maxAge = v.end;
                }),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Verified members only'),
                subtitle: const Text('Only show members who passed ID verification'),
                value: verifiedOnly,
                activeColor: Tokens.olive,
                onChanged: (v) => setSheet(() => verifiedOnly = v),
              ),
              const SizedBox(height: Tokens.spaceMd),
              PillButton(
                label: 'Apply filters',
                onPressed: () => Navigator.pop(context, true),
              ),
            ],
          ),
        ),
      ),
    );
    if (applied == true) {
      _radius = radius;
      _minAge = minAge.round();
      _maxAge = maxAge.round();
      _verifiedOnly = verifiedOnly;
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: Tokens.spaceMd),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: Tokens.spaceMd, bottom: Tokens.spaceSm),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Discover', style: theme.textTheme.titleLarge),
                      Text('Seven curated introductions · today',
                          style: theme.textTheme.bodySmall),
                    ],
                  ),
                ),
                IconButton(
                  onPressed: _openFilters,
                  tooltip: 'Filters',
                  icon: const Icon(Icons.tune),
                ),
                IconButton(
                  onPressed: () => context.push('/membership'),
                  tooltip: 'Membership',
                  icon: const Icon(Icons.auto_awesome_outlined),
                ),
              ],
            ),
          ),
          Expanded(child: _body(theme)),
          const SizedBox(height: Tokens.spaceSm),
        ],
      ),
    );
  }

  Widget _body(ThemeData theme) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator(color: Tokens.accent));
    }
    if (_error != null) {
      return Center(child: ErrorBanner(message: _error!, onRetry: _load));
    }
    if (_index >= _cards.length) {
      return EmptyState(
        icon: Icons.explore_outlined,
        title: 'That is today’s set',
        body: 'We introduce a small number of considered matches each day. '
            'Widen your filters or return tomorrow — new members join nightly.',
        action: PillButton(label: 'Widen filters', secondary: true, onPressed: _openFilters),
      );
    }
    final card = _cards[_index];
    return EditorialCard(
      card: card,
      onTap: () => context.push('/profile', extra: card),
      onPass: _acting ? () {} : () => _act(card, 'pass'),
      onLike: _acting ? () {} : () => _act(card, 'like'),
      onSuperLike: _acting ? null : () => _act(card, 'super_like'),
    );
  }
}
