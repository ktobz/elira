"use client";

import { useMemo } from "react";
import { Pause, Play } from "lucide-react";
import { formatTime, useVoicePlayer } from "@/hooks/useVoicePlayer";

type Props = {
  src: string;
  caption: string;
  label?: string;
  durationHint?: string;
};

export function VoiceNotePlayer({
  src,
  caption,
  label = "Voice reflection",
  durationHint = "0:38",
}: Props) {
  const { playing, elapsed, duration, progress, toggle, seek } = useVoicePlayer(src);

  const bars = useMemo(
    () =>
      Array.from({ length: 38 }, (_, i) => {
        const wave = Math.abs(Math.sin(i * 0.62) * Math.cos(i * 0.17));
        return 0.22 + wave * 0.72;
      }),
    [],
  );

  const total = duration > 0 ? duration : 38;

  return (
    <div className="rounded-2xl border border-surface-border bg-surface-light p-4">
      <div className="mb-3 flex items-center justify-between">
        <p className="eyebrow">{label}</p>
        {playing && (
          <span className="flex items-center gap-1.5 text-[10px] font-medium uppercase tracking-[0.14em] text-terracotta">
            <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-terracotta" />
            Playing
          </span>
        )}
      </div>

      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={toggle}
          aria-label={playing ? "Pause voice note" : "Play voice note"}
          className="focus-ring grid h-11 w-11 shrink-0 place-items-center rounded-full bg-terracotta text-white shadow-terracottaGlow transition hover:bg-terracotta-hover active:scale-95"
        >
          {playing ? <Pause size={16} fill="currentColor" /> : <Play size={16} fill="currentColor" className="ml-0.5" />}
        </button>

        <button
          type="button"
          aria-label="Seek within voice note"
          onClick={(event) => {
            const rect = event.currentTarget.getBoundingClientRect();
            seek((event.clientX - rect.left) / rect.width);
          }}
          className="group relative flex h-12 flex-1 items-center gap-[3px] overflow-hidden"
        >
          {bars.map((height, index) => {
            const barProgress = index / bars.length;
            const active = barProgress <= progress;
            return (
              <span
                key={index}
                className={`w-[3px] shrink-0 rounded-full transition-colors duration-150 ${
                  active ? "bg-terracotta" : "bg-surface-container group-hover:bg-surface-border"
                }`}
                style={{
                  height: `${Math.round(height * 100)}%`,
                  transformOrigin: "center",
                  animation: playing
                    ? `pulseBar ${0.9 + (index % 5) * 0.18}s ease-in-out ${index * 0.025}s infinite`
                    : "none",
                }}
              />
            );
          })}
        </button>

        <span className="w-14 shrink-0 text-right font-mono text-[11px] tabular-nums text-obsidian-muted">
          {formatTime(elapsed)}{" "}
          <span className="text-obsidian-light">/ {duration > 0 ? formatTime(duration) : durationHint}</span>
        </span>
      </div>

      <p className="mt-3 text-xs italic text-obsidian-muted">{caption}</p>
      <span className="sr-only">{`Total ${formatTime(total)}`}</span>
    </div>
  );
}
