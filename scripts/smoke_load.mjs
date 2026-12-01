// Lightweight local load smoke, runnable without k6.
//   node scripts/smoke_load.mjs
//   BASE=... REQUESTS=5000 CONCURRENCY=200 node scripts/smoke_load.mjs
//
// Exits non-zero if discovery p99 >= 300 ms or the error rate is >= 1%.
// Node's fetch client serialises heavily under load on Windows; use the Go harness\n// (scripts/loadtest) or k6 for throughput measurements. This is a liveness smoke.

import fs from "node:fs";

const BASE = process.env.BASE || "http://localhost:8080";
const REQUESTS = Number(process.env.REQUESTS || 500);
const CONCURRENCY = Number(process.env.CONCURRENCY || 10);
const EMAIL = process.env.DEMO_EMAIL || "demo.viewer@elira.dev";
const PASSWORD = process.env.DEMO_PASSWORD || "demo-password-123";

const device = `smoke-${Date.now()}`;
const login = await fetch(`${BASE}/v1/auth/login`, {
  method: "POST",
  headers: { "Content-Type": "application/json", "X-Device-ID": device },
  body: JSON.stringify({ email: EMAIL, password: PASSWORD }),
});
if (!login.ok) {
  console.error(`login failed: ${login.status} ${await login.text()}`);
  process.exit(2);
}
const token = (await login.json()).tokens.access_token;
const headers = { Authorization: `Bearer ${token}`, "X-Device-ID": device };

const durations = [];
let errors = 0;
let next = 0;

async function worker() {
  for (;;) {
    const n = next++;
    if (n >= REQUESTS) return;
    const start = performance.now();
    try {
      const res = await fetch(
        `${BASE}/v1/discovery?radius_km=25&min_age=18&max_age=60&limit=7`,
        { headers },
      );
      await res.arrayBuffer();
      if (!res.ok) errors++;
    } catch {
      errors++;
    }
    durations.push(performance.now() - start);
  }
}

const started = Date.now();
await Promise.all(Array.from({ length: CONCURRENCY }, worker));
const elapsed = Date.now() - started;

durations.sort((a, b) => a - b);
const pct = (p) => durations[Math.min(durations.length - 1, Math.floor((p / 100) * durations.length))];
const stats = {
  base: BASE,
  requests: REQUESTS,
  concurrency: CONCURRENCY,
  elapsed_ms: elapsed,
  rps: Math.round((REQUESTS / elapsed) * 1000),
  errors,
  error_rate: errors / REQUESTS,
  p50_ms: +pct(50).toFixed(1),
  p95_ms: +pct(95).toFixed(1),
  p99_ms: +pct(99).toFixed(1),
  max_ms: +durations[durations.length - 1].toFixed(1),
};

fs.mkdirSync("scripts/results", { recursive: true });
fs.writeFileSync("scripts/results/smoke.json", JSON.stringify(stats, null, 2));
console.log(JSON.stringify(stats, null, 2));

const failed = stats.p99_ms >= 300 || stats.error_rate >= 0.01;
if (failed) {
  console.error("FAIL: discovery p99 or error rate outside budget");
  process.exit(1);
}
console.log("PASS: discovery p99 < 300 ms and errors < 1%");
