"use client";

import Link from "next/link";
import { ArrowRight, Heart, Lock } from "lucide-react";
import { awaitingFirstWord, beelineCount, beelineTeasers } from "@/data/profiles";
import { useSwipeStore } from "@/store/useSwipeStore";

function CountdownRing({ hoursLeft, totalHours }: { hoursLeft: number; totalHours: number }) {
  const radius = 21;
  const circumference = 2 * Math.PI * radius;
  const ratio = Math.max(0.04, Math.min(1, hoursLeft / totalHours));
  const urgent = hoursLeft <= 6;

  return (
    <div className="relative h-12 w-12">
      <svg viewBox="0 0 48 48" className="h-12 w-12 -rotate-90">
        <circle cx="24" cy="24" r={radius} fill="none" stroke="#ECE8E2" strokeWidth="2.5" />
        <circle
          cx="24"
          cy="24"
          r={radius}
          fill="none"
          stroke={urgent ? "#B85827" : "#5E6D55"}
          strokeWidth="2.5"
          strokeLinecap="round"
          strokeDasharray={circumference}
          strokeDashoffset={circumference * (1 - ratio)}
        />
      </svg>
      <span
        className={`absolute inset-0 grid place-items-center text-[10px] font-semibold tabular-nums ${
          urgent ? "text-terracotta" : "text-olive"
        }`}
      >
        {hoursLeft}h
      </span>
    </div>
  );
}

export function LeftRail() {
  const index = useSwipeStore((s) => s.index);
  const reviewed = Math.min(index, beelineCount);
  const pacing = Math.round((reviewed / beelineCount) * 100);

  return (
    <aside className="hidden space-y-5 lg:block">
      <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
        <div className="flex items-center justify-between">
          <span className="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.14em] text-obsidian">
            <Lock size={13} className="text-terracotta" />
            Liked You
          </span>
          <span className="rounded-full bg-terracotta-light px-2 py-0.5 text-[11px] font-semibold tabular-nums text-terracotta">
            {beelineCount}
          </span>
        </div>

        <div className="mt-4 flex items-center gap-2">
          {beelineTeasers.map((src, i) => (
            <div key={src} className="relative">
              <img
                src={src}
                alt=""
                className="h-12 w-12 rounded-full border border-surface-border object-cover blur-[3px]"
                style={{ transform: `translateX(${i * -2}px)` }}
              />
              <span className="absolute -bottom-1 -right-1 grid h-5 w-5 place-items-center rounded-full border border-white bg-terracotta text-white">
                <Heart size={9} fill="currentColor" />
              </span>
            </div>
          ))}
          <span className="ml-1 text-[11px] leading-tight text-obsidian-muted">+11 more consider you</span>
        </div>

        <Link
          href="/discover#beeline"
          className="focus-ring mt-4 flex w-full items-center justify-center gap-2 rounded-full border border-terracotta/40 bg-terracotta-light px-4 py-2.5 text-[11px] font-semibold text-terracotta transition hover:bg-terracotta hover:text-white"
        >
          Reveal Admirers <ArrowRight size={13} />
        </Link>
        <p className="mt-3 text-[10px] leading-relaxed text-obsidian-light">
          Admirers are members who felt a resonance with your dossier. Reveal one at a time.
        </p>
      </section>

      <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
        <div className="flex items-center justify-between">
          <p className="eyebrow">Intentional pacing</p>
          <span className="inline-flex items-center gap-1.5 text-[10px] font-medium text-olive">
            <span className="h-1.5 w-1.5 rounded-full bg-olive" />
            Optimal
          </span>
        </div>
        <p className="mt-3 font-serif text-[22px] leading-none text-obsidian">
          {reviewed} of {beelineCount} <span className="text-sm font-normal text-obsidian-muted">reviewed</span>
        </p>
        <div className="mt-3 h-1.5 w-full overflow-hidden rounded-full bg-surface-container">
          <div
            className="h-full rounded-full bg-gradient-to-r from-terracotta/60 via-terracotta to-prestige-gold transition-[width] duration-500"
            style={{ width: `${pacing}%` }}
          />
        </div>
        <p className="mt-3 text-[10px] leading-relaxed text-obsidian-light">
          ELIRA deliberately limits rapid swiping. Unhurried attention is the point.
        </p>
      </section>

      <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
        <p className="eyebrow">Awaiting first word</p>
        <p className="mt-1 text-[10px] text-obsidian-light">Mutual connects that expire in 24 hours.</p>

        <ul className="mt-4 space-y-3">
          {awaitingFirstWord.map((match) => (
            <li key={match.id} className="flex items-center gap-3">
              <div className="relative">
                <img src={match.photo} alt={match.name} className="h-11 w-11 rounded-full object-cover" />
                <span className="absolute -bottom-1 -right-1 rounded-full border-2 border-white bg-olive px-1 text-[8px] font-bold text-white">
                  ✓
                </span>
              </div>
              <div className="min-w-0 flex-1">
                <p className="truncate text-[13px] font-medium text-obsidian">{match.name}</p>
                <p className="text-[10px] text-obsidian-light">Waiting for your first note</p>
              </div>
              <CountdownRing hoursLeft={match.hoursLeft} totalHours={match.totalHours} />
            </li>
          ))}
        </ul>
      </section>
    </aside>
  );
}
