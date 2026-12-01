"use client";

import { useState } from "react";
import { ArrowRight, Lock, ShieldCheck, Sparkles } from "lucide-react";
import { DEMO_EMAIL } from "@/lib/backend";
import { useSessionStore } from "@/store/useSessionStore";

export function SignInGate() {
  const signIn = useSessionStore((s) => s.signIn);
  const demoSignIn = useSessionStore((s) => s.demoSignIn);
  const loading = useSessionStore((s) => s.loading);
  const error = useSessionStore((s) => s.error);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  return (
    <div className="mx-auto w-full max-w-[420px] rounded-3xl border border-surface-border bg-white p-7 shadow-luxury">
      <p className="eyebrow flex items-center gap-2">
        <Lock size={12} className="text-terracotta" /> Member access
      </p>
      <h1 className="mt-2 font-serif text-[28px] leading-tight tracking-tight text-obsidian">
        Sign in to your ELIRA deck
      </h1>
      <p className="mt-2 text-[12px] leading-relaxed text-obsidian-muted">
        Your introductions, admirers and conversations in one considered place.
      </p>

      <form
        className="mt-6 space-y-3"
        onSubmit={(event) => {
          event.preventDefault();
          signIn(email, password);
        }}
      >
        <label className="block text-[11px] font-medium text-obsidian-muted">
          Email
          <input
            type="email"
            required
            autoComplete="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            className="focus-ring mt-1 w-full rounded-xl border border-surface-border bg-surface-light px-3.5 py-2.5 text-sm text-obsidian"
            placeholder="you@example.com"
          />
        </label>
        <label className="block text-[11px] font-medium text-obsidian-muted">
          Password
          <input
            type="password"
            required
            minLength={10}
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            className="focus-ring mt-1 w-full rounded-xl border border-surface-border bg-surface-light px-3.5 py-2.5 text-sm text-obsidian"
            placeholder="At least 10 characters"
          />
        </label>

        {error && (
          <p className="rounded-xl border border-terracotta/30 bg-terracotta-light px-3 py-2 text-[11px] text-terracotta">
            {error}
          </p>
        )}

        <button
          type="submit"
          disabled={loading}
          className="focus-ring inline-flex w-full items-center justify-center gap-2 rounded-full bg-terracotta px-5 py-3 text-[12px] font-semibold text-white shadow-terracottaGlow transition hover:bg-terracotta-hover disabled:opacity-60"
        >
          {loading ? "Signing in…" : "Sign in"} <ArrowRight size={14} />
        </button>
      </form>

      <div className="my-4 flex items-center gap-3 text-[10px] uppercase tracking-[0.16em] text-obsidian-light">
        <span className="h-px flex-1 bg-surface-border" />
        or
        <span className="h-px flex-1 bg-surface-border" />
      </div>

      <button
        type="button"
        onClick={demoSignIn}
        disabled={loading}
        className="focus-ring inline-flex w-full items-center justify-center gap-2 rounded-full border border-surface-border bg-surface-light px-5 py-3 text-[12px] font-semibold text-obsidian transition hover:border-obsidian disabled:opacity-60"
      >
        <Sparkles size={14} className="text-terracotta" /> Enter the demo account
      </button>
      <p className="mt-3 text-center text-[10px] text-obsidian-light">
        {DEMO_EMAIL} · preview access
      </p>

      <div className="mt-5 flex items-start gap-2 rounded-xl border border-olive-border bg-olive-light px-3 py-2.5 text-[10px] leading-relaxed text-olive">
        <ShieldCheck size={14} className="mt-0.5 shrink-0" />
        Sessions are bound to this device. Tokens rotate on refresh; signing out revokes this device
        only.
      </div>
    </div>
  );
}
