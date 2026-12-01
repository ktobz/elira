import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';
import '../widgets/common.dart';

class MatchCelebrationScreen extends StatelessWidget {
  const MatchCelebrationScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final extra = GoRouterState.of(context).extra;
    final data = extra is Map ? extra : const {};
    final name = data['name'] as String? ?? 'someone';
    final photo = data['photo'] as String? ?? '';
    final conversationId = data['conversation_id'] as String? ?? '';
    final otherUserId = data['other_user_id'] as String? ?? '';

    return Scaffold(
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(Tokens.spaceLg),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Spacer(),
              Text(
                'A mutual spark',
                textAlign: TextAlign.center,
                style: theme.textTheme.labelSmall?.copyWith(letterSpacing: 2),
              ),
              const SizedBox(height: Tokens.spaceMd),
              Center(
                child: SizedBox(
                  height: 148,
                  width: 210,
                  child: Stack(
                    alignment: Alignment.center,
                    children: [
                      Positioned(
                        left: 0,
                        child: _AvatarRing(url: photo, letter: name.isEmpty ? '?' : name[0]),
                      ),
                      Positioned(
                        right: 0,
                        child: _AvatarRing(url: '', letter: 'You', accent: true),
                      ),
                      Container(
                        height: 46,
                        width: 46,
                        decoration: const BoxDecoration(
                          color: Tokens.accent,
                          shape: BoxShape.circle,
                        ),
                        child: const Icon(Icons.favorite, color: Tokens.ivory, size: 22),
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(height: Tokens.spaceLg),
              Text(
                'You and $name',
                textAlign: TextAlign.center,
                style: theme.textTheme.displayMedium,
              ),
              const SizedBox(height: Tokens.spaceSm),
              Text(
                'You both value the same things. You have 48 hours to write the first note — '
                'say something only you would notice.',
                textAlign: TextAlign.center,
                style: theme.textTheme.bodyMedium?.copyWith(color: Tokens.taupe, height: 1.6),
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
                    const SectionLabel('Icebreaker of the day'),
                    const SizedBox(height: Tokens.spaceSm),
                    Text(
                      '“What is a small ritual that makes your week feel like yours?”',
                      style: theme.textTheme.titleMedium,
                    ),
                  ],
                ),
              ),
              const Spacer(),
              PillButton(
                label: 'Send a note',
                icon: Icons.edit_outlined,
                onPressed: () => context.pushReplacement('/chat', extra: {
                  'conversation_id': conversationId,
                  'name': name,
                  'photo': photo,
                  'other_user_id': otherUserId,
                }),
              ),
              const SizedBox(height: Tokens.spaceSm),
              PillButton(
                label: 'Keep discovering',
                secondary: true,
                onPressed: () => context.go('/discover'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _AvatarRing extends StatelessWidget {
  const _AvatarRing({required this.url, required this.letter, this.accent = false});

  final String url;
  final String letter;
  final bool accent;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: Tokens.surface,
        shape: BoxShape.circle,
        border: Border.all(color: Tokens.stone, width: 1),
      ),
      child: Container(
        height: 120,
        width: 120,
        decoration: BoxDecoration(
          color: accent ? Tokens.oliveSurface : Tokens.stoneSoft,
          shape: BoxShape.circle,
        ),
        clipBehavior: Clip.antiAlias,
        child: url.isEmpty
            ? Center(
                child: Text(
                  letter,
                  style: Theme.of(context).textTheme.titleLarge?.copyWith(
                        color: accent ? Tokens.olive : Tokens.taupe,
                      ),
                ),
              )
            : Image.network(url, fit: BoxFit.cover,
                errorBuilder: (_, __, ___) => Center(child: Text(letter))),
      ),
    );
  }
}
