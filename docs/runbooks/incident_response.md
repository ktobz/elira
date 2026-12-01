# Incident response runbook

## Severity

| Sev | Definition | Response | Comms |
|---|---|---|---|
| SEV1 | Data breach, payments cannot complete at all, messaging down, safety queue blocked for critical reports | Page on-call now; incident lead named | Status page ≤ 30 min; user notice |
| SEV2 | Degraded discovery, partial payment failures, verification queue > 2× SLA | On-call + owner in 30 min | Status page if > 30 min |
| SEV3 | Single provider glitch with fallback, slow non-critical jobs | Business hours | Internal note |
| Safety | Real-world harm, CSAM, credible threat | Safety lead immediately | Legal + authorities per policy |

## First 15 minutes

1. Acknowledge the page; create an incident channel and a timestamped log.
2. Name an incident lead and a comms owner.
3. Stabilise: roll back the last deploy, flip the feature flag, or fail over —
   whichever is fastest and reversible.
4. Protect data and people: do not delete logs or evidence; preserve the database.
5. Post an initial status update with what is known and what is not.

## Status page template

```text
[Investigating] We are investigating reports of <symptom> affecting <area>.
Safety, blocking and message delivery are prioritised. Next update in 30 minutes.

[Identified] The cause is <cause>. We have applied <mitigation> and are monitoring.

[Resolved] <Area> is operating normally as of <time>. Duration: <minutes>.
We will publish a review within five business days.
```

## Playbooks

### Payment provider outage (peak night)

- Checkout returns `502 provider_error`; existing subscriptions untouched.
- Do not retry charges automatically more than the provider recommends.
- Show in-app copy: “Payments are temporarily unavailable; your membership is
  not affected.”
- Payments and safety are never shed to save cost. Shed non-critical discovery
  extras first.
- Once restored, reconcile webhooks for the window; refund duplicates idempotently.

### Messaging delay or loss report

- Confirm writes succeed (DB-first) before investigating live delivery.
- Clients recover via `GET /v1/messages/sync`; verify no gaps in `seq`.
- If a node is unhealthy, drain it; clients reconnect and sync.
- Never declare “no loss” without a sync diff proving continuity.

### Moderation spike

- Pull reviewers from non-critical queues; critical first.
- Temporarily reduce matching exposure only if review capacity is exceeded —
  documented decision, not a silent change.
- If a scam wave is detected, add the pattern to detection, notify affected users,
  and preserve evidence.

### Suspected data breach

- Contain: revoke keys/tokens, rotate `JWT_KEYS` and provider secrets, isolate
  affected hosts, preserve logs.
- Assess: what data, whose, how many; whether evidence or verification media was
  involved.
- Notify per NDPA and contractual timelines; involve counsel.
- Force logout all sessions (`RevokeAllSessions` path via password-change or token
  rotation) and require re-authentication.

### False ban wave

- Freeze automated enforcement; restore affected accounts from audit logs.
- Notify users with a plain-language correction.
- Root cause: threshold, model or guideline; add a canary and guardrail metric.

## Rollback

- API and web: redeploy the previous image; migrations follow expand/contract so
  the previous binary remains compatible.
- Feature flags: kill switch for discovery ranking experiments, chat extras and
  payments promo — never for block/report.
- Payments and safety changes are frozen during high-risk windows.

## Post-incident review (within 5 business days)

- Timeline with timestamps and decisions.
- User impact and duration; money impact if any.
- What detection missed and how alerting changes.
- Action items with owner and date; link them to the backlog.
- Update runbooks and tests so the failure is reproducible.
