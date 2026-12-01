import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class SafetyScreen extends ConsumerStatefulWidget {
  const SafetyScreen({super.key});

  @override
  ConsumerState<SafetyScreen> createState() => _SafetyScreenState();
}

class _SafetyScreenState extends ConsumerState<SafetyScreen> {
  static const _reasons = [
    (code: 'harassment', label: 'Harassment or disrespect'),
    (code: 'impersonation', label: 'Impersonation or fake profile'),
    (code: 'solicitation', label: 'Scam or solicitation'),
    (code: 'inappropriate', label: 'Inappropriate content'),
    (code: 'threat', label: 'Threat or exploitation'),
    (code: 'other', label: 'Something else'),
  ];

  String _reason = 'harassment';
  bool _includeEvidence = true;
  bool _busy = false;
  String? _error;
  final _notes = TextEditingController();

  @override
  void dispose() {
    _notes.dispose();
    super.dispose();
  }

  Future<void> _submit(String reportedId, String? conversationId) async {
    if (reportedId.isEmpty) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final report = await guard(() => ref.read(apiProvider).report(
            reportedId: reportedId,
            reason: _reason,
            notes: _notes.text.trim(),
            includeEvidence: _includeEvidence && conversationId != null,
            conversationId: conversationId,
          ));
      if (!mounted) return;
      await showDialog<void>(
        context: context,
        builder: (context) => AlertDialog(
          backgroundColor: Tokens.surface,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(Tokens.radiusModal),
          ),
          title: const Text('Report received'),
          content: Text(
            'Our safety team will review this within '
            '${report.severity == 'critical' ? 'one hour' : report.severity == 'high' ? 'four hours' : '24 hours'}. '
            'You have been unmatchable with this member and will not see them again.'
            '${report.evidenceIncluded ? ' A private evidence snapshot was attached.' : ''}',
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: const Text('Understood'),
            ),
          ],
        ),
      );
      if (mounted) context.pop();
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() => _error = e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _blockOnly(String reportedId) async {
    setState(() => _busy = true);
    try {
      await guard(() => ref.read(apiProvider).block(reportedId));
      if (mounted) context.pop();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final extra = GoRouterState.of(context).extra;
    final data = extra is Map ? extra : const {};
    final reportedId = data['reported_id'] as String? ?? '';
    final name = data['name'] as String? ?? '';
    final conversationId = data['conversation_id'] as String?;

    return Scaffold(
      appBar: AppBar(title: const Text('Safety centre')),
      body: ListView(
        padding: const EdgeInsets.all(Tokens.spaceMd),
        children: [
          Container(
            padding: const EdgeInsets.all(Tokens.spaceMd),
            decoration: BoxDecoration(
              color: Tokens.oliveSurface,
              borderRadius: BorderRadius.circular(Tokens.radiusCard),
            ),
            child: Row(
              children: [
                const Icon(Icons.shield, color: Tokens.olive),
                const SizedBox(width: Tokens.spaceSm),
                Expanded(
                  child: Text(
                    'Severe reports — threats, exploitation, self-harm — are reviewed within one hour. '
                    'Harassment and impersonation within four hours. Standard reports within 24 hours.',
                    style: theme.textTheme.bodySmall?.copyWith(color: Tokens.olive),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: Tokens.spaceLg),
          if (reportedId.isEmpty) ...[
            const SectionLabel('Community standards'),
            const SizedBox(height: Tokens.spaceSm),
            _standard('Respect is the floor', 'No harassment, hate speech, or pressure after a no.'),
            _standard('Be the person in your photos', 'Impersonation and stolen images are removed.'),
            _standard('No solicitation', 'No scams, spam, or requests for money.'),
            _standard('Consent applies offline too', 'Report real-world harm so we can act and preserve evidence.'),
            const SizedBox(height: Tokens.spaceLg),
            Container(
              padding: const EdgeInsets.all(Tokens.spaceMd),
              decoration: BoxDecoration(
                color: Tokens.surfaceCard,
                borderRadius: BorderRadius.circular(Tokens.radiusCard),
                border: Border.all(color: Tokens.stone),
              ),
              child: Text(
                'If you are in immediate danger, contact local emergency services first. '
                'ELIRA can preserve evidence and cooperate with law enforcement through our legal channel.',
                style: theme.textTheme.bodySmall,
              ),
            ),
          ] else ...[
            Text('Report $name', style: theme.textTheme.titleLarge),
            const SizedBox(height: Tokens.spaceSm),
            for (final reason in _reasons)
              RadioListTile<String>(
                value: reason.code,
                groupValue: _reason,
                activeColor: Tokens.accent,
                contentPadding: EdgeInsets.zero,
                title: Text(reason.label),
                onChanged: (v) => setState(() => _reason = v ?? _reason),
              ),
            if (conversationId != null && conversationId.isNotEmpty)
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                activeColor: Tokens.olive,
                value: _includeEvidence,
                onChanged: (v) => setState(() => _includeEvidence = v),
                title: const Text('Preserve evidence'),
                subtitle: const Text(
                  'Attach the last 10 messages, encrypted, for safety review. Never shown publicly.',
                ),
              ),
            const SizedBox(height: Tokens.spaceSm),
            TextField(
              controller: _notes,
              maxLines: 4,
              maxLength: 1000,
              decoration: const InputDecoration(
                labelText: 'Anything you want the reviewer to know',
                alignLabelWithHint: true,
              ),
            ),
            if (_error != null) ...[
              const SizedBox(height: Tokens.spaceSm),
              ErrorBanner(message: _error!),
            ],
            const SizedBox(height: Tokens.spaceMd),
            PillButton(
              label: 'Submit report and unmatch',
              loading: _busy,
              onPressed: () => _submit(reportedId, conversationId),
            ),
            const SizedBox(height: Tokens.spaceSm),
            PillButton(
              label: 'Block without reporting',
              secondary: true,
              onPressed: _busy ? null : () => _blockOnly(reportedId),
            ),
          ],
        ],
      ),
    );
  }

  Widget _standard(String title, String body) {
    return Padding(
      padding: const EdgeInsets.only(bottom: Tokens.spaceSm),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Icon(Icons.check_circle_outline, size: 18, color: Tokens.olive),
          const SizedBox(width: Tokens.spaceSm),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: Theme.of(context).textTheme.labelLarge),
                Text(body, style: Theme.of(context).textTheme.bodySmall),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
