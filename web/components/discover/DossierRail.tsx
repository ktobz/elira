"use client";

import { useEffect, useState } from "react";
import { ArrowUp, BadgeCheck, Languages, MapPin, Ruler, ShieldCheck, Sparkles } from "lucide-react";
import { VoiceNotePlayer } from "@/components/audio/VoiceNotePlayer";
import { useSwipeStore } from "@/store/useSwipeStore";

function ResonanceGauge({ value }: { value: number }) {
  const radius = 26;
  const circumference = 2 * Math.PI * radius;
  const offset = circumference * (1 - value / 100);
  return (
    <div className="relative h-16 w-16">
      <svg viewBox="0 0 64 64" className="h-16 w-16 -rotate-90">
        <circle cx="32" cy="32" r={radius} fill="none" stroke="#ECE8E2" strokeWidth="4" />
        <circle
          cx="32"
          cy="32"
          r={radius}
          fill="none"
          stroke="#B85827"
          strokeWidth="4"
          strokeLinecap="round"
          strokeDasharray={circumference}
          strokeDashoffset={offset}
        />
      </svg>
      <div className="absolute inset-0 grid place-items-center">
        <span className="text-[13px] font-semibold tabular-nums text-obsidian">{value}%</span>
      </div>
    </div>
  );
}

export function DossierRail() {
  const deck = useSwipeStore((s) => s.deck);
  const index = useSwipeStore((s) => s.index);
  const history = useSwipeStore((s) => s.history);
  const saveImpression = useSwipeStore((s) => s.saveImpression);
  const setNoteDraft = useSwipeStore((s) => s.setNoteDraft);

  const profile = deck[index] ?? history[history.length - 1]?.profile;

  const [impression, setImpression] = useState("");
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    setImpression("");
    setSaved(false);
  }, [profile?.id]);

  if (!profile) {
    return (
      <aside id="dossier" className="hidden xl:block">
        <div className="sticky top-[88px] rounded-2xl border border-dashed border-surface-border bg-white p-6 text-center text-sm text-obsidian-muted">
          The dossier will appear here as you review introductions.
        </div>
      </aside>
    );
  }

  return (
    <aside id="dossier" className="hidden xl:block">
      <div className="sticky top-[88px] space-y-4">
        <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
          <div className="flex items-start justify-between gap-3">
            <div>
              <p className="eyebrow">Member dossier</p>
              <h2 className="mt-1 font-serif text-[26px] leading-tight tracking-tight text-obsidian">
                {profile.fullName}
              </h2>
              <p className="mt-1 text-[11px] text-obsidian-muted">
                {profile.age} · {profile.city} · {profile.role}
              </p>
            </div>
            <div className="flex flex-col items-center">
              <ResonanceGauge value={profile.resonance} />
              <span className="mt-1 text-[9px] uppercase tracking-[0.14em] text-obsidian-light">Resonance</span>
            </div>
          </div>

          <div className="mt-4 grid grid-cols-2 gap-px overflow-hidden rounded-xl border border-surface-border bg-surface-border text-[11px]">
            <div className="flex items-center gap-2 bg-surface-light px-3 py-2.5">
              <Ruler size={13} className="text-obsidian-light" />
              <span className="text-obsidian">{profile.height}</span>
            </div>
            <div className="flex items-center gap-2 bg-surface-light px-3 py-2.5">
              <Languages size={13} className="text-obsidian-light" />
              <span className="text-obsidian">{profile.languages}</span>
            </div>
            <div className="flex items-center gap-2 bg-surface-light px-3 py-2.5">
              <MapPin size={13} className="text-obsidian-light" />
              <span className="text-obsidian">{profile.neighborhood}</span>
            </div>
            <div className="flex items-center gap-2 bg-surface-light px-3 py-2.5">
              <BadgeCheck size={13} className="text-olive" />
              <span className="text-obsidian">Identity vetted</span>
            </div>
          </div>
        </section>

        <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
          <p className="eyebrow text-terracotta">The non-negotiable ritual</p>
          <p className="mt-2 font-serif text-[16px] italic leading-relaxed text-obsidian">
            “{profile.ritual}”
          </p>
        </section>

        <VoiceNotePlayer
          key={profile.id}
          src={profile.voiceSrc}
          caption={profile.voiceCaption}
          label="Voice reflection"
          durationHint="0:38"
        />

        <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
          <div className="flex items-center justify-between">
            <p className="eyebrow">Analog archives</p>
            <span className="text-[10px] text-obsidian-light">Personal archive</span>
          </div>
          <div
            className="mt-3 grid gap-2"
            style={{
              gridTemplateColumns: `repeat(${Math.max(1, Math.min(3, profile.archives.length))}, minmax(0, 1fr))`,
            }}
          >
            {profile.archives.slice(0, 3).map((src, i) => (
              <img
                key={src}
                src={src}
                alt={`${profile.name} archive ${i + 1}`}
                className="aspect-square w-full rounded-lg border border-surface-border object-cover transition hover:opacity-90"
              />
            ))}
          </div>
        </section>

        <section className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury">
          <p className="eyebrow">Share a reflection</p>
          <div className="mt-2 flex items-end gap-2">
            <textarea
              value={impression}
              onChange={(event) => {
                setImpression(event.target.value.slice(0, 240));
                setSaved(false);
              }}
              rows={2}
              placeholder={`Respond to ${profile.name}’s dossier…`}
              className="focus-ring w-full resize-none rounded-xl border border-surface-border bg-surface-light px-3 py-2.5 text-[13px] text-obsidian placeholder:text-obsidian-light"
            />
            <button
              type="button"
              onClick={() => {
                if (!impression.trim()) return;
                saveImpression(profile.id, impression);
                setNoteDraft(impression);
                setSaved(true);
              }}
              aria-label="Save reflection and attach as a note"
              className="focus-ring grid h-10 w-10 shrink-0 place-items-center rounded-full bg-terracotta text-white shadow-terracottaGlow transition hover:bg-terracotta-hover active:scale-95"
            >
              <ArrowUp size={16} />
            </button>
          </div>
          {saved && (
            <p className="mt-2 inline-flex items-center gap-1.5 text-[10px] text-olive">
              <Sparkles size={11} /> Reflection saved and attached to your note.
            </p>
          )}
        </section>

        <div className="flex items-start gap-2 rounded-2xl border border-olive-border bg-olive-light px-4 py-3 text-[10px] leading-relaxed text-olive">
          <ShieldCheck size={15} className="mt-0.5 shrink-0" />
          <span>
            {profile.vettedSince}. Identity, photographs and intentions reviewed by a human before this
            dossier entered circulation.
          </span>
        </div>
      </div>
    </aside>
  );
}
