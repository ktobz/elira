# ELIRA

High-trust, intentional dating platform. Go API + PostGIS + Redis, a Flutter
mobile client, and a working web client served from the API.

This repository is a buildable vertical slice, not a slide deck: real schema,
real transactions, real idempotency, real tests.

```
.
├── backend/            Go API, WebSocket hub, outbox worker, migrations, tests
│   ├── cmd/            server, worker, migrate, seed
│   ├── internal/       auth, profile, discovery, matching, messaging, safety,
│   │                   payments, verification, account, ws, httpapi, webui
│   └── test/           integration suite (vertical slice, ws reconnect, payments)
├── mobile/             Flutter app (Riverpod, go_router, dio, secure storage, outbox)
├── contracts/          OpenAPI 3.1 specification
├── scripts/            k6 discovery load test
├── docs/               architecture, security, moderation, runbooks
└── docker-compose.yml  PostGIS, Redis, API, worker
```

## Quick start (Windows PowerShell)

Postgres and Redis are published on **55432** and **56379** so they do not clash
with other local projects.

```powershell
docker compose up -d db redis

$env:DATABASE_URL = "postgres://elira:elira@localhost:55432/elira?sslmode=disable"
$env:REDIS_URL    = "redis://localhost:56379/0"

cd backend
go run ./cmd/migrate up
go run ./cmd/seed          # demo members + demo login
go run ./cmd/server        # http://localhost:8080
go run ./cmd/worker        # outbox: exports, notifications, account purge (optional)
```

Open **http://localhost:8080** (or `Start-Process http://localhost:8080`) and use:

```
demo.viewer@elira.dev
demo-password-123
```

The website is the same code path as the API: register, profile setup, discovery,
like → match, chat over WebSocket with reconnect sync, safety report/block,
membership checkout with the mock provider, and privacy settings.

## Tests

Integration tests need Postgres and are skipped when `TEST_DATABASE_URL` is unset.

```powershell
docker compose up -d db
$env:TEST_DATABASE_URL = "postgres://elira:elira@localhost:55432/elira_test?sslmode=disable"
cd backend
go test ./... -count=1
```

What the suite proves:

| Test | Proof |
|---|---|
| `TestVerticalSlice` | register → verify → discovery → like → mutual match → message sync → checkout → duplicate webhook → report with encrypted evidence → block severs match → export/pause/resume/delete |
| `TestReconnectNoLossNoDuplication` | sockets killed six times mid-stream; sync returns exactly `1..N` sequences, zero loss, zero duplicates; duplicate `client_msg_id` returns the same row |
| `TestPaymentsWebhookStateMachine` | bad signature rejected; replay inert; distinct duplicate event does not duplicate subscription; decline isolated; refund revokes access; restore idempotent; cancel at period end |
| `TestAuthTokenLifecycle` | 18+ gate, duplicate email, refresh rotation, reuse rejection, device binding, revoke-all on password change, logout |
| `TestModerationBan` | admin queue ordering, critical severity, encrypted evidence flag, ban decision, double-decision conflict, banned login, match/messaging exclusion, audit row |
| `TestMediaUploadAndServe` | multipart upload of a real PNG, byte-for-byte serve, rejection of text/tiny/anonymous uploads, unknown-name 404 |
| `TestNotificationPreferences` | defaults, partial merge, HH:MM validation, at-least-one-channel rule, persistence |
| `TestBeelineRevealsAdmirers` | likes + super likes surface newest-first with notes; responding removes them; blocking empties the beeline |
| `TestVoiceNoteFlow` | WAV upload + byte serve, text rejection, voice message persisted and recovered by sync |
| `TestAccountExportArchive` | real ZIP built from account/profile/messages/billing, 409 before ready, owner-only download, idempotent rebuild |
| `TestMatchWindowIsTwentyFourHours` | match expiry is 24 hours from the mutual like |
| `TestFanoutAcrossNodesWithoutDuplicates` | origin delivers locally once, remote node receives via the bus, origin ignores its own echo |
| Unit tests | JWT rotation/expiry, price table, HMAC signatures, cursor codec, age math, severity mapping, AES-GCM evidence |

Verified locally: `go build ./...`, `go vet ./...`, `go test ./...` all green
against PostgreSQL 16 + PostGIS 3.4.

## Luxury web experience (Next.js, port 3000)

