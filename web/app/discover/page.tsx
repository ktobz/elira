import type { Metadata } from "next";
import { DossierRail } from "@/components/discover/DossierRail";
import { LeftRail } from "@/components/discover/LeftRail";
import { SwipeDeck } from "@/components/discover/SwipeDeck";
import { AppHeader } from "@/components/shell/AppHeader";

export const metadata: Metadata = {
  title: "Discover — ELIRA",
  description: "Bumble-speed mechanics with editorial intention. Swipe, note, connect.",
};

export default function DiscoverPage() {
  return (
    <div className="min-h-screen">
      <AppHeader />
      <main className="mx-auto max-w-[1440px] px-5 pb-20 pt-6 sm:px-6">
        <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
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
            <span className="inline-flex items-center gap-1.5 rounded-full border border-olive-border bg-olive-light px-3 py-1.5 text-olive">
              <span className="h-1.5 w-1.5 rounded-full bg-olive" />
              Intentional mode
            </span>
            <span className="hidden rounded-full border border-surface-border bg-white px-3 py-1.5 sm:inline-flex">
              Tue · 21:40
            </span>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-7 lg:grid-cols-[260px_minmax(0,1fr)] xl:grid-cols-[260px_minmax(0,560px)_380px]">
          <LeftRail />
          <div className="mx-auto w-full max-w-[560px]">
            <SwipeDeck />
          </div>
          <DossierRail />
        </div>
      </main>
    </div>
  );
}
