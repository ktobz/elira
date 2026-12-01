# ELIRA Flutter client

Source-complete Flutter client for the ELIRA API. Requires Flutter 3.24+.

## Architecture

```
lib/
├── core/
│   ├── network/api_client.dart   dio + auth/device headers + silent refresh
│   ├── outbox/outbox.dart        SQLite queue for messages that outlive the app
│   ├── router/app_router.dart    go_router with auth redirects
│   ├── storage/session_store.dart secure storage for tokens + device id
│   └── theme/tokens.dart         Warm Editorial Luxury tokens and ThemeData
├── data/models.dart              DTOs (no codegen)
├── presentation/screens/         9 screens: sign in, onboarding, discover,
│                                 member profile, my profile, connections, chat,
│                                 match, safety, membership, settings
├── presentation/widgets/         editorial card, pill button, verified badge, empty states
└── state/                        Riverpod providers + auth controller
```

## Behaviour notes

- `X-Device-ID` is generated once and kept in secure storage; refresh tokens are
  bound to it server-side.
- Dio retries one request after a silent refresh. A failed refresh signs the
  session out locally.
- Images are capped (`memCacheWidth` 800) for low-memory Tecno/Infinix devices.
- Chat sends are written to a SQLite outbox before the network call; failures
  stay queued and are retried on foreground. On resume, the screen runs
  `GET /v1/messages/sync` from the last known sequence.
- The composer disables duplicate sends by `client_msg_id`.

## Run

```powershell
flutter pub get
flutter run --dart-define=ELIRA_API=http://10.0.2.2:8080/v1   # Android emulator
flutter build apk --split-per-abi                               # size-conscious release
```

Not compiled in this workspace because the Flutter SDK is not installed here.
