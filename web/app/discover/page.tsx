"use client";

import { useEffect, useState } from "react";
import { AlertCircle, RefreshCw } from "lucide-react";
import { SignInGate } from "@/components/auth/SignInGate";
import { DossierRail } from "@/components/discover/DossierRail";
import { LeftRail } from "@/components/discover/LeftRail";
import { SwipeDeck } from "@/components/discover/SwipeDeck";
import { AppHeader } from "@/components/shell/AppHeader";
import { discovery as fetchDiscovery } from "@/lib/backend";
import { discoveryCardToProfile } from "@/lib/mapProfiles";
import { useInboxStore } from "@/store/useInboxStore";
import { useSessionStore } from "@/store/useSessionStore";
import { useSwipeStore } from "@/store/useSwipeStore";

export default function DiscoverPage() {
  const hydrated = useSessionStore((s) => s.hydrated);
  const authenticated = useSessionStore((s) => s.authenticated);
  const loadDeck = useSwipeStore((s) => s.loadDeck);
  const loadInbox = useInboxStore((s) => s.load);

  const [status, setStatus] = useState<"idle" | "loading" | "ready" | "error">("idle");
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);

  useEffect(() => {
    if (!hydrated) return;
    if (!authenticated) {
      setStatus("idle");
      setError(null);
      return;
    }

    let cancelled = false;
    setStatus("loading");
    setError(null);

    (async () => {
      try {
        const response = await fetchDiscovery({ radiusKm: 50, limit: 7 });
        if (cancelled) return;
        const mapped = (response.data ?? []).map(discoveryCardToProfile);
        loadDeck(mapped);
        setStatus("ready");
        if (!mapped.length) {
          setError("No live introductions are available right now. Showing curated dossiers.");
        }
        void loadInbox();
      } catch (err) {
        if (cancelled) return;
        const message =
          err instanceof Error ? err.message : "The live deck could not be reached. Showing curated dossiers.";
        setError(message);
        setStatus("error");
        loadDeck([]); // curated fallback deck
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [hydrated, authenticated, reloadTick, loadDeck, loadInbox]);

  if (!hydrated) {
    return (
      <div className="min-h-screen">
        <AppHeader />
        <main className="mx-auto flex max-w-[1440px] items-center justify-center px-6 py-32">
          <div className="h-10 w-10 animate-spin rounded-full border-2 border-surface-border border-t-terracotta" />
        </main>
      </div>
    );
  }

  if (!authenticated) {
    return (
      <div className="min-h-screen">
        <AppHeader />
        <main className="mx-auto grid max-w-[1180px] items-center gap-12 px-6 py-14 lg:grid-cols-[1fr_0.9fr]">
          <SignInGate />
          <aside className="hidden lg:block">
            <p className="eyebrow">A slower introduction</p>
            <h2 className="mt-2 max-w-[18ch] font-serif text-[38px] leading-tight tracking-tight text-obsidian">
              Seven considered introductions, once a day.
            </h2>
            <p className="mt-4 max-w-[42ch] text-[13px] leading-relaxed text-obsidian-muted">
              Read the dossier, hear a reflection, then choose with intention. Mutual interest opens a
              24-hour window for the first note — never an endless feed.
            </p>
            <div className="mt-6 overflow-hidden rounded-3xl border border-surface-border bg-white shadow-luxury">
              <img
                src="https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=1200&q=80"
                alt="ELIRA member"
                className="h-[360px] w-full object-cover"
              />
              <div className="flex items-center justify-between gap-3 p-4 text-[11px] text-obsidian-muted">
                <span className="inline-flex items-center gap-1.5">
                  <span className="h-1.5 w-1.5 rounded-full bg-olive" /> Verified members
                </span>
                <span>Paris · Le Marais</span>
              </div>
            </div>
          </aside>
        </main>
      </div>
    );
  }

  return (
    <div className="min-h-screen">
      <AppHeader />
      <main className="mx-auto max-w-[1440px] px-5 pb-20 pt-6 sm:px-6">
        <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
          <div>
            <p className="eyebrow">Today · Paris</p>
            <h1 className="mt-1 font-serif text-[34px] leading-none tracking-tight text-obsidian">
              Discover
            </h1>
            <p className="mt-2 text-[12px] text-obsidian-muted">
              Seven considered introductions · refreshed at midnight
            </p>
          </div>
          <div className="flex items-center gap-2 text-[10px] font-medium uppercase tracking-[0.14em] text-obsidian-light">
            <span className="hidden rounded-full border border-surface-border bg-white px-3 py-1.5 sm:inline-flex">
              Tue · 21:40
            </span>
          </div>
        </div>

        {error && (
          <div className="mb-5 flex flex-wrap items-center gap-3 rounded-2xl border border-terracotta/30 bg-terracotta-light px-4 py-3 text-[12px] text-terracotta">
            <AlertCircle size={15} className="shrink-0" />
            <p className="flex-1">{error}</p>
            <button
              type="button"
              onClick={() => setReloadTick((tick) => tick + 1)}
              className="focus-ring inline-flex items-center gap-1.5 rounded-full border border-terracotta/30 bg-white px-3 py-1.5 text-[10px] font-semibold text-terracotta"
            >
              <RefreshCw size={12} /> Retry
            </button>
          </div>
        )}

        <div className="grid grid-cols-1 gap-7 lg:grid-cols-[260px_minmax(0,1fr)] xl:grid-cols-[260px_minmax(0,560px)_380px]">
          <LeftRail />
          <div className="mx-auto w-full max-w-[560px]">
            {status === "loading" ? (
              <div className="flex h-[min(68vh,640px)] flex-col gap-5">
                <div className="flex-1 animate-pulse rounded-[28px] border border-surface-border bg-surface-container" />
                <div className="mx-auto h-16 w-64 animate-pulse rounded-full bg-surface-container" />
                <p className="text-center text-[10px] uppercase tracking-[0.16em] text-obsidian-light">
                  Preparing today’s introductions
                </p>
              </div>
            ) : (
              <SwipeDeck />
            )}
          </div>
          <DossierRail />
        </div>
      </main>
    </div>
  );
}
