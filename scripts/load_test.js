// ELIRA discovery load test.
//
//   k6 run scripts/load_test.js
//   k6 run -e VUS=1000 -e DURATION=5m scripts/load_test.js
//
// Thresholds encode the contract: discovery p99 < 300 ms, <1% failed requests.
// Run against a server whose rate limits are raised for the test:
//   RATE_READ_PER_MIN=10000000 RATE_WRITE_PER_MIN=1000000 RATE_AUTH_PER_MIN=100000
//
// A single account is used for the read path. Raise limits or distribute tokens
// across virtual users if you want to test per-account budgets realistically.

import http from "k6/http";
import { check, sleep } from "k6";
import { Trend, Rate } from "k6/metrics";

const BASE = __ENV.BASE || "http://localhost:8080";
const EMAIL = __ENV.DEMO_EMAIL || "demo.viewer@elira.dev";
const PASSWORD = __ENV.DEMO_PASSWORD || "demo-password-123";

const discoveryLatency = new Trend("discovery_latency", true);
const discoveryErrors = new Rate("discovery_errors");

export const options = {
  scenarios: {
    discovery: {
      executor: "constant-vus",
      vus: Number(__ENV.VUS || 200),
      duration: __ENV.DURATION || "60s",
      gracefulStop: "10s",
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    discovery_errors: ["rate<0.01"],
    discovery_latency: ["p(99)<300"],
    checks: ["rate>0.99"],
  },
  summaryTrendStats: ["avg", "min", "med", "p(90)", "p(95)", "p(99)", "max"],
};

export function setup() {
  const device = `k6-${Date.now()}`;
  const login = http.post(
    `${BASE}/v1/auth/login`,
    JSON.stringify({ email: EMAIL, password: PASSWORD }),
    { headers: { "Content-Type": "application/json", "X-Device-ID": device } },
  );
  check(login, { "demo login ok": (r) => r.status === 200 });
  if (login.status !== 200) {
    throw new Error(`login failed (${login.status}): ${login.body}`);
  }
  const body = login.json();
  return { token: body.tokens.access_token, device };
}

export default function (data) {
  const res = http.get(`${BASE}/v1/discovery?radius_km=25&min_age=18&max_age=60&limit=7`, {
    headers: {
      Authorization: `Bearer ${data.token}`,
      "X-Device-ID": data.device,
    },
    tags: { name: "discovery" },
  });

  const ok = check(res, {
    "status 200": (r) => r.status === 200,
    "returns a page": (r) => {
      try {
        const payload = r.json();
        return Array.isArray(payload.data) && payload.data.length <= 7;
      } catch {
        return false;
      }
    },
  });

  discoveryErrors.add(!ok);
  discoveryLatency.add(res.timings.duration);
  sleep(Number(__ENV.SLEEP || 0.5));
}

export function handleSummary(data) {
  const p99 = data.metrics.discovery_latency.values["p(99)"];
  const failed = data.metrics.http_req_failed.values.rate;
  return {
    stdout: `\nELIRA discovery load test\n  p99 latency: ${p99.toFixed(1)} ms (budget 300)\n  failed: ${(failed * 100).toFixed(2)}% (budget <1%)\n`,
    "scripts/results/summary.json": JSON.stringify(data, null, 2),
  };
}
