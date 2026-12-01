# ELIRA architecture

## Runtime topology

```
                       ┌──────────────────────────────┐
   browser / Flutter   │  web client (embedded assets)│
        clients  ──────┤  /  (HTML/CSS/JS)            │
                       └──────────────┬───────────────┘
                                      │ HTTPS
                       ┌──────────────▼───────────────┐
                       │        Go API server          │
                       │  net/http + middleware        │
                       │  ├ auth      ├ profile        │
                       │  ├ discovery ├ matching       │
                       │  ├ messaging ├ safety         │
                       │  ├ payments  ├ verification   │
                       │  ├ account   └ ws hub          │
                       └───┬─────────┬─────────┬───────┘
                           │         │         │
                 ┌─────────▼──┐ ┌────▼─────┐ ┌─▼──────────────┐
                 │ PostgreSQL │ │  Redis   │ │ Payment provider│
                 │ + PostGIS  │ │ presence │ │ Paystack / mock │
                 │ (truth)    │ │ ratelimit│ └────────────────┘
                 └─────────┬──┘ └──────────┘
                           │ outbox_events
                       ┌───▼────────────┐
                       │ outbox worker  │ notifications, exports,
                       │ (cmd/worker)   │ account purge, retries
                       └────────────────┘
```

## Domain ownership

| Package | Owns | Key invariants |
|---|---|---|
| `auth` | users, refresh_tokens | 18+ at signup; bcrypt cost 12; refresh tokens hashed, device-bound, rotated, revoked on password change |
| `profile` | profiles | 2–64 char name; ≤20 interests; ≤12 photos; lat/lng validated |
| `discovery` | read model over profiles/users | stable `(distance_km, user_id)` cursor; excludes swiped, blocked, inactive; max 7 per page; PostGIS GIST index |
| `matching` | interactions, matches, conversations, beeline read model | unique `(actor,target)`; interaction + reciprocal check + match + conversation + outbox in one transaction; beeline excludes responded/blocked admirers |
| `messaging` | messages, conversation seq | `seq` assigned under row lock; unique `(conversation_id, client_msg_id)` and `(conversation_id, seq)`; send + outbox atomic; voice messages carry a validated audio URL |
| `safety` | reports, blocks | report auto-blocks and severs match; evidence AES-256-GCM at rest; SLA per severity |
| `payments` | payments, subscriptions, webhook_events | price derived server-side; unique provider tx; webhook event key makes replays inert |
| `verification` | verification_submissions | one pending per user; approval promotes trust tier + emits event |
| `account` | data_exports, account_deletions | worker builds a real ZIP (account, profile, matches, messages, billing, verification) with 48h download expiry; 30-day cooling-off; purge anonymises but retains payments 7 years |

## Messaging reliability

1. `POST /v1/conversations/{id}/messages` locks the conversation row, increments
   `last_seq`, inserts the message, updates the conversation and writes an outbox
   event — all in one transaction.
2. Live delivery goes through the in-process WebSocket hub. Delivery is
   best-effort by design.
3. Durability is the database. On reconnect the client calls
   `GET /v1/messages/sync?conversation_id=…&after_seq=n` and receives every
   message after `n`. Client `client_msg_id` makes retries idempotent.
4. The test suite kills sockets repeatedly and asserts exactly `1..N` sequences,
   no gaps, no duplicates (`backend/test/websocket_test.go`).

## Failure domains

| Failure | Behaviour |
|---|---|
| Redis down | presence and rate limiting fall back to in-memory; server logs a warning; messaging and safety unaffected |
| Worker down | messages still send (DB-first); notifications/exports/purges queue in `outbox_events` and resume |
| Payment provider down | checkout returns 502 `provider_error`; existing premium untouched; webhooks retried by provider |
| Verification provider down | submissions stay `pending`; manual review continues |
| One API node dies | clients reconnect to another node; sync closes the gap |
| Postgres primary loss | restore from PITR within RTO 4h / RPO 1h (see runbook) |

## Deliberate v1 limits

- Single region; horizontal API nodes behind a load balancer; sticky sessions not
  required because live delivery is best-effort.
- Live WebSocket fan-out uses Redis pub/sub (`elira:ws.events`): the origin
  node delivers locally and ignores its own echo, other nodes deliver once.
  Without Redis it is per-node only; durability still comes from sync.
- Learned ranking is out of scope. Discovery is distance + activity + filters with
  a stable cursor. A learned ranker requires a feature store, model registry,
  shadow deployment and bias audit first.
- Verification and payments use provider interfaces with mock implementations so
  the whole flow is testable offline.

## Environments

| Environment | Data | Payments | Notes |
|---|---|---|---|
| local | Docker PostGIS + Redis | `mock` provider | `go run ./cmd/migrate up && go run ./cmd/seed` |
| staging | separate managed PG + Redis | Paystack test keys | staging parity for migrations and contracts |
| production | managed PG (PITR), Redis | Paystack live / store IAP | secrets from a managed secret store, keys rotated |

Migrations are embedded and applied transactionally, one file per version, exactly
once. Production changes follow expand → backfill → contract.

## Media and beeline

- Profile photos (`POST /v1/media`) and voice notes (`POST /v1/media/voice`)
  validate magic bytes server-side and are served from `/media/{id}` with
  immutable caching. The storage service is an interface boundary so object
  storage can replace the local directory.
- `GET /v1/beeline` returns admirers newest-first with their notes and super-like
  flag, excluding anyone the viewer has already answered or blocked. Responding
  to an admirer removes them from the list in the same interaction transaction.
- Matches expire 24 hours after the mutual like unless a first message is sent
  (`MATCH_WINDOW_HOURS`, default 24).