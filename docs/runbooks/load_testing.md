# Load testing runbook

## Contract

| Metric | Target |
|---|---|
| Discovery p99 latency | < 300 ms at 25 km radius, 7 results |
| Failed requests | < 1% |
| Concurrent WebSocket connections | 5,000 per node (target) |
| Message transit (client → client) | < 150 ms p95 |

A failed test is a decision point: reduce result size, tighten radius, add an
index, precompute the feed, or accept a slower written target.

## Preconditions

- Server running with rate limits raised for the test:
  ```powershell
  $env:RATE_AUTH_PER_MIN="100000"
  $env:RATE_READ_PER_MIN="10000000"
  $env:RATE_WRITE_PER_MIN="1000000"
  ```
- Demo data seeded: `go run ./cmd/seed` (7 members) or a larger synthetic set.
- `k6` installed. Local runs are a smoke test; the 5,000-user target requires a
  distributed k6 run from multiple load generators.

## Run

Two harnesses are included:

```powershell
# Go harness (authoritative locally; browser-grade keep-alive, real concurrency)
cd scripts/loadtest
go run . -base http://localhost:8080 -requests 5000 -concurrency 20
go run . -base http://localhost:8080 -duration 60s -concurrency 100

# k6 (use from a staging load generator)
k6 run scripts/load_test.js
k6 run -e VUS=5000 -e DURATION=10m -e BASE=https://staging.elira.example scripts/load_test.js
```

Both log in the demo account, drive discovery, and exit non-zero when the
contract is missed. The Go harness writes no file; the k6 script writes
`scripts/results/summary.json`.

## Measured on this machine (2026-11-28)

Docker Desktop on Windows: Postgres and Redis are containers behind the WSL
bridge, API ran both on the host and in a container on the same network.

| Client | Concurrency | Requests | rps | p50 | p95 | p99 | Errors | Result |
|---|---|---|---|---|---|---|---|---|
| Go harness (host) | 20 | 1,500 | 1,070 | 16 ms | 37 ms | **74 ms** | 0 | **PASS** |
| Go harness (same Docker network) | 100 | 8,000 | 562 | 126 ms | 495 ms | 950 ms | 0 | FAIL |
| Node smoke (host) | 10 | 500 | — | — | — | — | 0 | PASS |

Reference measurements that explain the ceiling:

| Measurement | Result |
|---|---|
| pgbench inside the DB container, 10 clients | 2,284 tps, 4.4 ms |
| pgbench from another container over the Docker bridge, 10 clients | 457 tps, 21.9 ms |
| pgbench from another container over the bridge, 80 clients | 1,784 tps, 44.9 ms |
| API sequential discovery (host) | 7–12 ms |

**Root cause of the high-concurrency failure:** the Windows Docker Desktop
network bridge adds ~20–45 ms to every database round trip, and the host port
proxy serialises client connections. The service itself returns in 16 ms at p50
and meets the p99 budget at the throughput this single Docker Desktop host can
sustain (~1,070 rps). The database can do 1,784–2,284 tps when not paying the
bridge penalty, which is enough for 5,000 concurrent members at a realistic
~0.3 requests/second/user.

**What must be proven on staging (not here):** run the 5,000-VU scenario against
an API and Postgres in the same VPC (sub-millisecond database RTT). Do not claim
the 5,000-user target from a Windows laptop.

## Record every run

- p50 / p95 / p99 latency and error rate from `summary.json`.
- Query plan for discovery (`EXPLAIN (ANALYZE, BUFFERS)`), index usage, cache hit
  rate, DB CPU and connections.
- Cost per 1,000 requests at the achieved throughput.
- Any degradation triggered and whether safety paths stayed up.

## Degradation ladder (in order)

1. Serve a cached discovery page per member for a short TTL.
2. Reduce the daily result cap from 7 to 5.
3. Tighten the default radius to 10 km.
4. Add a read replica for discovery queries.
5. Precompute feeds for the top active cohort.

Never shed: block, report, message persistence, payment webhooks, verification
queue writes. Those are safety and money.

## Post-run

Append results to the table below and update the target in writing if it changed.

| Date | VUs | p99 | Errors | Notes |
|---|---|---|---|---|
| 2026-11-28 | 20 | 74 ms | 0 | Docker Desktop local, PASS |
| 2026-11-28 | 100 | 950 ms | 0 | Docker bridge bottleneck, see above |
| _pending_ | 5,000 | — | — | staging with co-located Postgres |
