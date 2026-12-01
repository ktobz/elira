import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class OnboardingScreen extends ConsumerStatefulWidget {
  const OnboardingScreen({super.key});

  @override
  ConsumerState<OnboardingScreen> createState() => _OnboardingScreenState();
}

class _OnboardingScreenState extends ConsumerState<OnboardingScreen> {
  int _step = 0;
  bool _busy = false;
  bool _verificationSubmitted = false;
  String? _error;

  final _name = TextEditingController();
  final _city = TextEditingController(text: 'Lagos');
  final _bio = TextEditingController();
  final _interests = TextEditingController();
  String _gender = 'woman';
  String _intent = 'long_term';
  String _precision = 'city';

  @override
  void dispose() {
    _name.dispose();
    _city.dispose();
    _bio.dispose();
    _interests.dispose();
    super.dispose();
  }

  Future<void> _verify() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final userId = ref.read(authProvider).user?.id ?? 'member';
      await guard(() => ref.read(apiProvider).submitVerification(
            selfieKey: 'private/liveness/$userId',
            idDocKey: 'private/government-id/$userId',
          ));
      setState(() => _verificationSubmitted = true);
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _saveProfile({required bool publish}) async {
    if (_name.text.trim().length < 2) {
      setState(() => _error = 'Please share the name you would like members to see.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final interests = _interests.text
          .split(',')
          .map((e) => e.trim())
          .where((e) => e.isNotEmpty)
          .toList();
      await guard(() => ref.read(apiProvider).putProfile(
            displayName: _name.text.trim(),
            gender: _gender,
            intent: _intent,
            bio: _bio.text.trim(),
            city: _city.text.trim(),
            lat: 6.5244,
            lng: 3.3792,
            interests: interests,
            photoUrls: const ['https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=1200'],
            locationPrecision: _precision,
          ));
      await ref.read(sessionStoreProvider).setOnboarded(true);
      if (publish && mounted) context.go('/discover');
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text('Step ${_step + 1} of 4'),
        leading: _step == 0
            ? null
            : IconButton(
                icon: const Icon(Icons.arrow_back),
                onPressed: () => setState(() => _step--),
              ),
      ),
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(Tokens.spaceLg),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  for (var i = 0; i < 4; i++)
                    Expanded(
                      child: Container(
                        height: 3,
                        margin: const EdgeInsets.only(right: 6),
                        decoration: BoxDecoration(
                          color: i <= _step ? Tokens.accent : Tokens.stoneSoft,
                          borderRadius: BorderRadius.circular(2),
                        ),
                      ),
                    ),
                ],
              ),
              const SizedBox(height: Tokens.spaceLg),
              if (_error != null) ...[
                ErrorBanner(message: _error!),
                const SizedBox(height: Tokens.spaceMd),
              ],
              Expanded(child: _buildStep(theme)),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildStep(ThemeData theme) {
    switch (_step) {
      case 0:
        return _Welcome(onContinue: () => setState(() => _step = 1));
      case 1:
        return _verificationStep(theme);
      case 2:
        return _profileStep(theme);
      default:
        return _previewStep(theme);
    }
  }

