# Trust & safety operations

## Report taxonomy → severity → SLA

| Reason code | Severity | First human review | Notes |
|---|---|---|---|
| `threat`, `exploitation`, `csam`, `self_harm`, `violence` | critical | ≤ 1 hour, 24/7 | Preserve evidence; escalate to safety lead; law-enforcement path |
| `harassment`, `impersonation`, `solicitation`, `scam` | high | ≤ 4 hours | Block is immediate; evidence snapshot attached when requested |
| everything else (`inappropriate`, `other`) | normal | ≤ 24 hours | May be batched with quality sampling |

The server computes severity from the reason, writes `sla_deadline`, and emits
`safety.report.created` to the outbox for the review queue. Reporting always
creates a block and severs the match in the same transaction, so contact stops
before review begins.

## Evidence

- When requested and a conversation exists, the last 10 messages between reporter
  and reported are snapshotted and sealed with AES-256-GCM before storage.
- Only the safety tooling can open evidence. It is never returned by a public
  endpoint and never logged.
- Retention: 12 months for report evidence unless a legal hold applies.
- Do not screenshot evidence into ticket systems or chat tools.

## Decision workflow

1. Triage by severity, then age within severity.
2. Check account age, verification tier, report history, block history, device
   signals (when available) and the evidence snapshot.
3. Decide: no action, warning, temporary restriction, permanent removal, or
   escalation. Write the reason in plain language.
4. Notify the user of the outcome without exposing the reporter.
5. Appeal: one appeal per decision, answered within 72 hours (target 48).
6. Calibration: re-review 10% of decisions weekly; disagreements update the
   guidelines, not the individual quietly.

## Enforcement ladder

| Offence | First | Second | Third | Fourth |
|---|---|---|---|---|
| Community guideline breach | warning + education | 7-day messaging restriction | 30-day restriction | permanent removal |
| Harassment / impersonation | restriction or removal depending on severity | — | — | — |
| Threats, exploitation, CSAM | immediate removal + escalation | — | — | — |

Severe violations skip the ladder. Every decision writes an `audit_log` row with
actor, target, action and timestamp.

## Reviewer care

- Rotate critical-queue shifts every 2 hours; no reviewer handles critical content
  for a full shift.
- Two-person rule for CSAM and credible threats.
- Access to counselling and a documented debrief after critical incidents.
- Quality reviews focus on guidelines and tooling, never public blame.
- Staffing plan: at least two trained reviewers for the first market; a third on
  call for peak evenings and weekends.

## Metrics reviewed weekly alongside growth

- Reports per 1,000 active members, by severity.
- Median and p90 time to first human review vs SLA.
- Appeal rate, appeal uphold rate, average appeal response time.
- False-report rate from sampled audits; repeat-offender rate.
- Share of reporters who feel safe after the outcome (in-app survey).
- Verification approval rate and median review time.

## Fail conditions

If critical reports miss the 1-hour SLA for two consecutive days, or sampled
precision falls below the agreed bar, the response is to add staff, narrow
automation thresholds, or reduce growth — never to loosen review.

## Moderator API

- `GET /v1/admin/reports?status=pending|reviewing|resolved|dismissed|all`
  (header `X-Admin-Token`) returns reports ordered critical → high → normal, then
  by SLA deadline, with reporter/reported display names and whether encrypted
  evidence is attached.
- `POST /v1/admin/reports/{id}/decision` with `{"action":"dismiss|warn|ban",
  "reason":"…"}`. `ban` immediately revokes refresh tokens, hides the member from
  discovery/matches/messaging, severs existing matches, and writes an audit row
  plus a `safety.report.decided` outbox event. A second decision returns 409.
- Evidence ciphertext is never returned by these endpoints; reviewers open it
  through internal tooling only.