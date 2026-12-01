"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useInboxStore } from "@/store/useInboxStore";
import { useSessionStore } from "@/store/useSessionStore";
import { BadgeCheck, Crown, Lock, LogOut } from "lucide-react";

const nav = [
  { label: "Discover", href: "/discover", badge: null as number | null, accent: true },
  { label: "Liked You", href: "/discover#beeline", badge: 14 },
  { label: "Messages", href: "/messages", badge: 2 },
  { label: "Circles & Salons", href: "/#circles", badge: null },
];

export function AppHeader() {
  const pathname = usePathname();
  const authenticated = useSessionStore((s) => s.authenticated);
  const hydrated = useSessionStore((s) => s.hydrated);
  const signOut = useSessionStore((s) => s.signOut);
  const beelineCount = useInboxStore((s) => s.beelineCount);
  const unread = useInboxStore((s) => s.unread);

  const badges: Record<string, number | null> = {
    Discover: null,
    "Liked You": authenticated ? beelineCount || null : 14,
    Messages: authenticated ? unread || null : 2,
    "Circles & Salons": null,
  };


  return (
    <header className="sticky top-0 z-50 border-b border-surface-border bg-white/85 backdrop-blur-xl">
      <div className="mx-auto flex h-[68px] max-w-[1440px] items-center gap-6 px-6">
        <Link href="/" className="focus-ring flex shrink-0 items-baseline gap-2 rounded-lg">
          <span className="font-serif text-[22px] font-semibold uppercase tracking-[0.22em] text-obsidian">
            ELIRA
          </span>
          <span className="hidden h-1 w-1 rounded-full bg-terracotta sm:block" />
          <span className="hidden text-[10px] font-semibold uppercase tracking-[0.18em] text-obsidian-muted sm:block">
            Paris
          </span>
        </Link>

        <nav className="no-scrollbar mx-auto flex items-center gap-1 overflow-x-auto rounded-full border border-surface-border bg-surface-light p-1 shadow-luxury">
          {nav.map((item) => {
            const base = item.href.split("#")[0];
            const active = base === pathname && (base !== "/" || item.accent);
            return (
              <Link
                key={item.label}
                href={item.href}
                className={`focus-ring relative flex items-center gap-2 whitespace-nowrap rounded-full px-4 py-2 text-[12px] font-medium transition ${
                  active
                    ? "bg-obsidian text-white shadow-sm"
                    : "text-obsidian-muted hover:bg-white hover:text-obsidian"
                }`}
              >
                {active && item.label === "Discover" && (
                  <span className="h-1.5 w-1.5 rounded-full bg-terracotta" />
                )}
                {item.label}
                {badges[item.label] != null && (
                  <span
                    className={`ml-0.5 rounded-full px-1.5 py-0.5 text-[10px] font-semibold tabular-nums ${
                      active ? "bg-white/15 text-white" : "bg-terracotta-light text-terracotta"
                    }`}
                  >
                    {badges[item.label]}
                  </span>
                )}
              </Link>
            );
          })}
        </nav>

        <div className="flex shrink-0 items-center gap-3">
          {hydrated && !authenticated && (
            <Link
              href="/discover"
              className="focus-ring hidden rounded-full border border-surface-border bg-white px-4 py-2 text-[11px] font-semibold text-obsidian transition hover:border-obsidian sm:flex"
            >
              Sign in
            </Link>
          )}
          {authenticated && (
            <button
              type="button"
              title="Sign out"
              aria-label="Sign out"
              onClick={async () => {
                await signOut();
                useInboxStore.getState().reset();
                window.location.href = "/";
              }}
              className="focus-ring grid h-9 w-9 place-items-center rounded-full border border-surface-border bg-white text-obsidian-muted transition hover:border-obsidian hover:text-obsidian"
            >
              <LogOut size={14} />
            </button>
          )}
          <button
            type="button"
            className="focus-ring hidden items-center gap-2 rounded-full border border-prestige-gold/40 bg-prestige-noir px-3.5 py-2 text-[10px] font-semibold uppercase tracking-[0.14em] text-prestige-gold transition hover:border-prestige-gold md:flex"
          >
            <Lock size={12} strokeWidth={2.2} />
            ELIRA NOIR · Tier I
            <Crown size={12} />
          </button>

          <button
            type="button"
            className="focus-ring group relative h-10 w-10 rounded-full border border-surface-border p-0.5"
            aria-label="Your profile"
          >
            <img
              src="https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=120&q=80"
              alt="Your profile"
              className="h-full w-full rounded-full object-cover"
            />
            <span className="absolute -bottom-0.5 -right-0.5 grid h-4 w-4 place-items-center rounded-full border-2 border-white bg-olive text-white">
              <BadgeCheck size={9} />
            </span>
          </button>
        </div>
      </div>
    </header>
  );
}
