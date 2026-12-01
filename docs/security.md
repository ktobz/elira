# Security, privacy and abuse model

## Token lifecycle

- Access token: JWT HS256, 15-minute lifetime, includes `sub` (user), `dev`
  (device id), `jti`, issuer and audience. Keys are a comma-separated rotation
  set: the first signs, all verify. Rotating means prepending a new key and
  retiring the oldest after the access TTL.
- Refresh token: 32 random bytes, base64url. Stored as SHA-256 in
  `refresh_tokens`, bound to `device_id`, rotated on every use. Reuse of a rotated
  token is rejected. Logout, password change and account deletion revoke tokens.
- Device identifier is generated once per install and kept in the platform
  keystore (Flutter) or `localStorage` (web client). A stolen refresh token
  presented from another device fails the binding check.
- Authorization failures do not distinguish “no such account” from “wrong
  password”; the login path still performs a bcrypt comparison to blunt timing
  oracles.
- Single-use email/phone verification tokens are generated with the same opaque
  token helper and stored hashed. (Provider wiring is the next integration.)

## Threat model

| Threat | Control | Proof |
|---|---|---|
| Credential stuffing / brute force | per-IP auth budget (20/min default), bcrypt cost 12, generic errors | `auth_test.go`, rate limiter unit tests |
| Account takeover via stolen refresh token | hashed storage, device binding, rotation, reuse rejection, revoke-all on password change | `TestAuthTokenLifecycle` |
| Token theft from device | keystore storage, short access TTL, server-side revocation, logout | manual + lifecycle tests |
| Rate limit bypass via IP rotation | per-account and per-device keys layered with per-IP keys; Redis when multi-node | `internal/platform/ratelimit` |
| Scraping discovery | auth required, 7-result cap, cursor paging, per-account budget, blocks applied in SQL | load test + `discovery` tests |
| Spam rings / fake accounts | device id, signup velocity limits (per IP), verification gate, reporting + blocking, seed only in dev | moderation runbook |
| Romance scams | report taxonomy with severity, evidence capture, block severs contact instantly, safety copy in-app | `TestVerticalSlice` safety path |
| Impersonation / photo spoofing | liveness + government ID review queue; verification tier shown as a badge; report reason `impersonation` | `verification` package + admin queue |
| CSAM / exploitation | `critical` severity routed to 1-hour review; evidence preserved encrypted; law-enforcement handoff procedure; never redistribute content | moderation policy + incident runbook |
| Revenge images | report `inappropriate`/`threat`, immediate block/unmatch, evidence snapshot, removal policy | moderation policy |
| Webhook forgery | HMAC-SHA512 over raw body, constant-time compare, event key idempotency | `payments_test.go` |
| Duplicate charges | server-derived price, unique provider tx id, idempotency key per checkout, webhook replay inert | `TestPaymentsWebhookStateMachine` |
| Admin overreach | admin token isolated from user auth; every verification decision writes `audit_logs`; admin routes cannot read chat content | `verification` audit insert |
| Data exfiltration via logs | request ids and paths logged; no bodies, tokens, messages or evidence are logged | `httpx.Logger` |

## Data protection

- Postgres encryption at rest is the provider’s responsibility in production
  (managed disk encryption); backups are encrypted and stored in a separate region.
- Evidence snapshots are AES-256-GCM encrypted with a key derived from
  `EVIDENCE_KEY`; ciphertext only, decrypted by the safety tooling, never exposed
  by an API.
- Verification media is referenced by opaque object keys; raw media never enters
  the application database.
- Logs exclude message bodies, verification payloads and tokens.
- Analytics events (when added) must carry no message content and no sensitive
  profile fields; retention and lineage are reviewed before shipping.

## NDPA / privacy checklist (Nigeria Data Protection Act 2023)

- [x] Lawful basis recorded at signup (contract + safety); 18+ gate enforced.
- [x] Data inventory: account, profile, location, messages, verification
  references, payment references, audit logs.
- [x] Purpose limitation: discovery, safety, billing; no sale of personal data.
- [x] Retention: messages and profile content removed on purge; reports retained
  12 months; payment records 7 years; audit logs per policy.
- [x] Access and deletion endpoints: `/v1/account/export`, `DELETE /v1/account`,
  30-day cooling-off, purge worker.
- [x] Vendor DPAs required for verification, payments, maps, email, push,
  analytics and moderation; each listed with purpose, data shared, renewal and
  owner.
- [ ] Named DPO and breach notification contact (organisational action).
- [ ] Cross-border transfer assessment for any vendor outside Nigeria.
- [ ] Age assurance beyond self-declaration where local enforcement requires it.

## Law enforcement and child safety

1. Preserve, do not delete: encryption at rest means evidence survives.
2. Escalate CSAM and credible threats to the safety lead immediately; the 1-hour
   SLA applies.
3. Only the safety lead may respond to law-enforcement requests, using the legal
   request template that records scope, requester identity and legal basis.
4. Never disclose more than the request requires; log every disclosure.
5. Report CSAM to the relevant authority and follow mandatory reporting rules in
   the operating jurisdiction.

## Release gate

Security review is a launch blocker. Required evidence: this model reviewed and
signed off; token lifecycle tests green; rate limit configuration recorded per
environment; key rotation performed once in staging; dependency scan clean; admin
access list reviewed.
