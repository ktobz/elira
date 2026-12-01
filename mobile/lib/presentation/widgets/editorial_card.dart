import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';

import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import 'common.dart';

class EditorialCard extends StatelessWidget {
  const EditorialCard({
    super.key,
    required this.card,
    required this.onTap,
    required this.onLike,
    required this.onPass,
    this.onSuperLike,
  });

  final DiscoveryCard card;
  final VoidCallback onTap;
  final VoidCallback onLike;
  final VoidCallback onPass;
  final VoidCallback? onSuperLike;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          child: GestureDetector(
            onTap: onTap,
            child: ClipRRect(
              borderRadius: BorderRadius.circular(Tokens.radiusCard),
              child: Stack(
                fit: StackFit.expand,
                children: [
                  if (card.primaryPhoto.isEmpty)
                    Container(color: Tokens.stoneSoft)
                  else
                    CachedNetworkImage(
                      imageUrl: card.primaryPhoto,
                      fit: BoxFit.cover,
                      memCacheWidth: 800,
                      memCacheHeight: 1100,
                      placeholder: (_, __) => Container(color: Tokens.stoneSoft),
                      errorWidget: (_, __, ___) => Container(color: Tokens.stoneSoft),
                    ),
                  const DecoratedBox(
                    decoration: BoxDecoration(
                      gradient: LinearGradient(
                        begin: Alignment.topCenter,
                        end: Alignment.bottomCenter,
                        colors: [Colors.transparent, Colors.black54, Colors.black87],
                        stops: [0.45, 0.75, 1.0],
                      ),
                    ),
                  ),
                  Positioned(
                    top: Tokens.spaceMd,
                    right: Tokens.spaceMd,
                    child: Row(
                      children: [
                        if (card.online)
                          Container(
                            margin: const EdgeInsets.only(right: 6),
                            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                            decoration: BoxDecoration(
                              color: Colors.black.withOpacity(0.35),
                              borderRadius: BorderRadius.circular(Tokens.radiusPill),
                            ),
                            child: const Row(
                              children: [
                                Icon(Icons.circle, size: 7, color: Tokens.olive),
                                SizedBox(width: 5),
                                Text('Active',
                                    style: TextStyle(color: Colors.white, fontSize: 10)),
                              ],
                            ),
                          ),
                        if (card.verified) const VerifiedBadge(compact: true),
                      ],
                    ),
                  ),
                  Positioned(
                    left: Tokens.spaceMd,
                    right: Tokens.spaceMd,
                    bottom: Tokens.spaceMd,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.end,
                          children: [
                            Flexible(
                              child: Text(
                                '${card.displayName}, ${card.age}',
                                style: theme.textTheme.titleLarge?.copyWith(color: Colors.white),
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 2),
                        Text(
                          [card.intent, card.distanceLabel].where((s) => s.isNotEmpty).join(' · '),
                          style: theme.textTheme.bodySmall?.copyWith(color: Colors.white70),
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
        const SizedBox(height: Tokens.spaceMd),
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            _RoundAction(
              icon: Icons.close,
              color: Tokens.taupe,
              border: Tokens.stone,
              onPressed: onPass,
              tooltip: 'Pass',
            ),
            const SizedBox(width: Tokens.spaceLg),
            Container(
              height: 64,
              width: 64,
              decoration: const BoxDecoration(color: Tokens.accent, shape: BoxShape.circle),
              child: IconButton(
                onPressed: onLike,
                tooltip: 'Like',
                icon: const Icon(Icons.favorite, color: Tokens.ivory, size: 26),
              ),
            ),
            const SizedBox(width: Tokens.spaceLg),
            _RoundAction(
              icon: Icons.star_border,
              color: Tokens.olive,
              border: Tokens.olive,
              onPressed: onSuperLike,
              tooltip: 'Super like',
            ),
          ],
        ),
      ],
    );
  }
}

class _RoundAction extends StatelessWidget {
  const _RoundAction({
    required this.icon,
    required this.color,
    required this.border,
    required this.onPressed,
    required this.tooltip,
  });

  final IconData icon;
  final Color color;
  final Color border;
  final VoidCallback? onPressed;
  final String tooltip;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 52,
      width: 52,
      decoration: BoxDecoration(
        color: Tokens.surfaceCard,
        shape: BoxShape.circle,
        border: Border.all(color: border),
      ),
      child: IconButton(
        onPressed: onPressed,
        tooltip: tooltip,
        icon: Icon(icon, color: color),
      ),
    );
  }
}
