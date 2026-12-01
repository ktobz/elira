import 'package:path/path.dart' as p;
import 'package:sqflite/sqflite.dart';

import '../network/api_client.dart';

class OutboxEntry {
  const OutboxEntry({
    required this.clientMsgId,
    required this.conversationId,
    required this.body,
  });

  final String clientMsgId;
  final String conversationId;
  final String body;
}

/// Durable, on-device queue for outgoing messages. On low-memory Android
/// handsets that aggressively kill background work, anything not yet accepted
/// by the server survives here and is retried on foreground.
class Outbox {
  Database? _db;

  Future<Database> _open() async {
    final existing = _db;
    if (existing != null) return existing;
    final dir = await getDatabasesPath();
    final db = await openDatabase(
      p.join(dir, 'elira_outbox.db'),
      version: 1,
      onCreate: (db, _) async {
        await db.execute('''
          CREATE TABLE outbox (
            client_msg_id TEXT PRIMARY KEY,
            conversation_id TEXT NOT NULL,
            body TEXT NOT NULL,
            created_at INTEGER NOT NULL
          )
        ''');
      },
    );
    _db = db;
    return db;
  }

  Future<void> enqueue({
    required String clientMsgId,
    required String conversationId,
    required String body,
  }) async {
    final db = await _open();
    await db.insert(
      'outbox',
      {
        'client_msg_id': clientMsgId,
        'conversation_id': conversationId,
        'body': body,
        'created_at': DateTime.now().millisecondsSinceEpoch,
      },
      conflictAlgorithm: ConflictAlgorithm.replace,
    );
  }

  Future<List<OutboxEntry>> pending() async {
    final db = await _open();
    final rows = await db.query('outbox', orderBy: 'created_at ASC');
    return rows
        .map((r) => OutboxEntry(
              clientMsgId: r['client_msg_id'] as String,
              conversationId: r['conversation_id'] as String,
              body: r['body'] as String,
            ))
        .toList(growable: false);
  }

  Future<void> remove(String clientMsgId) async {
    final db = await _open();
    await db.delete('outbox', where: 'client_msg_id = ?', whereArgs: [clientMsgId]);
  }

  /// Retries everything queued. Stops at the first failure so ordering is kept.
  Future<int> flush(Api api) async {
    final entries = await pending();
    var sent = 0;
    for (final entry in entries) {
      try {
        await api.sendMessage(
          entry.conversationId,
          clientMsgId: entry.clientMsgId,
          body: entry.body,
        );
        await remove(entry.clientMsgId);
        sent++;
      } catch (_) {
        break;
      }
    }
    return sent;
  }
}