`web/` is the editorial ELIRA web application specified with Bumble-speed mechanics
and a warm luxury system: white stone surfaces, hairline borders, terracotta
anchors, Playfair Display + Plus Jakarta Sans.

```powershell
cd web
npm install
npm run build
npm run start        # http://localhost:3000
# or: npm run dev
```

What is inside:

- `app/page.tsx` — public landing page: hero with floating passion pills, curated
  interests grid, thoughtful-messaging pillars, ELIRA NOIR salons, pricing
  (Essential / Premium / Preferred), and an auto-rotating phone preview.
- `app/discover/page.tsx` — three-column desktop experience: Beeline, pacing and
  24-hour reply timers on the left; the swipe deck in the centre; the full member
  dossier, resonance gauge, ritual prompt, voice reflection, archives and
  impression field on the right. Loads `/v1/discovery`, `/v1/beeline` and
  `/v1/matches` after demo/email sign-in.
- `app/messages/page.tsx` — live conversations: thread list, history, optimistic
  send with retry, WebSocket delivery, reconnect sync from the last sequence and
  read receipts, all against the Go API.
- `components/discover/SwipeCard.tsx` — Framer Motion drag physics: rotation
  follows the pointer, Connect / Pass thresholds at ±120 px, stamped overlays,
  photo progress segments and tappable photo zones.
- `components/audio/VoiceNotePlayer.tsx` + `hooks/useVoicePlayer.ts` — real audio
  playback with animated waveform, scrubbing, elapsed time and page-wide
  mutual-exclusion (starting one note pauses another).
- `store/useSwipeStore.ts` — Zustand deck state: `connect`, `pass`,
  `superConnect`, `undo`, pacing counters, notes, impressions.
- `hooks/useSwipeKeyboard.ts` — desktop shortcuts: `?` pass, `?` connect,
  `Space` next photo, `?` dossier, `N` attach a note.

The app is wired to the live Go backend:

- `/discover` shows a sign-in gate, then loads `/v1/discovery` and `/v1/beeline`
  with a device-bound session (demo login included).
- Likes, passes and super likes call `/v1/interactions` with idempotency keys;
  mutual likes surface the 24-hour first-note message.
- Beeline counts and unread message counts in the header/left rail come from the
  API. Local dossiers (`data/profiles.ts`) supply the editorial extras (role,
  ritual, archives, audio) and act as an offline fallback.
- `/api/status` is a server-side probe of `GET /healthz` on the Go API.
- Set `NEXT_PUBLIC_ELIRA_API` (default `http://localhost:8080/v1`) and copy
  `web/.env.local.example` to `web/.env.local` if needed.
## Web client

Embedded in the Go binary (`backend/internal/webui/static`) and served at `/`:

- Warm Editorial Luxury tokens: `#FCF9F4` linen, `#1C1613` espresso,
  `#B85827` terracotta, `#5A6B4E` verified olive; Playfair Display + Inter.
- Auth with device binding, in-memory + localStorage session, silent refresh.
- Discovery with radius/verified filters, editorial cards, pass/like,
  match celebration, demo seeding.
- Connections: 24-hour match windows, conversations with unread counts.
- Chat: WebSocket live delivery, reconnect + `/messages/sync`, local outbox retry,
  read receipts, safety entry point.
- Membership: USD/NGN tiers, checkout through the configured provider, restore,
  cancel at period end.
- Safety: taxonomy, evidence toggle, report + block, blocked list.
- Beeline: `GET /v1/beeline` reveals who liked you, with notes and super likes.
- Voice notes: `POST /v1/media/voice` accepts WAV/MP3/OGG and messages can carry `content_type=voice`.
- Data export: the worker builds a real ZIP (account, profile, messages, billing) and `/v1/account/exports/{id}/download` serves it owner-only.
- Photo uploads: validated JPEG/PNG (magic bytes + dimensions), served from the API with immutable caching.
- Notification preferences: quiet hours and push/email/SMS channels.
- Settings: profile, verification submission, ghost mode, location precision,
  export, pause, delete with cooling-off, sign-out.

## Mobile client (Flutter)

`mobile/` contains the Flutter implementation of the same flows (Riverpod,
`go_router`, dio with refresh retry, `cached_network_image` memory caps,
`flutter_secure_storage`, SQLite outbox, WebSocket + sync). Flutter is not
installed in this environment, so it is source-complete but not compiled here.

```powershell
cd mobile
flutter pub get
flutter run --dart-define=ELIRA_API=http://10.0.2.2:8080/v1   # Android emulator
```