  Widget _verificationStep(ThemeData theme) {
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Become a verified member', style: theme.textTheme.displayMedium),
          const SizedBox(height: Tokens.spaceSm),
          Text(
            'A short liveness check and a government ID confirm you are the person in your photos. '
            'Your documents are encrypted, reviewed by our safety team, and never shown publicly.',
            style: theme.textTheme.bodyMedium?.copyWith(color: Tokens.taupe),
          ),
          const SizedBox(height: Tokens.spaceLg),
          _UploadTile(
            icon: Icons.face_retouching_natural,
            title: 'Liveness capture',
            subtitle: _verificationSubmitted ? 'Captured' : 'A three-second facial scan',
            done: _verificationSubmitted,
          ),
          const SizedBox(height: Tokens.spaceSm),
          _UploadTile(
            icon: Icons.badge_outlined,
            title: 'Government ID',
            subtitle: _verificationSubmitted ? 'Uploaded' : 'Passport or driver licence',
            done: _verificationSubmitted,
          ),
          const SizedBox(height: Tokens.spaceLg),
          if (_verificationSubmitted)
            Container(
              padding: const EdgeInsets.all(Tokens.spaceMd),
              decoration: BoxDecoration(
                color: Tokens.oliveSurface,
                borderRadius: BorderRadius.circular(Tokens.radiusCard),
              ),
              child: Row(
                children: [
                  const Icon(Icons.schedule, color: Tokens.olive),
                  const SizedBox(width: Tokens.spaceSm),
                  Expanded(
                    child: Text(
                      'Submitted for review. Most checks complete within four hours.',
                      style: theme.textTheme.bodySmall?.copyWith(color: Tokens.olive),
                    ),
                  ),
                ],
              ),
            ),
          const SizedBox(height: Tokens.spaceMd),
          PillButton(
            label: _verificationSubmitted ? 'Continue' : 'Start verification',
            loading: _busy,
            onPressed: _verificationSubmitted
                ? () => setState(() => _step = 2)
                : _verify,
          ),
          if (!_verificationSubmitted)
            TextButton(
              onPressed: () => setState(() => _step = 2),
              child: const Text('Finish verification later'),
            ),
        ],
      ),
    );
  }

  Widget _profileStep(ThemeData theme) {
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Your editorial profile', style: theme.textTheme.displayMedium),
          const SizedBox(height: Tokens.spaceSm),
          Text(
            'Write as you would to someone you respect. Specificity is attractive.',
            style: theme.textTheme.bodySmall,
          ),
          const SizedBox(height: Tokens.spaceLg),
          TextField(
            controller: _name,
            textCapitalization: TextCapitalization.words,
            decoration: const InputDecoration(labelText: 'First name'),
          ),
          const SizedBox(height: Tokens.spaceSm),
          DropdownButtonFormField<String>(
            value: _gender,
            decoration: const InputDecoration(labelText: 'I identify as'),
            items: const [
              DropdownMenuItem(value: 'woman', child: Text('Woman')),
              DropdownMenuItem(value: 'man', child: Text('Man')),
              DropdownMenuItem(value: 'non_binary', child: Text('Non-binary')),
            ],
            onChanged: (v) => setState(() => _gender = v ?? 'woman'),
          ),
          const SizedBox(height: Tokens.spaceSm),
          DropdownButtonFormField<String>(
            value: _intent,
            decoration: const InputDecoration(labelText: 'I am here for'),
            items: const [
              DropdownMenuItem(value: 'long_term', child: Text('A long-term partnership')),
              DropdownMenuItem(value: 'friendship', child: Text('Genuine friendship')),
              DropdownMenuItem(value: 'short_term', child: Text('Something casual')),
            ],
            onChanged: (v) => setState(() => _intent = v ?? 'long_term'),
          ),
          const SizedBox(height: Tokens.spaceSm),
          TextField(
            controller: _city,
            decoration: const InputDecoration(labelText: 'City'),
          ),
          const SizedBox(height: Tokens.spaceSm),
          TextField(
            controller: _bio,
            maxLines: 4,
            maxLength: 1000,
            decoration: const InputDecoration(
              labelText: 'About you',
              hintText: 'A Sunday tradition I cherish, a non-negotiable, what I am building...',
            ),
          ),
          TextField(
            controller: _interests,
            decoration: const InputDecoration(
              labelText: 'Interests',
              helperText: 'Comma separated, e.g. Architecture, Natural wine, Philosophy',
            ),
          ),
          const SizedBox(height: Tokens.spaceLg),
          PillButton(
            label: 'Continue',
            loading: _busy,
            onPressed: () => _saveProfile(publish: false).then((_) {
              if (_error == null && mounted) setState(() => _step = 3);
            }),
          ),
        ],
      ),
    );
  }

  Widget _previewStep(ThemeData theme) {
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('How you will appear', style: theme.textTheme.displayMedium),
          const SizedBox(height: Tokens.spaceSm),
          Text(
            'This is the profile members will see. You can refine it at any time.',
            style: theme.textTheme.bodySmall,
          ),
          const SizedBox(height: Tokens.spaceLg),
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
                    Text(_name.text.isEmpty ? 'Your name' : _name.text,
                        style: theme.textTheme.titleLarge),
                    const SizedBox(width: Tokens.spaceSm),
                    if (_verificationSubmitted) const VerifiedBadge(),
                  ],
                ),
                const SizedBox(height: 4),
                Text(
                  '${_city.text} · ${_intent == 'long_term' ? 'Long-term' : _intent == 'friendship' ? 'Friendship' : 'Casual'}',
                  style: theme.textTheme.bodySmall,
                ),
                if (_bio.text.isNotEmpty) ...[
                  const SizedBox(height: Tokens.spaceMd),
                  Text(_bio.text, style: theme.textTheme.bodyMedium),
                ],
              ],
            ),
          ),
          const SizedBox(height: Tokens.spaceLg),
          const SectionLabel('Location precision'),
          const SizedBox(height: Tokens.spaceSm),
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'city', label: Text('City only')),
              ButtonSegment(value: 'exact', label: Text('Exact distance')),
            ],
            selected: {_precision},
            onSelectionChanged: (v) => setState(() => _precision = v.first),
          ),
          const SizedBox(height: Tokens.spaceSm),
          Text(
            'City only shows your city and rough distance. Exact shows kilometres to other members.',
            style: theme.textTheme.bodySmall,
          ),
          const SizedBox(height: Tokens.spaceLg),
          PillButton(
            label: 'Publish my profile',
            loading: _busy,
            onPressed: () => _saveProfile(publish: true),
          ),
        ],
      ),
    );
  }
}

