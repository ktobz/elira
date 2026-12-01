"use client";

import { motion, useMotionValue, useTransform } from "framer-motion";
import { MapPin, ShieldCheck, StickyNote } from "lucide-react";
import type { Profile } from "@/data/profiles";

type Props = {
  profile: Profile;
  active: boolean;
  depth: number;
  photoIndex: number;
  onPhotoStep: (direction: 1 | -1) => void;
  onConnect: () => void;
  onPass: () => void;
  onOpenDossier: () => void;
  note?: string;
};

export function SwipeCard({
  profile,
  active,
  depth,
  photoIndex,
  onPhotoStep,
  onConnect,
  onPass,
  onOpenDossier,
  note,
}: Props) {
  const x = useMotionValue(0);
  const rotate = useTransform(x, [-320, 320], [-16, 16]);
  const connectOpacity = useTransform(x, [30, 140], [0, 1]);
  const passOpacity = useTransform(x, [-140, -30], [1, 0]);

  if (!active) {
    return (
      <div
        aria-hidden
        className="absolute inset-0 overflow-hidden rounded-[28px] border border-surface-border bg-white shadow-cardStack"
        style={{
          transform: `translateY(${depth * 10}px) scale(${1 - depth * 0.035})`,
          zIndex: 10 - depth,
          opacity: 1 - depth * 0.18,
        }}
      >
        <img src={profile.photos[0]} alt="" className="h-full w-full object-cover" draggable={false} />
        <div className="absolute inset-0 bg-gradient-to-t from-black/85 via-black/20 to-transparent" />
        <div className="absolute bottom-6 left-6 right-6 text-white">
          <p className="font-serif text-2xl">
            {profile.name}, {profile.age}
          </p>
          <p className="text-xs text-white/70">
            {profile.role} · {profile.neighborhood}
          </p>
        </div>
      </div>
    );
  }

  return (
    <motion.div
      style={{ x, rotate, zIndex: 20, touchAction: "pan-y" }}
      drag="x"
      dragConstraints={{ left: 0, right: 0 }}
      dragElastic={0.62}
      dragSnapToOrigin
      onDragEnd={(_, info) => {
        if (info.offset.x > 120 || info.velocity.x > 650) onConnect();
        else if (info.offset.x < -120 || info.velocity.x < -650) onPass();
      }}
      whileDrag={{ scale: 1.015, cursor: "grabbing" }}
      className="absolute inset-0 cursor-grab overflow-hidden rounded-[28px] border border-surface-border bg-white shadow-cardStack"
    >
      <div className="relative h-full w-full select-none">
        {profile.photos.map((photo, index) => (
          <img
            key={photo}
            src={photo}
            alt={`${profile.name} — portrait ${index + 1}`}
            draggable={false}
            className={`absolute inset-0 h-full w-full object-cover transition-opacity duration-500 ${
              index === photoIndex ? "opacity-100" : "opacity-0"
            }`}
          />
        ))}

        {/* Segmented photo progress */}
        <div className="absolute left-4 right-4 top-4 z-20 flex gap-1.5">
          {profile.photos.map((_, index) => (
            <span
              key={index}
              className={`h-[3px] flex-1 rounded-full ${
                index === photoIndex ? "bg-white" : "bg-white/35"
              }`}
            />
          ))}
        </div>

        {/* Tap zones for photos */}
        <button
          type="button"
          aria-label="Previous photo"
          className="absolute bottom-0 left-0 top-0 z-10 w-1/3"
          onClick={() => onPhotoStep(-1)}
        />
        <button
          type="button"
          aria-label="Next photo"
          className="absolute bottom-0 right-0 top-0 z-10 w-1/3"
          onClick={() => onPhotoStep(1)}
        />

        <div className="pointer-events-none absolute inset-0 bg-gradient-to-t from-black/90 via-black/25 to-black/5" />

        <div className="absolute left-4 right-4 top-9 z-20 flex items-center justify-between">
          <button
            type="button"
            onClick={onOpenDossier}
            className="focus-ring pointer-events-auto inline-flex items-center gap-1.5 rounded-full border border-white/25 bg-black/30 px-3 py-1.5 text-[10px] font-semibold uppercase tracking-[0.12em] text-white backdrop-blur-md transition hover:bg-black/45"
          >
            <ShieldCheck size={12} className="text-white" />
            Identity Vetted · {profile.neighborhood}
          </button>
          <span className="inline-flex items-center gap-1 rounded-full border border-white/20 bg-black/25 px-2.5 py-1 text-[10px] text-white/80 backdrop-blur-md">
            <MapPin size={10} /> {profile.city}
          </span>
        </div>

        <div className="absolute bottom-0 left-0 right-0 z-20 p-6 text-white">
          <div className="mb-2 flex items-end gap-2">
            <h2 className="font-serif text-[34px] leading-none">
              {profile.name}, {profile.age}
            </h2>
            <span className="mb-0.5 rounded-full bg-white/15 px-2 py-0.5 text-[10px] font-medium backdrop-blur">
              {profile.resonance}% resonance
            </span>
          </div>
          <p className="text-[12px] text-white/75">
            {profile.role} · {profile.neighborhood}
          </p>
          <p className="mt-3 line-clamp-2 max-w-[92%] font-serif text-[15px] italic leading-snug text-white/90">
            “{profile.quote}”
          </p>
          <div className="mt-4 flex flex-wrap gap-1.5">
            {profile.interests.map((interest) => (
              <span
                key={interest}
                className="rounded-full border border-white/20 bg-white/10 px-2.5 py-1 text-[10px] font-medium text-white/85 backdrop-blur"
              >
                {interest}
              </span>
            ))}
          </div>
          {note ? (
            <div className="mt-3 inline-flex items-center gap-1.5 rounded-lg bg-terracotta/90 px-2.5 py-1.5 text-[11px] text-white">
              <StickyNote size={11} /> Note attached
            </div>
          ) : null}
        </div>

        <motion.div
          style={{ opacity: connectOpacity }}
          className="pointer-events-none absolute left-6 top-24 z-30 rotate-[-12deg] rounded-lg border-[3px] border-white px-4 py-1.5 font-serif text-2xl uppercase tracking-[0.12em] text-white"
        >
          Connect
        </motion.div>
        <motion.div
          style={{ opacity: passOpacity }}
          className="pointer-events-none absolute right-6 top-24 z-30 rotate-[12deg] rounded-lg border-[3px] border-white px-4 py-1.5 font-serif text-2xl uppercase tracking-[0.12em] text-white"
        >
          Pass
        </motion.div>
      </div>
    </motion.div>
  );
}
