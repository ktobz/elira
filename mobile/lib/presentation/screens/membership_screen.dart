import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:uuid/uuid.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class MembershipScreen extends ConsumerStatefulWidget {
  const MembershipScreen({super.key});

  @override
  ConsumerState<MembershipScreen> createState() => _MembershipScreenState();
}

class _MembershipScreenState extends ConsumerState<MembershipScreen> {
  String _currency = 'USD';
  SubscriptionModel? _subscription;
  bool _loading = true;
  bool _busy = false;
  String? _error;

  static const _tiers = [
    (
      code: 'essential',
      name: 'Essential',
      usd: 'Free',
      ngn: 'Free',
      tagline: 'A considered start',
      features: [
        'Seven curated introductions daily',
        'Standard filters',
        'Verified-member safety',
        'Messaging with mutual matches',
      ],
    ),
    (
      code: 'curated',
      name: 'Curated',
      usd: '\$29 / month',
      ngn: '₦25,000 / month',
      tagline: 'More room to choose',
      features: [
        'Unlimited notes',
        'Advanced resonance filters',
        'Quiet read receipts',
        'Priority verification review',
      ],
    ),
    (
      code: 'preferred',
      name: 'Preferred',
      usd: '\$59 / month',
      ngn: '₦50,000 / month',
      tagline: 'The full ELIRA experience',
      features: [
        'Everything in Curated',
        'Dedicated concierge',
        'Lagos & Paris private salons',
        'Editorial profile boost',
      ],
    ),
  ];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final sub = await guard(() => ref.read(apiProvider).subscription());
      if (!mounted) return;
      setState(() {
        _subscription = sub;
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

  Future<void> _checkout(String tier) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final result = await guard(() => ref.read(apiProvider).checkout(
            tier: tier,
            currency: _currency,
            idempotencyKey: const Uuid().v4(),
          ));
      if (!mounted) return;
      final launched = await launchUrl(
        Uri.parse(result.authorizationUrl),
        mode: LaunchMode.externalApplication,
      );
      if (!mounted) return;
      await showDialog<void>(
        context: context,
        builder: (context) => AlertDialog(
          backgroundColor: Tokens.surface,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(Tokens.radiusModal),
          ),
          title: const Text('Secure checkout'),
          content: Text(
            launched
                ? 'Finish payment in the secure window. Membership activates as soon as the provider confirms it. '
                    'Reference: ${result.reference}'
                : 'Reference ${result.reference}. Open the host page in a browser to complete payment.',
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(context), child: const Text('Done')),
          ],
        ),
      );
      await _load();
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() => _error = e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _restore() async {
    final controller = TextEditingController();
    final receipt = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: Tokens.surface,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(Tokens.radiusModal),
        ),
        title: const Text('Restore purchases'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text(
              'Paste the receipt from the App Store or Google Play, or your sandbox receipt for testing.',
            ),
            const SizedBox(height: 12),
            TextField(
              controller: controller,
              decoration: const InputDecoration(labelText: 'Receipt'),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
          TextButton(
            onPressed: () => Navigator.pop(context, controller.text.trim()),
            child: const Text('Restore'),
          ),
        ],
      ),
    );
    if (receipt == null || receipt.isEmpty) return;
    setState(() => _busy = true);
    try {
      final sub = await guard(() => ref.read(apiProvider).restore(
            provider: 'mock',
            receipt: receipt,
          ));
      if (!mounted) return;
      setState(() => _subscription = sub);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('${sub.tier} membership restored.')),
      );
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.message)));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _cancel() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: Tokens.surface,
        title: const Text('Cancel membership?'),
        content: const Text(
          'Your benefits stay active until the end of the billing period. You can resume before then.',
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Keep it')),
          TextButton(onPressed: () => Navigator.pop(context, true), child: const Text('Cancel plan')),
        ],
      ),
    );
    if (confirmed != true) return;
    setState(() => _busy = true);
    try {
      final sub = await guard(() => ref.read(apiProvider).cancelSubscription());
      if (!mounted) return;
      setState(() => _subscription = sub);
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
    return Scaffold(
      appBar: AppBar(title: const Text('Membership')),
      body: _loading
          ? const Center(child: CircularProgressIndicator(color: Tokens.accent))
          : ListView(
              padding: const EdgeInsets.all(Tokens.spaceMd),
              children: [
                Text('Choose how you show up', style: theme.textTheme.displayMedium),
                const SizedBox(height: Tokens.spaceSm),
                Text(
                  'Membership supports human safety review, verification and small, considered introductions.',
                  style: theme.textTheme.bodySmall,
                ),
                const SizedBox(height: Tokens.spaceMd),
                SegmentedButton<String>(
                  segments: const [
                    ButtonSegment(value: 'USD', label: Text('USD \$')),
                    ButtonSegment(value: 'NGN', label: Text('NGN ₦')),
                  ],
                  selected: {_currency},
                  onSelectionChanged: (v) => setState(() => _currency = v.first),
                ),
                if (_subscription != null) ...[
                  const SizedBox(height: Tokens.spaceMd),
                  Container(
                    padding: const EdgeInsets.all(Tokens.spaceMd),
                    decoration: BoxDecoration(
                      color: Tokens.oliveSurface,
                      borderRadius: BorderRadius.circular(Tokens.radiusCard),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            const Icon(Icons.auto_awesome, color: Tokens.olive),
                            const SizedBox(width: 8),
                            Text('${_subscription!.tier.toUpperCase()} member',
                                style: theme.textTheme.labelLarge?.copyWith(color: Tokens.olive)),
                          ],
                        ),
                        const SizedBox(height: 6),
                        Text(
                          _subscription!.cancelAtPeriodEnd
                              ? 'Ends on ${_subscription!.currentPeriodEnd.toString().substring(0, 10)}'
                              : 'Renews ${_subscription!.currentPeriodEnd.toString().substring(0, 10)} · ${_subscription!.priceLabel}',
                          style: theme.textTheme.bodySmall?.copyWith(color: Tokens.olive),
                        ),
                        if (!_subscription!.cancelAtPeriodEnd) ...[
                          const SizedBox(height: 8),
                          TextButton(
                            onPressed: _busy ? null : _cancel,
                            style: TextButton.styleFrom(foregroundColor: Tokens.olive),
                            child: const Text('Cancel plan'),
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
                const SizedBox(height: Tokens.spaceMd),
                for (final tier in _tiers) ...[
                  _TierCard(
                    name: tier.name,
                    price: _currency == 'USD' ? tier.usd : tier.ngn,
                    tagline: tier.tagline,
                    features: tier.features,
                    highlight: tier.code == 'curated',
                    current: _subscription?.tier == tier.code,
                    action: tier.code == 'essential'
                        ? null
                        : (_busy ? null : () => _checkout(tier.code)),
                  ),
                  const SizedBox(height: Tokens.spaceSm),
                ],
                if (_error != null) ...[
                  ErrorBanner(message: _error!),
                  const SizedBox(height: Tokens.spaceSm),
                ],
                TextButton(
                  onPressed: _busy ? null : _restore,
                  child: const Text('Restore purchases'),
                ),
                Text(
                  'iOS and Android purchases are processed by Apple or Google under their store terms. '
                  'Card payments in Nigeria are processed by Paystack. Prices re-validate on the server before '
                  'any charge. Refunds follow the store or provider policy; contact support with your reference.',
                  style: theme.textTheme.bodySmall?.copyWith(fontSize: 11),
                ),
              ],
            ),
    );
  }
}

class _TierCard extends StatelessWidget {
  const _TierCard({
    required this.name,
    required this.price,
    required this.tagline,
    required this.features,
    required this.highlight,
    required this.current,
    required this.action,
  });

  final String name;
  final String price;
  final String tagline;
  final List<String> features;
  final bool highlight;
  final bool current;
  final VoidCallback? action;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Container(
      padding: const EdgeInsets.all(Tokens.spaceMd),
      decoration: BoxDecoration(
        color: Tokens.surfaceCard,
        borderRadius: BorderRadius.circular(Tokens.radiusCard),
        border: Border.all(color: highlight ? Tokens.accent : Tokens.stone, width: highlight ? 1.5 : 1),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(name, style: theme.textTheme.titleLarge),
              const Spacer(),
              if (current)
                const VerifiedBadge()
              else if (highlight)
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                  decoration: BoxDecoration(
                    color: Tokens.oliveSurface,
                    borderRadius: BorderRadius.circular(Tokens.radiusPill),
                  ),
                  child: Text('Most chosen',
                      style: theme.textTheme.labelSmall?.copyWith(color: Tokens.olive)),
                ),
            ],
          ),
          const SizedBox(height: 2),
          Text(tagline, style: theme.textTheme.bodySmall),
          const SizedBox(height: 8),
          Text(price, style: theme.textTheme.titleMedium),
          const SizedBox(height: Tokens.spaceSm),
          for (final feature in features)
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Row(
                children: [
                  const Icon(Icons.check, size: 15, color: Tokens.olive),
                  const SizedBox(width: 6),
                  Expanded(child: Text(feature, style: theme.textTheme.bodySmall)),
                ],
              ),
            ),
          if (action != null) ...[
            const SizedBox(height: Tokens.spaceSm),
            PillButton(
              label: current ? 'Manage plan' : 'Choose $name',
              secondary: !highlight,
              onPressed: action,
            ),
          ],
        ],
      ),
    );
  }
}