For iOS simulator use `http://localhost:8080/v1`.

## Load test

```powershell
# Go harness: browser-grade keep-alive, real concurrency, exit code on failure
cd scripts/loadtest
go run . -base http://localhost:8080 -requests 5000 -concurrency 20
go run . -base http://localhost:8080 -duration 60s -concurrency 100
```

Measured locally (2026-11-28, Docker Desktop, API + DB containers):

| Concurrency | rps | p50 | p95 | p99 | Errors | Result |
|---|---|---|---|---|---|---|
| 20 | 1,070 | 16 ms | 37 ms | **74 ms** | 0 | **PASS** |
| 100 (same Docker network) | 562 | 126 ms | 495 ms | 950 ms | 0 | FAIL |

The high-concurrency failure is an environment artifact, measured not guessed:
Postgres inside its container does 2,284 tps (4.4 ms), but the same query over
the Windows Docker bridge costs 21.9–44.9 ms per round trip. The API meets the
300 ms p99 budget at the ~1,070 rps this host can sustain. The 5,000-concurrent
target must be proven on staging with co-located Postgres; see
`docs/runbooks/load_testing.md` for the full numbers, root cause and degradation
ladder. `k6` remains available in `scripts/load_test.js` for distributed runs.

`DB_MAX_CONNS` (default 50) sizes the pgx pool; raise it when database round-trip
latency is high, within the database's `max_connections` budget.

## Configuration

| Variable | Purpose | Default |
|---|---|---|
| `DATABASE_URL` | Postgres + PostGIS | `…localhost:5432/elira` |
| `DB_MAX_CONNS` | pgx pool size | 50 |
| `MEDIA_DIR` | profile photo + voice + export storage | `./data/media` |
| `MATCH_WINDOW_HOURS` | hours before an unanswered match expires | 24 |
| `REDIS_URL` | presence + rate limits (optional) | unset → in-memory fallback |
| `JWT_KEYS` | comma-separated rotation set | dev key |
| `ACCESS_TOKEN_TTL` / `REFRESH_TOKEN_TTL` | token lifetimes | 15m / 720h |
| `PAYMENT_PROVIDER` | `mock` or `paystack` | `mock` |
| `PAYSTACK_SECRET_KEY` / `PAYSTACK_WEBHOOK_SECRET` | provider + HMAC | unset |
| `PRICE_CURATED_USD_CENTS` … | server-side price table | 2900 / 5900 / 2500000 / 5000000 |
| `EVIDENCE_KEY` | AES key material for report evidence | dev key |
| `REPORT_SLA_CRITICAL` / `HIGH` / `NORMAL` | review deadlines | 1h / 4h / 24h |
| `RATE_AUTH_PER_MIN` / `WRITE` / `READ` | per-account/IP budgets | 20 / 120 / 600 |
| `ADMIN_TOKEN` | admin + dev seed header | `dev-admin-token` |

## Documentation

- `docs/architecture.md` — services, schema ownership, messaging flow, failure domains
- `docs/security.md` — token lifecycle, threat model, NDPA checklist, law enforcement
- `docs/moderation.md` — taxonomy, SLAs, evidence, appeals, reviewer care, metrics
- `docs/runbooks/disaster_recovery.md` — RPO 1h / RTO 4h drill with commands
- `docs/runbooks/incident_response.md` — severities, comms, payment/breach playbooks
- `docs/runbooks/load_testing.md` — load contract and degradation ladder
- `contracts/openapi.yaml` — OpenAPI 3.1 contract

## Known limits (deliberately not hidden)

- Live WebSocket fan-out uses Redis pub/sub (`elira:ws.events`) when `REDIS_URL`
  is set; without Redis it degrades to per-node delivery. Durability never
  depends on it - sync is the guarantee.
- Paystack and store receipt verification are behind provider interfaces; the
  mock provider is what the suite exercises. Live keys are required to run them.
- Media uploads are stored on local disk under `MEDIA_DIR`; production should swap the media service for object storage with signed URLs and EXIF stripping.
- The Next.js experience is wired to discovery, beeline, matches, interactions and live messaging (text). Voice-note recording inside Next is not wired yet; playback is.
- Ranking is distance + filters, not learned. A learned ranker requires a feature
  store, registry, shadow deployment and bias audit first.
- NDPA organisational items (DPO, cross-border assessment) are marked open in
  `docs/security.md`.
