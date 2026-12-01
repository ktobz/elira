# Disaster recovery runbook

**Objectives:** RPO ≤ 1 hour, RTO ≤ 4 hours. Recovery is not proven until a drill
has been executed and this log updated.

## What must survive

| Data | Store | Recovery priority |
|---|---|---|
| accounts, profiles, matches, messages, reports | PostgreSQL + PostGIS | 1 |
| payments and subscriptions | PostgreSQL (retained 7 years) | 1 (financial) |
| media (photos, verification) | object storage with lifecycle | 2 (keys in DB) |
| presence, rate limits | Redis | none (ephemeral) |

## Backups (production shape)

- Managed PostgreSQL with continuous WAL archiving + daily base backup; backups
  encrypted and replicated to a separate region.
- Object storage versioning on; lifecycle rules keep deleted objects 30 days.
- Retention: 7 daily, 4 weekly, 6 monthly. Quarterly restore test.

## Local drill (Docker)

```powershell
# 1. Take a logical backup
New-Item -ItemType Directory -Force -Path backups | Out-Null
docker exec eliraapp-db-1 pg_dump -U elira -Fc elira > backups/elira_$(Get-Date -Format yyyyMMdd_HHmm).dump

# 2. Simulate loss: drop a scratch database, not production
docker exec eliraapp-db-1 psql -U elira -d postgres -c "DROP DATABASE IF EXISTS elira_restore;"
docker exec eliraapp-db-1 psql -U elira -d postgres -c "CREATE DATABASE elira_restore OWNER elira;"

# 3. Restore
docker cp backups/elira_YYYYMMDD_HHmm.dump eliraapp-db-1:/tmp/elira.dump
docker exec eliraapp-db-1 pg_restore -U elira -d elira_restore --clean --if-exists -j 2 /tmp/elira.dump

# 4. Verify row counts and invariants
docker exec eliraapp-db-1 psql -U elira -d elira_restore -c "SELECT
  (SELECT count(*) FROM users) AS users,
  (SELECT count(*) FROM messages) AS messages,
  (SELECT count(*) FROM payments) AS payments,
  (SELECT count(*) FROM subscriptions) AS subscriptions;"
```

## Point-in-time recovery (managed provider)

1. Declare the incident and record the target timestamp (last known good ≤ 1h).
2. Provision a new instance from the latest base backup and replay WAL to the
   target timestamp.
3. Validate invariants (below). Then repoint `DATABASE_URL` in the secret store.
4. Restart API and worker; watch error rate, queue depth, payment failures.
5. Communicate status page and notify support.

## Validation checklist

- [ ] `schema_migrations` contains every expected version.
- [ ] Newest message `seq` equals `conversations.last_seq` for all conversations.
- [ ] No messages without a conversation; no conversations without a match.
- [ ] Payments: every `succeeded` payment has a subscription or a refund event.
- [ ] Webhook event count unchanged; duplicate event keys impossible.
- [ ] Smoke: login, discovery, send message, sync returns the message.
- [ ] Worker drains `outbox_events` with no retries above threshold.

## Drill log

| Date | Target | Backup | Restore duration | Data loss | Outcome | Owner |
|---|---|---|---|---|---|---|
| _fill after first drill_ | 1h | daily dump | _pending_ | _measure_ | _pending_ | _name_ |

## If the drill fails

Rewrite the published RTO/RPO to what was actually achieved, open an action with
owner and date, and repeat before launch. Do not keep targets that were not met.
