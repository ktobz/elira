"use client";

import { Heart, MessageSquareText, RotateCcw, Star, X } from "lucide-react";

type Props = {
  onRewind: () => void;
  onPass: () => void;
  onConnect: () => void;
  onSuper: () => void;
  onNote: () => void;
  noteOpen: boolean;
  canUndo: boolean;
};

function DockButton({
  label,
  onClick,
  children,
  disabled,
  className = "",
}: {
  label: string;
  onClick: () => void;
  children: React.ReactNode;
  disabled?: boolean;
  className?: string;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      title={label}
      aria-label={label}
      className={`focus-ring group relative grid place-items-center rounded-full border transition disabled:cursor-not-allowed disabled:opacity-40 ${className}`}
    >
      {children}
      <span className="pointer-events-none absolute -bottom-7 whitespace-nowrap rounded-md bg-obsidian px-2 py-1 text-[9px] font-medium text-white opacity-0 transition group-hover:opacity-100">
        {label}
      </span>
    </button>
  );
}

export function ActionDock({
  onRewind,
  onPass,
  onConnect,
  onSuper,
  onNote,
  noteOpen,
  canUndo,
}: Props) {
  return (
    <div className="mt-7 flex flex-col items-center gap-4">
      <div className="flex items-center gap-3">
        <DockButton
          label="Rewind"
          onClick={onRewind}
          disabled={!canUndo}
          className="h-11 w-11 border-surface-border bg-white text-obsidian-muted shadow-luxury hover:border-obsidian hover:text-obsidian"
        >
          <RotateCcw size={16} />
        </DockButton>

        <DockButton
          label="Pass"
          onClick={onPass}
          className="h-14 w-14 border-surface-container bg-surface-container text-obsidian-muted shadow-luxury hover:border-obsidian/30 hover:text-obsidian"
        >
          <X size={22} strokeWidth={1.8} />
        </DockButton>

        <button
          type="button"
          onClick={onConnect}
          title="Connect"
          aria-label="Connect"
          className="focus-ring group relative grid h-[68px] w-[68px] place-items-center rounded-full bg-terracotta text-white shadow-terracottaGlow transition hover:-translate-y-0.5 hover:bg-terracotta-hover active:translate-y-0 active:scale-95"
        >
          <Heart size={26} fill="currentColor" strokeWidth={1.6} />
          <span className="pointer-events-none absolute -bottom-7 whitespace-nowrap rounded-md bg-obsidian px-2 py-1 text-[9px] font-medium text-white opacity-0 transition group-hover:opacity-100">
            Connect
          </span>
        </button>

        <DockButton
          label="SuperSwipe"
          onClick={onSuper}
          className="h-14 w-14 border-prestige-gold/50 bg-white text-prestige-gold shadow-luxury hover:bg-prestige-noir hover:text-prestige-gold"
        >
          <Star size={20} fill="currentColor" strokeWidth={1.5} />
        </DockButton>

        <DockButton
          label="Direct note"
          onClick={onNote}
          className={`h-11 w-11 border-surface-border bg-white text-obsidian-muted shadow-luxury hover:border-terracotta hover:text-terracotta ${
            noteOpen ? "border-terracotta text-terracotta" : ""
          }`}
        >
          <MessageSquareText size={16} />
        </DockButton>
      </div>

      <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-[10px] font-medium uppercase tracking-[0.12em] text-obsidian-light">
        <span className="inline-flex items-center gap-1.5">
          <kbd className="rounded border border-surface-border bg-white px-1.5 py-0.5 text-[9px] shadow-sm">←</kbd>
          Pass
        </span>
        <span className="inline-flex items-center gap-1.5">
          <kbd className="rounded border border-surface-border bg-white px-1.5 py-0.5 text-[9px] shadow-sm">→</kbd>
          Connect
        </span>
        <span className="inline-flex items-center gap-1.5">
          <kbd className="rounded border border-surface-border bg-white px-1.5 py-0.5 text-[9px] shadow-sm">Space</kbd>
          Photos
        </span>
        <span className="inline-flex items-center gap-1.5">
          <kbd className="rounded border border-surface-border bg-white px-1.5 py-0.5 text-[9px] shadow-sm">↑</kbd>
          Full dossier
        </span>
        <span className="inline-flex items-center gap-1.5">
          <kbd className="rounded border border-surface-border bg-white px-1.5 py-0.5 text-[9px] shadow-sm">N</kbd>
          Note
        </span>
      </div>
    </div>
  );
}
