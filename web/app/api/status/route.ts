import { NextResponse } from "next/server";

export const dynamic = "force-dynamic";

/**
 * Server-side integration probe. Confirms the Next app can reach the Go API
 * from the server runtime, independent of the browser.
 */
export async function GET() {
  const api = process.env.NEXT_PUBLIC_ELIRA_API || "http://localhost:8080/v1";
  const root = api.replace(/\/v1\/?$/, "");
  try {
    const res = await fetch(`${root}/healthz`, { cache: "no-store" });
    const data = await res.json().catch(() => null);
    return NextResponse.json(
      { ok: res.ok, api: root, backend: data },
      { status: res.ok ? 200 : 503 },
    );
  } catch (error) {
    return NextResponse.json(
      { ok: false, api: root, error: error instanceof Error ? error.message : "unreachable" },
      { status: 503 },
    );
  }
}
