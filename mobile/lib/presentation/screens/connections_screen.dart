import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class ConnectionsScreen extends ConsumerStatefulWidget {
  const ConnectionsScreen({super.key});

  @override
  ConsumerState<ConnectionsScreen> createState() => _ConnectionsScreenState();
}

class _ConnectionsScreenState extends ConsumerState<ConnectionsScreen> {
  List<ConversationModel> _conversations = const [];
  List<MatchModel> _matches = const [];
  bool _loading = true;
  String? _error;
  String _query = '';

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
      final result = await guard(() async {
        final api = ref.read(apiProvider);
        final convs = await api.conversations();
        final matches = await api.matches();
        return (convs: convs, matches: matches);
      });
      if (!mounted) return;
      setState(() {
        _conversations = result.convs;
        _matches = result.matches;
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

  bool _matchesQuery(String name) =>
      _query.isEmpty || name.toLowerCase().contains(_query.toLowerCase());

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final filteredConvs = _conversations.where((c) => _matchesQuery(c.displayName)).toList();
    final filteredMatches = _matches.where((m) => _matchesQuery(m.displayName)).toList();
    final unread = _conversations.fold<int>(0, (sum, c) => sum + c.unreadCount);

    return DefaultTabController(
      length: 2,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(Tokens.spaceMd, Tokens.spaceMd, Tokens.spaceMd, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text('Connections', style: theme.textTheme.titleLarge),
                    ),
                    if (unread > 0)
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                        decoration: BoxDecoration(
                          color: Tokens.accent,
                          borderRadius: BorderRadius.circular(Tokens.radiusPill),
                        ),
                        child: Text('$unread new',
                            style: theme.textTheme.labelSmall?.copyWith(color: Tokens.ivory)),
                      ),
                  ],
                ),
                const SizedBox(height: 6),
                TextField(
                  onChanged: (v) => setState(() => _query = v),
                  decoration: const InputDecoration(
                    hintText: 'Search connections',
                    prefixIcon: Icon(Icons.search, color: Tokens.taupe),
                    isDense: true,
                  ),
                ),
                const SizedBox(height: Tokens.spaceSm),
                const TabBar(
                  labelColor: Tokens.ink,
                  unselectedLabelColor: Tokens.taupe,
                  indicatorColor: Tokens.accent,
                  indicatorSize: TabBarIndicatorSize.label,
                  tabs: [Tab(text: 'Matches'), Tab(text: 'Messages')],
                ),
              ],
            ),
          ),
          Expanded(
            child: _loading
                ? const Center(child: CircularProgressIndicator(color: Tokens.accent))
                : _error != null
                    ? Center(child: ErrorBanner(message: _error!, onRetry: _load))
                    : TabBarView(
                        children: [
                          _matchesTab(theme, filteredMatches),
                          _messagesTab(theme, filteredConvs),
                        ],
                      ),
          ),
        ],
      ),
    );
  }

  Widget _matchesTab(ThemeData theme, List<MatchModel> matches) {
    if (matches.isEmpty) {
      return EmptyState(
        icon: Icons.favorite_border,
        title: 'No matches yet',
        body: 'Mutual interest opens a 48-hour window to write the first note. '
            'Discover is refreshed every evening.',
        action: PillButton(
          label: 'Go to Discover',
          secondary: true,
          onPressed: () => context.go('/discover'),
        ),
      );
    }
    return ListView(
      padding: const EdgeInsets.all(Tokens.spaceMd),
      children: [
        Text(
          'Intentional momentum',
          style: theme.textTheme.titleMedium,
        ),
        const SizedBox(height: 4),
        Text(
          'Write before the 48-hour window closes.',
          style: theme.textTheme.bodySmall,
        ),
        const SizedBox(height: Tokens.spaceMd),
        SizedBox(
          height: 190,
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            itemCount: matches.length,
            separatorBuilder: (_, __) => const SizedBox(width: Tokens.spaceSm),
            itemBuilder: (context, i) {
              final match = matches[i];
              final hours = match.remaining.inHours;
              return GestureDetector(
                onTap: () => context.push('/chat', extra: {
                  'conversation_id': match.conversationId,
                  'name': match.displayName,
                  'photo': match.photoUrl,
                  'other_user_id': match.otherUserId,
                }),
                child: Container(
                  width: 150,
                  padding: const EdgeInsets.all(Tokens.spaceSm),
                  decoration: BoxDecoration(
                    color: Tokens.surfaceCard,
                    borderRadius: BorderRadius.circular(Tokens.radiusCard),
                    border: Border.all(color: Tokens.stone),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      AvatarCircle(url: match.photoUrl, radius: 28),
                      const Spacer(),
                      Text(match.displayName,
                          style: theme.textTheme.titleMedium,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis),
                      const SizedBox(height: 4),
                      Row(
                        children: [
                          Icon(
                            Icons.schedule,
                            size: 12,
                            color: hours <= 6 ? Tokens.error : Tokens.taupe,
                          ),
                          const SizedBox(width: 4),
                          Text(
                            hours <= 0 ? 'Expired' : '$hours h left',
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: hours <= 6 ? Tokens.error : Tokens.taupe,
                              fontSize: 11,
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              );
            },
          ),
        ),
        if (matches.isEmpty) const SizedBox.shrink(),
      ],
    );
  }

  Widget _messagesTab(ThemeData theme, List<ConversationModel> convs) {
    if (convs.isEmpty) {
      return const EmptyState(
        icon: Icons.forum_outlined,
        title: 'No conversations yet',
        body: 'When you and another member both feel a spark, your threads appear here.',
      );
    }
    return RefreshIndicator(
      color: Tokens.accent,
      onRefresh: _load,
      child: ListView.separated(
        padding: const EdgeInsets.all(Tokens.spaceMd),
        itemCount: convs.length,
        separatorBuilder: (_, __) => const Divider(height: 1),
        itemBuilder: (context, i) {
          final conv = convs[i];
          return ListTile(
            contentPadding: const EdgeInsets.symmetric(horizontal: 4, vertical: 6),
            onTap: () => context.push('/chat', extra: conv),
            leading: AvatarCircle(url: conv.photoUrl, radius: 26),
            title: Row(
              children: [
                Expanded(
                  child: Text(
                    conv.displayName,
                    style: theme.textTheme.labelLarge?.copyWith(
                      fontWeight: conv.unreadCount > 0 ? FontWeight.w700 : FontWeight.w500,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                Text(
                  _timeLabel(conv.lastMessageAt),
                  style: theme.textTheme.bodySmall?.copyWith(fontSize: 11),
                ),
              ],
            ),
            subtitle: Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      conv.lastMessage.isEmpty ? 'Say something considered…' : conv.lastMessage,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: conv.unreadCount > 0 ? Tokens.ink : Tokens.taupe,
                      ),
                    ),
                  ),
                  if (conv.unreadCount > 0)
                    Container(
                      margin: const EdgeInsets.only(left: 8),
                      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                      decoration: BoxDecoration(
                        color: Tokens.accent,
                        borderRadius: BorderRadius.circular(Tokens.radiusPill),
                      ),
                      child: Text('${conv.unreadCount}',
                          style: theme.textTheme.labelSmall?.copyWith(color: Tokens.ivory)),
                    ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }

  String _timeLabel(DateTime? at) {
    if (at == null) return '';
    final now = DateTime.now();
    if (at.year == now.year && at.month == now.month && at.day == now.day) {
      return DateFormat.jm().format(at);
    }
    return DateFormat.MMMd().format(at);
  }
}
