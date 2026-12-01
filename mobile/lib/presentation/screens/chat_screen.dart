import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:uuid/uuid.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import '../../core/network/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../data/models.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class ChatScreen extends ConsumerStatefulWidget {
  const ChatScreen({super.key});

  @override
  ConsumerState<ChatScreen> createState() => _ChatScreenState();
}

class _ChatScreenState extends ConsumerState<ChatScreen> with WidgetsBindingObserver {
  final _composer = TextEditingController();
  final _scroll = ScrollController();

  final List<ChatMessage> _messages = [];
  String _conversationId = '';
  String _name = 'Connection';
  String _photo = '';
  String _otherUserId = '';
  String _myId = '';
  int _lastSeq = 0;
  bool _loading = true;
  bool _sending = false;
  bool _initialised = false;
  bool _disposed = false;
  String? _error;

  WebSocketChannel? _channel;
  StreamSubscription<dynamic>? _subscription;
  Timer? _reconnectTimer;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_initialised) return;
    _initialised = true;

    final extra = GoRouterState.of(context).extra;
    if (extra is ConversationModel) {
      _conversationId = extra.id;
      _name = extra.displayName;
      _photo = extra.photoUrl;
      _otherUserId = extra.otherUserId;
    } else if (extra is Map) {
      _conversationId = extra['conversation_id'] as String? ?? '';
      _name = extra['name'] as String? ?? 'Connection';
      _photo = extra['photo'] as String? ?? '';
      _otherUserId = extra['other_user_id'] as String? ?? '';
    }
    _myId = ref.read(authProvider).user?.id ?? ref.read(sessionStoreProvider).userId ?? '';
    _bootstrap();
  }

  Future<void> _bootstrap() async {
    if (_conversationId.isEmpty) {
      setState(() {
        _error = 'Conversation unavailable.';
        _loading = false;
      });
      return;
    }
    try {
      await ref.read(outboxProvider).flush(ref.read(apiProvider));
      final history = await guard(() => ref.read(apiProvider).history(_conversationId));
      if (!mounted) return;
      _merge(history.messages);
      setState(() => _loading = false);
      _markRead();
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.message;
        _loading = false;
      });
    }
    _connect();
  }

  void _connect() {
    if (_disposed) return;
    try {
      final channel = WebSocketChannel.connect(Uri.parse(ref.read(apiProvider).wsUrl()));
      _channel = channel;
      _subscription = channel.stream.listen(
        _onSocketData,
        onDone: _onSocketClosed,
        onError: (_) => _onSocketClosed(),
        cancelOnError: true,
      );
    } catch (_) {
      _scheduleReconnect();
    }
  }

  void _onSocketClosed() {
    if (_disposed) return;
    _scheduleReconnect();
  }

  void _scheduleReconnect() {
    if (_disposed) return;
    _reconnectTimer?.cancel();
    _reconnectTimer = Timer(const Duration(seconds: 2), () async {
      if (_disposed) return;
      await _sync();
      _connect();
    });
  }

  void _onSocketData(dynamic raw) {
    if (raw is! String) return;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map) return;
      if (decoded['type'] != 'message.created') return;
      final payload = decoded['message'];
      if (payload is! Map) return;
      final message = ChatMessage.fromJson(payload.cast<String, dynamic>());
      if (message.conversationId != _conversationId) return;
      _merge([message]);
      _markRead();
    } catch (_) {
      // Ignore malformed frames; sync is the source of truth.
    }
  }

  Future<void> _sync() async {
    if (_conversationId.isEmpty) return;
    try {
      final result = await guard(() => ref.read(apiProvider).sync(
            _conversationId,
            afterSeq: _lastSeq,
          ));
      _merge(result.messages);
      _markRead();
    } catch (_) {
      // Reconnect loop will retry.
    }
  }

  void _merge(List<ChatMessage> incoming) {
    if (incoming.isEmpty) return;
    final ids = _messages.map((m) => m.id).toSet();
    final clientIds = _messages.map((m) => m.clientMsgId).toSet();
    var changed = false;
    for (final message in incoming) {
      if (message.seq > _lastSeq) _lastSeq = message.seq;
      if (ids.contains(message.id)) continue;
      final pendingIndex = _messages.indexWhere(
        (m) => m.clientMsgId == message.clientMsgId && m.pending,
      );
      if (pendingIndex >= 0) {
        _messages[pendingIndex] = message;
        ids.add(message.id);
        changed = true;
        continue;
      }
      if (clientIds.contains(message.clientMsgId)) continue;
      _messages.add(message);
      ids.add(message.id);
      clientIds.add(message.clientMsgId);
      changed = true;
    }
    if (!changed) return;
    _messages.sort((a, b) => a.seq.compareTo(b.seq));
    if (mounted) setState(() {});
    _scrollToEnd();
  }

  void _scrollToEnd() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scroll.hasClients) return;
      _scroll.animateTo(
        _scroll.position.maxScrollExtent,
        duration: const Duration(milliseconds: 220),
        curve: Curves.easeOut,
      );
    });
  }

  void _markRead() {
    if (_conversationId.isEmpty || _lastSeq == 0) return;
    ref.read(apiProvider).markRead(_conversationId, _lastSeq).catchError((_) {});
  }

  Future<void> _send() async {
    final text = _composer.text.trim();
    if (text.isEmpty || _sending) return;
    final clientId = const Uuid().v4();
    final optimistic = ChatMessage(
      id: 'local-$clientId',
      conversationId: _conversationId,
      senderId: _myId,
      clientMsgId: clientId,
      seq: _lastSeq + 1,
      contentType: 'text',
      body: text,
      createdAt: DateTime.now(),
      pending: true,
    );
    setState(() {
      _messages.add(optimistic);
      _sending = true;
      _composer.clear();
    });
    _scrollToEnd();

    await ref.read(outboxProvider).enqueue(
          clientMsgId: clientId,
          conversationId: _conversationId,
          body: text,
        );

    try {
      final sent = await guard(() => ref.read(apiProvider).sendMessage(
            _conversationId,
            clientMsgId: clientId,
            body: text,
          ));
      await ref.read(outboxProvider).remove(clientId);
      if (!mounted) return;
      setState(() {
        final index = _messages.indexWhere((m) => m.clientMsgId == clientId);
        if (index >= 0) _messages[index] = sent;
        if (sent.seq > _lastSeq) _lastSeq = sent.seq;
      });
    } on ApiException {
      if (!mounted) return;
      setState(() {
        final index = _messages.indexWhere((m) => m.clientMsgId == clientId);
        if (index >= 0) _messages[index] = _messages[index].copyWith(pending: false, failed: true);
      });
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _retry(ChatMessage message) async {
    setState(() {
      final index = _messages.indexWhere((m) => m.clientMsgId == message.clientMsgId);
      if (index >= 0) _messages[index] = _messages[index].copyWith(failed: false, pending: true);
    });
    try {
      final sent = await guard(() => ref.read(apiProvider).sendMessage(
            _conversationId,
            clientMsgId: message.clientMsgId,
            body: message.body,
          ));
      await ref.read(outboxProvider).remove(message.clientMsgId);
      setState(() {
        final index = _messages.indexWhere((m) => m.clientMsgId == message.clientMsgId);
        if (index >= 0) _messages[index] = sent;
      });
    } on ApiException {
      setState(() {
        final index = _messages.indexWhere((m) => m.clientMsgId == message.clientMsgId);
        if (index >= 0) _messages[index] = _messages[index].copyWith(failed: true, pending: false);
      });
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      ref.read(outboxProvider).flush(ref.read(apiProvider));
      _sync();
      if (_channel == null) _connect();
    }
  }

  @override
  void dispose() {
    _disposed = true;
    WidgetsBinding.instance.removeObserver(this);
    _reconnectTimer?.cancel();
    _subscription?.cancel();
    _channel?.sink.close();
    _composer.dispose();
    _scroll.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(
        titleSpacing: 0,
        title: Row(
          children: [
            AvatarCircle(url: _photo, radius: 18),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(_name, style: theme.textTheme.labelLarge, overflow: TextOverflow.ellipsis),
                  Text('Verified member', style: theme.textTheme.bodySmall?.copyWith(fontSize: 10)),
                ],
              ),
            ),
          ],
        ),
        actions: [
          IconButton(
            tooltip: 'Safety',
            onPressed: () => context.push('/safety', extra: {
              'reported_id': _otherUserId,
              'name': _name,
              'conversation_id': _conversationId,
            }),
            icon: const Icon(Icons.shield_outlined),
          ),
        ],
      ),
      body: Column(
        children: [
          Expanded(
            child: _loading
                ? const Center(child: CircularProgressIndicator(color: Tokens.accent))
                : _error != null
                    ? Center(child: ErrorBanner(message: _error!))
                    : _messages.isEmpty
                        ? const EmptyState(
                            icon: Icons.edit_outlined,
                            title: 'A considered beginning',
                            body: 'Mention something specific from their profile. '
                                'Thoughtful first notes get thoughtful replies.',
                          )
                        : ListView.builder(
                            controller: _scroll,
                            padding: const EdgeInsets.all(Tokens.spaceMd),
                            itemCount: _messages.length,
                            itemBuilder: (context, i) {
                              final message = _messages[i];
                              final mine = message.senderId == _myId;
                              return _Bubble(
                                message: message,
                                mine: mine,
                                onRetry: () => _retry(message),
                              );
                            },
                          ),
          ),
          Container(
            padding: EdgeInsets.fromLTRB(
              Tokens.spaceMd,
              Tokens.spaceSm,
              Tokens.spaceMd,
              MediaQuery.of(context).viewPadding.bottom + Tokens.spaceSm,
            ),
            decoration: const BoxDecoration(
              color: Tokens.surface,
              border: Border(top: BorderSide(color: Tokens.stoneSoft)),
            ),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                Expanded(
                  child: TextField(
                    controller: _composer,
                    minLines: 1,
                    maxLines: 4,
                    maxLength: 4000,
                    textCapitalization: TextCapitalization.sentences,
                    decoration: const InputDecoration(
                      hintText: 'Write with intention…',
                      counterText: '',
                      isDense: true,
                    ),
                    onSubmitted: (_) => _send(),
                  ),
                ),
                const SizedBox(width: Tokens.spaceSm),
                Container(
                  height: 44,
                  width: 44,
                  decoration: const BoxDecoration(color: Tokens.accent, shape: BoxShape.circle),
                  child: IconButton(
                    onPressed: _send,
                    tooltip: 'Send',
                    icon: const Icon(Icons.arrow_upward, color: Tokens.ivory, size: 20),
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

class _Bubble extends StatelessWidget {
  const _Bubble({required this.message, required this.mine, required this.onRetry});

  final ChatMessage message;
  final bool mine;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final time = DateFormat.jm().format(message.createdAt);
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        margin: const EdgeInsets.only(bottom: Tokens.spaceSm),
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
        constraints: BoxConstraints(maxWidth: MediaQuery.of(context).size.width * 0.76),
        decoration: BoxDecoration(
          color: mine ? Tokens.accent : Tokens.surfaceCard,
          borderRadius: BorderRadius.only(
            topLeft: const Radius.circular(Tokens.radiusCard),
            topRight: const Radius.circular(Tokens.radiusCard),
            bottomLeft: Radius.circular(mine ? Tokens.radiusCard : 4),
            bottomRight: Radius.circular(mine ? 4 : Tokens.radiusCard),
          ),
          border: mine ? null : Border.all(color: Tokens.stone),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Text(
              message.body,
              style: theme.textTheme.bodyMedium?.copyWith(
                color: mine ? Tokens.ivory : Tokens.ink,
                height: 1.4,
              ),
            ),
            const SizedBox(height: 4),
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  time,
                  style: theme.textTheme.bodySmall?.copyWith(
                    fontSize: 10,
                    color: mine ? Tokens.ivory.withOpacity(0.7) : Tokens.taupe,
                  ),
                ),
                if (mine) ...[
                  const SizedBox(width: 4),
                  Icon(
                    message.failed
                        ? Icons.error_outline
                        : message.readAt != null
                            ? Icons.done_all
                            : message.pending
                                ? Icons.schedule
                                : Icons.done,
                    size: 13,
                    color: message.failed
                        ? Colors.white
                        : Tokens.ivory.withOpacity(0.75),
                  ),
                  if (message.failed)
                    GestureDetector(
                      onTap: onRetry,
                      child: Padding(
                        padding: const EdgeInsets.only(left: 6),
                        child: Text('Retry',
                            style: theme.textTheme.labelSmall?.copyWith(
                              color: Tokens.ivory,
                              decoration: TextDecoration.underline,
                            )),
                      ),
                    ),
                ],
              ],
            ),
          ],
        ),
      ),
    );
  }
}
