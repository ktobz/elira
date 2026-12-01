# ELIRA — Luxury web experience

Next.js 14 (App Router) + TypeScript strict + Tailwind + Framer Motion + Zustand.

```powershell
npm install
npm run dev      # http://localhost:3000
npm run build && npm run start
```

## Pages

- `/` — editorial landing: hero, floating interest pills, curated interests,
  messaging pillars, ELIRA NOIR circles, pricing, auto-rotating phone preview.
- `/discover` — three-column desktop deck:
  - Left: Liked You beeline, intentional pacing, 24-hour "awaiting first word"
    rings.
  - Centre: stacked swipe cards with drag physics, photo segments, Connect/Pass
    stamps, rewind / pass / connect / SuperSwipe / note dock, keyboard hints.
  - Right: member dossier with resonance gauge, vitals, ritual prompt, real
    audio reflection, analog archives, impression field, trust seal.

## Interaction

| Key | Action |
|---|---|
| `←` | Pass |
| `→` | Connect |
| `Space` | Next photo |
| `↑` | Jump to dossier |
| `N` | Toggle note composer |

Drag the top card right past 120 px to connect, left to pass. All deck state is
in `store/useSwipeStore.ts`; undo restores the previous card and removes it from
the connected/passed buckets.

## Audio

`hooks/useVoicePlayer.ts` plays real audio (`public/audio/canal-saint-martin.wav`
is a generated ambient clip) with a shared registry so only one note plays at a
time. Click the waveform to seek; the bars animate only while playing.

## Design tokens

Defined in `tailwind.config.ts` and `app/globals.css`: canvas `#FFFFFF`,
surface `#FCFBF9 / #F6F3EE / #F0ECE6`, border `#ECE8E2`, terracotta `#B85827`,
obsidian `#1A1816`, olive `#5E6D55`, prestige `#121110 / #C5A880`.

## Data

`data/profiles.ts` holds the curated dossiers, beeline teasers, 24-hour matches,
curated interest taxonomy and pricing. Replace it with API fetches to connect the
Go backend (`/v1/discovery`, `/v1/conversations`, `/v1/media`).

## Live backend

The deck is a view over the Go API, not a mock:

- `lib/backend.ts` � device id, token storage, silent refresh, discovery,
  beeline, conversations, interactions.
- `store/useSessionStore.ts` � sign in / demo sign in / sign out, session
  bootstrap, refresh validation.
- `store/useInboxStore.ts` � beeline count/list and unread counts.
- `/messages` loads conversations, thread history, live WebSocket delivery,
  reconnect sync and read receipts; optimistic sends can be retried.
- `/discover` gates on session, then maps API cards to dossiers
  (`lib/mapProfiles.ts`). Connect/pass call `/v1/interactions` with idempotency
  keys; a mutual like raises the match toast with the 24-hour window.
- `app/api/status/route.ts` � server-side probe of the Go `/healthz`.

```powershell
copy .env.local.example .env.local   # NEXT_PUBLIC_ELIRA_API=http://localhost:8080/v1
```

Demo credentials: `demo.viewer@elira.dev` / `demo-password-123`. If the API is
down or unauthenticated, the app falls back to the curated dossiers and says so.