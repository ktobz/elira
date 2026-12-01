import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';

import '../../core/theme/tokens.dart';

class PillButton extends StatelessWidget {
  const PillButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.secondary = false,
    this.loading = false,
    this.height = 52,
  });

  final String label;
  final VoidCallback? onPressed;
  final IconData? icon;
  final bool secondary;
  final bool loading;
  final double height;

  @override
  Widget build(BuildContext context) {
    final child = loading
        ? const SizedBox(
            height: 18,
            width: 18,
            child: CircularProgressIndicator(strokeWidth: 2, color: Tokens.ivory),
          )
        : Row(
            mainAxisAlignment: MainAxisAlignment.center,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (icon != null) ...[Icon(icon, size: 18), const SizedBox(width: 8)],
              Text(label),
            ],
          );

    if (secondary) {
      return SizedBox(
        height: height,
        child: OutlinedButton(
          onPressed: loading ? null : onPressed,
          style: OutlinedButton.styleFrom(
            foregroundColor: Tokens.ink,
            side: const BorderSide(color: Tokens.stone),
            shape: const StadiumBorder(),
            padding: const EdgeInsets.symmetric(horizontal: 22),
          ),
          child: child,
        ),
      );
    }
    return SizedBox(
      height: height,
      child: FilledButton(
        onPressed: loading ? null : onPressed,
        style: FilledButton.styleFrom(
          backgroundColor: Tokens.accent,
          foregroundColor: Tokens.ivory,
          shape: const StadiumBorder(),
          padding: const EdgeInsets.symmetric(horizontal: 22),
        ),
        child: child,
      ),
    );
  }
}

class VerifiedBadge extends StatelessWidget {
  const VerifiedBadge({super.key, this.compact = false});

  final bool compact;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(horizontal: compact ? 6 : 10, vertical: 4),
      decoration: BoxDecoration(
        color: Tokens.oliveSurface,
        borderRadius: BorderRadius.circular(Tokens.radiusPill),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          const Icon(Icons.verified, size: 13, color: Tokens.olive),
          if (!compact) ...[
            const SizedBox(width: 5),
            Text(
              'Verified',
              style: Theme.of(context).textTheme.labelSmall?.copyWith(
                    color: Tokens.olive,
                    fontWeight: FontWeight.w700,
                  ),
            ),
          ],
        ],
      ),
    );
  }
}

class SectionLabel extends StatelessWidget {
  const SectionLabel(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Text(
      text.toUpperCase(),
      style: Theme.of(context).textTheme.labelSmall?.copyWith(letterSpacing: 1.1),
    );
  }
}

class EmptyState extends StatelessWidget {
  const EmptyState({
    super.key,
    required this.icon,
    required this.title,
    required this.body,
    this.action,
  });

  final IconData icon;
  final String title;
  final String body;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(Tokens.spaceLg),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              height: 72,
              width: 72,
              decoration: BoxDecoration(
                color: Tokens.surfaceCard,
                shape: BoxShape.circle,
                border: Border.all(color: Tokens.stone),
              ),
              child: Icon(icon, color: Tokens.taupe, size: 30),
            ),
            const SizedBox(height: Tokens.spaceMd),
            Text(title, style: Theme.of(context).textTheme.titleLarge, textAlign: TextAlign.center),
            const SizedBox(height: Tokens.spaceSm),
            Text(
              body,
              style: Theme.of(context).textTheme.bodySmall?.copyWith(color: Tokens.taupe),
              textAlign: TextAlign.center,
            ),
            if (action != null) ...[const SizedBox(height: Tokens.spaceMd), action!],
          ],
        ),
      ),
    );
  }
}

class AvatarCircle extends StatelessWidget {
  const AvatarCircle({super.key, required this.url, this.radius = 22});

  final String url;
  final double radius;

  @override
  Widget build(BuildContext context) {
    if (url.isEmpty) {
      return CircleAvatar(
        radius: radius,
        backgroundColor: Tokens.oliveSurface,
        child: Icon(Icons.person_outline, color: Tokens.olive, size: radius),
      );
    }
    return ClipOval(
      child: CachedNetworkImage(
        imageUrl: url,
        width: radius * 2,
        height: radius * 2,
        fit: BoxFit.cover,
        memCacheWidth: (radius * 3).round(),
        placeholder: (_, __) => Container(color: Tokens.stoneSoft, width: radius * 2, height: radius * 2),
        errorWidget: (_, __, ___) => Container(
          color: Tokens.stoneSoft,
          width: radius * 2,
          height: radius * 2,
          child: Icon(Icons.person_outline, color: Tokens.taupe, size: radius),
        ),
      ),
    );
  }
}

class ErrorBanner extends StatelessWidget {
  const ErrorBanner({super.key, required this.message, this.onRetry});

  final String message;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(Tokens.spaceMd),
      decoration: BoxDecoration(
        color: Tokens.surfaceCard,
        borderRadius: BorderRadius.circular(Tokens.radiusCard),
        border: Border.all(color: Tokens.stone),
      ),
      child: Row(
        children: [
          const Icon(Icons.error_outline, color: Tokens.error),
          const SizedBox(width: Tokens.spaceSm),
          Expanded(child: Text(message, style: Theme.of(context).textTheme.bodySmall)),
          if (onRetry != null)
            TextButton(onPressed: onRetry, child: const Text('Retry')),
        ],
      ),
    );
  }
}
