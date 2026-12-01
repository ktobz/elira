"use client";

import { useEffect } from "react";
import { Heart, X } from "lucide-react";
import { useToastStore } from "@/store/useToastStore";

export function Toast() {
  const message = useToastStore((s) => s.message);
  const tone = useToastStore((s) => s.tone);
  const clear = useToastStore((s) => s.clear);

  useEffect(() => {
    if (!message) return;
    const timer = setTimeout(clear, 4800);
    return () => clearTimeout(timer);
  }, [message, clear]);

  if (!message) return null;

  return (
    <div className="fixed bottom-6 left-1/2 z-[120] w-[min(92vw,520px)] -translate-x-1/2">
      <div
        className={`flex items-center gap-3 rounded-2xl border px-4 py-3 text-[12px] shadow-luxury backdrop-blur ${
          tone === "match"
            ? "border-terracotta/40 bg-terracotta text-white"
            : tone === "error"
              ? "border-error/30 bg-white text-obsidian"
              : "border-surface-border bg-obsidian text-white"
        }`}
      >
        {tone === "match" ? (
          <span className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-white/15">
            <Heart size={14} fill="currentColor" />
          </span>
        ) : null}
        <p className="flex-1 leading-relaxed">{message}</p>
        <button
          type="button"
          onClick={clear}
          aria-label="Dismiss"
          className="rounded-full p-1 opacity-70 transition hover:opacity-100"
        >
          <X size={14} />
        </button>
      </div>
    </div>
  );
}