class _Welcome extends StatelessWidget {
  const _Welcome({required this.onContinue});

  final VoidCallback onContinue;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Spacer(),
        Container(
          height: 120,
          width: 120,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            border: Border.all(color: Tokens.stone),
            color: Tokens.surfaceCard,
          ),
          child: const Icon(Icons.favorite_border, size: 42, color: Tokens.accent),
        ),
        const SizedBox(height: Tokens.spaceXl),
        Text('A calmer way to meet.', style: theme.textTheme.displayMedium, textAlign: TextAlign.center),
        const SizedBox(height: Tokens.spaceMd),
        Text(
          'Seven considered introductions each day. Verified members. '
          'No endless swiping, no noise — just space to notice someone.',
          textAlign: TextAlign.center,
          style: theme.textTheme.bodyMedium?.copyWith(color: Tokens.taupe, height: 1.6),
        ),
        const Spacer(),
        PillButton(label: 'Begin', onPressed: onContinue),
        const SizedBox(height: Tokens.spaceSm),
      ],
    );
  }
}

class _UploadTile extends StatelessWidget {
  const _UploadTile({
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.done,
  });

  final IconData icon;
  final String title;
  final String subtitle;
  final bool done;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Container(
      padding: const EdgeInsets.all(Tokens.spaceMd),
      decoration: BoxDecoration(
        color: Tokens.surfaceCard,
        borderRadius: BorderRadius.circular(Tokens.radiusCard),
        border: Border.all(color: done ? Tokens.olive : Tokens.stone),
      ),
      child: Row(
        children: [
          Container(
            height: 44,
            width: 44,
            decoration: BoxDecoration(
              color: done ? Tokens.oliveSurface : Tokens.surface,
              borderRadius: BorderRadius.circular(Tokens.radiusInput),
            ),
            child: Icon(icon, color: done ? Tokens.olive : Tokens.taupe),
          ),
          const SizedBox(width: Tokens.spaceMd),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: theme.textTheme.labelLarge),
                const SizedBox(height: 2),
                Text(subtitle, style: theme.textTheme.bodySmall),
              ],
            ),
          ),
          if (done) const Icon(Icons.check_circle, color: Tokens.olive),
        ],
      ),
    );
  }
}
