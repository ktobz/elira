"use client";

import { useEffect, useMemo, useState } from "react";
import { ArrowRight, RotateCcw, Sparkles } from "lucide-react";
import { ActionDock } from "@/components/discover/ActionDock";
import { SwipeCard } from "@/components/discover/SwipeCard";
import { useSwipeKeyboard } from "@/hooks/useSwipeKeyboard";
import { interact, isUuid } from "@/lib/backend";
import { useInboxStore } from "@/store/useInboxStore";
import { useSwipeStore } from "@/store/useSwipeStore";
import { useToastStore } from "@/store/useToastStore";
import type { Profile } from "@/data/profiles";

const suggestions = [
  "That Leica detail caught me.",
  "Sunday markets, same ritual.",
  "I have a question about your non-negotiable.",
];

export function SwipeDeck() {
  const deck = useSwipeStore((s) => s.deck);
  const index = useSwipeStore((s) => s.index);
  const history = useSwipeStore((s) => s.history);
  const noteDraft = useSwipeStore((s) => s.noteDraft);
  const setNoteDraft = useSwipeStore((s) => s.setNoteDraft);
  const connect = useSwipeStore((s) => s.connect);
  const pass = useSwipeStore((s) => s.pass);
  const superConnect = useSwipeStore((s) => s.superConnect);
  const undo = useSwipeStore((s) => s.undo);
  const reset = useSwipeStore((s) => s.reset);

  const [photoIndex, setPhotoIndex] = useState(0);
  const [noteOpen, setNoteOpen] = useState(false);

  const current = deck[index];
  const upcoming = useMemo(() => deck.slice(index + 1, index + 3), [deck, index]);

  useEffect(() => {
    setPhotoIndex(0);
  }, [current?.id]);

  useEffect(() => {
    if (noteDraft.length > 0) setNoteOpen(true);
  }, [noteDraft]);

  const stepPhoto = (direction: 1 | -1) => {
    if (!current) return;
    setPhotoIndex((prev) => (prev + direction + current.photos.length) % current.photos.length);
  };

  const syncInteraction = async (
    profile: Profile,
    action: "like" | "pass" | "super_like",
    note?: string,
  ) => {
    if (!isUuid(profile.id)) return; // curated fallback deck, no remote identity
    try {
      const result = await interact(profile.id, action, note);
      if (result.matched) {
        useToastStore
          .getState()
          .show(
            `It’s a match with ${profile.name}. Your 24-hour first-note window is open.`,
            "match",
          );
        useInboxStore.getState().load();
      }
    } catch (error) {
      useToastStore
        .getState()
        .show(
          error instanceof Error ? error.message : "That action could not reach the API.",
          "error",
        );
    }
  };

  const handleConnect = () => {
    if (!current) return;
    const profile = current;
    const note = noteDraft;
    connect(note);
    void syncInteraction(profile, "like", note);
  };

  const handleSuper = () => {
    if (!current) return;
    const profile = current;
    const note = noteDraft;
    superConnect(note);
    void syncInteraction(profile, "super_like", note);
  };

  const handlePass = () => {
    if (!current) return;
    const profile = current;
    pass();
    void syncInteraction(profile, "pass");
  };

  const openDossier = () => {
    document.getElementById("dossier")?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  useSwipeKeyboard({
    onNextPhoto: () => stepPhoto(1),
    onOpenDossier: openDossier,
    onToggleNote: () => setNoteOpen((open) => !open),
    onConnect: handleConnect,
    onPass: handlePass,
  });

  if (!current) {
    return (
      <div className="flex h-[640px] flex-col items-center justify-center rounded-[28px] border border-dashed border-surface-border bg-white p-10 text-center shadow-luxury">
        <span className="mb-4 grid h-14 w-14 place-items-center rounded-full bg-terracotta-light text-terracotta">
          <Sparkles size={22} />
        </span>
        <h2 className="font-serif text-3xl tracking-tight text-obsidian">Today’s set is complete</h2>
        <p className="mt-3 max-w-sm text-sm leading-relaxed text-obsidian-muted">
          ELIRA introduces a small, considered selection each morning. You reviewed{" "}
          {Math.min(index, 14)} of 14 impressions at an intentional pace.
        </p>
        <div className="mt-6 flex gap-3">
          <button
            type="button"
            onClick={undo}
            disabled={history.length === 0}
            className="focus-ring inline-flex items-center gap-2 rounded-full border border-surface-border bg-white px-5 py-2.5 text-xs font-semibold text-obsidian transition hover:border-obsidian disabled:opacity-40"
          >
            <RotateCcw size={14} /> Rewind
          </button>
          <button
            type="button"
            onClick={reset}
            className="focus-ring inline-flex items-center gap-2 rounded-full bg-terracotta px-5 py-2.5 text-xs font-semibold text-white shadow-terracottaGlow transition hover:bg-terracotta-hover"
          >
            Begin again <ArrowRight size={14} />
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col">
      <div className="relative h-[min(68vh,640px)] w-full">
        {upcoming
          .slice()
          .reverse()
          .map((profile, reversedIndex) => {
            const depth = upcoming.length - reversedIndex;
            return (
              <SwipeCard
                key={profile.id}
                profile={profile}
                active={false}
                depth={depth}
                photoIndex={0}
                onPhotoStep={() => {}}
                onConnect={() => {}}
                onPass={() => {}}
                onOpenDossier={() => {}}
              />
            );
          })}

        <SwipeCard
          key={current.id}
          profile={current}
          active
          depth={0}
          photoIndex={photoIndex}
          onPhotoStep={stepPhoto}
          onConnect={handleConnect}
          onPass={handlePass}
          onOpenDossier={openDossier}
          note={noteDraft}
        />
      </div>

      {noteOpen && (
        <div className="mt-4 rounded-2xl border border-surface-border bg-white p-4 shadow-luxury">
          <div className="mb-2 flex items-center justify-between">
            <p className="eyebrow">Attach a note</p>
            <span className="text-[10px] text-obsidian-light">{noteDraft.length}/240</span>
          </div>
          <textarea
            value={noteDraft}
            onChange={(event) => setNoteDraft(event.target.value.slice(0, 240))}
            rows={2}
            placeholder={`Write something only you would notice about ${current.name}…`}
            className="focus-ring w-full resize-none rounded-xl border border-surface-border bg-surface-light px-3.5 py-2.5 text-sm text-obsidian placeholder:text-obsidian-light"
          />
          <div className="mt-2 flex flex-wrap gap-1.5">
            {suggestions.map((suggestion) => (
              <button
                key={suggestion}
                type="button"
                onClick={() => setNoteDraft(suggestion)}
                className="rounded-full border border-surface-border bg-surface-light px-2.5 py-1 text-[10px] text-obsidian-muted transition hover:border-terracotta hover:text-terracotta"
              >
                {suggestion}
              </button>
            ))}
          </div>
        </div>
      )}

      <ActionDock
        onRewind={undo}
        onPass={handlePass}
        onConnect={handleConnect}
        onSuper={handleSuper}
        onNote={() => setNoteOpen((open) => !open)}
        noteOpen={noteOpen}
        canUndo={history.length > 0}
      />
    </div>
  );
}
