"use client";

import { useEffect, useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { AudioLines, Heart, MapPin, ShieldCheck, Star, Users, X } from "lucide-react";

const slides = [
  {
    key: "discovery",
    label: "Intentional discovery",
    portrait: "https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?w=700&q=80",
  },
  { key: "voice", label: "Guided audio notes" },
  { key: "circles", label: "Passion circles" },
];

export function PhoneCarousel() {
  const [index, setIndex] = useState(0);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    if (paused) return;
    const timer = setInterval(() => setIndex((prev) => (prev + 1) % slides.length), 3800);
    return () => clearInterval(timer);
  }, [paused]);

  const slide = slides[index];

  return (
    <div
      className="flex flex-col items-center"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
    >
      <div className="relative w-[292px] rounded-[44px] border-[10px] border-obsidian bg-obsidian shadow-[0_40px_80px_-30px_rgba(26,24,22,0.45)]">
        <div className="relative h-[592px] overflow-hidden rounded-[34px] bg-surface-light">
          <div className="absolute left-1/2 top-2 z-30 h-5 w-24 -translate-x-1/2 rounded-full bg-obsidian" />

          <AnimatePresence mode="wait">
            <motion.div
              key={slide.key}
              initial={{ opacity: 0, y: 14 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: -14 }}
              transition={{ duration: 0.35, ease: "easeOut" }}
              className="absolute inset-0"
            >
              {slide.key === "discovery" && (
                <div className="relative h-full w-full">
                  <img src={slide.portrait} alt="" className="h-full w-full object-cover" />
                  <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/20 to-transparent" />
                  <div className="absolute left-4 right-4 top-8 flex gap-1.5">
                    {[0, 1, 2].map((i) => (
                      <span key={i} className={`h-[3px] flex-1 rounded-full ${i === 0 ? "bg-white" : "bg-white/35"}`} />
                    ))}
                  </div>
                  <div className="absolute bottom-6 left-4 right-4 text-white">
                    <p className="inline-flex items-center gap-1 rounded-full border border-white/25 bg-black/30 px-2 py-1 text-[9px] uppercase tracking-[0.12em] backdrop-blur">
                      <ShieldCheck size={10} /> Identity vetted · Le Marais
                    </p>
                    <p className="mt-2 font-serif text-2xl">Marceau, 28</p>
                    <p className="text-[10px] text-white/70">Art Director & Photographer</p>
                    <div className="mt-3 flex justify-center gap-3">
                      <span className="grid h-9 w-9 place-items-center rounded-full border border-white/40 bg-black/25 text-white">
                        <X size={14} />
                      </span>
                      <span className="grid h-11 w-11 place-items-center rounded-full bg-terracotta text-white shadow-terracottaGlow">
                        <Heart size={16} fill="currentColor" />
                      </span>
                      <span className="grid h-9 w-9 place-items-center rounded-full border border-white/40 bg-black/25 text-white">
                        <Star size={14} />
                      </span>
                    </div>
                  </div>
                </div>
              )}

              {slide.key === "voice" && (
                <div className="flex h-full flex-col bg-surface-light px-4 pt-12">
                  <p className="eyebrow">Thoughtful messaging</p>
                  <p className="mt-1 font-serif text-xl">Guided audio notes</p>
                  <div className="mt-5 space-y-3">
                    <div className="max-w-[85%] rounded-2xl rounded-bl-md border border-surface-border bg-white p-3 text-[11px] leading-relaxed text-obsidian">
                      I saved you a seat at Le Champo on Tuesday. The 35mm print is worth it.
                    </div>
                    <div className="ml-auto max-w-[88%] rounded-2xl rounded-br-md bg-terracotta p-3 text-white">
                      <div className="flex items-center gap-2">
                        <span className="grid h-7 w-7 place-items-center rounded-full bg-white/20">
                          <AudioLines size={13} />
                        </span>
                        <div className="flex flex-1 items-end gap-[2px]">
                          {Array.from({ length: 18 }, (_, i) => (
                            <span
                              key={i}
                              className="w-[2px] rounded-full bg-white/80"
                              style={{ height: `${6 + Math.abs(Math.sin(i * 0.8)) * 16}px` }}
                            />
                          ))}
                        </div>
                        <span className="text-[9px] tabular-nums text-white/80">0:38</span>
                      </div>
                    </div>
                    <div className="max-w-[85%] rounded-2xl rounded-bl-md border border-surface-border bg-white p-3 text-[11px] leading-relaxed text-obsidian">
                      Your note about the Marché d’Aligre made me smile. Same ritual, different Sunday.
                    </div>
                  </div>
                  <div className="mt-auto mb-4 flex items-center gap-2 rounded-full border border-surface-border bg-white px-3 py-2 text-[10px] text-obsidian-light">
                    <AudioLines size={13} className="text-terracotta" />
                    Record a reflection…
                    <span className="ml-auto grid h-6 w-6 place-items-center rounded-full bg-terracotta text-white">
                      <Heart size={10} fill="currentColor" />
                    </span>
                  </div>
                </div>
              )}

              {slide.key === "circles" && (
                <div className="flex h-full flex-col bg-surface-light px-4 pt-12">
                  <p className="eyebrow">Circles & salons</p>
                  <p className="mt-1 font-serif text-xl">Offline, by invitation</p>
                  <div className="mt-5 space-y-2.5">
                    {[
                      { name: "Natural Wine Table", meta: "Le Marais · 12 members", icon: "wine" },
                      { name: "Cinéma Club · 35mm", meta: "Latin Quarter · 18 members", icon: "film" },
                      { name: "Japanese Press Jazz", meta: "Canal Saint-Martin · 9 members", icon: "music" },
                    ].map((circle) => (
                      <div
                        key={circle.name}
                        className="flex items-center gap-3 rounded-2xl border border-surface-border bg-white p-3"
                      >
                        <span className="grid h-9 w-9 place-items-center rounded-full bg-olive-light text-olive">
                          <Users size={14} />
                        </span>
                        <div className="min-w-0 flex-1">
                          <p className="truncate text-[12px] font-medium text-obsidian">{circle.name}</p>
                          <p className="text-[9px] text-obsidian-light">{circle.meta}</p>
                        </div>
                        <span className="rounded-full border border-surface-border px-2 py-1 text-[9px] text-obsidian-muted">
                          Request
                        </span>
                      </div>
                    ))}
                  </div>
                  <div className="mt-auto mb-4 rounded-2xl border border-olive-border bg-olive-light p-3 text-[10px] leading-relaxed text-olive">
                    <MapPin size={12} className="mb-1" />
                    Every salon is hosted by a vetted member and reviewed by the ELIRA concierge.
                  </div>
                </div>
              )}
            </motion.div>
          </AnimatePresence>
        </div>
      </div>

      <div className="mt-6 flex items-center gap-2">
        {slides.map((item, i) => (
          <button
            key={item.key}
            type="button"
            onClick={() => setIndex(i)}
            aria-label={`Show ${item.label}`}
            className={`h-1.5 rounded-full transition-all ${
              i === index ? "w-7 bg-terracotta" : "w-1.5 bg-surface-border hover:bg-obsidian-light"
            }`}
          />
        ))}
      </div>
      <p className="mt-3 text-[10px] font-medium uppercase tracking-[0.16em] text-obsidian-light">
        {slide.label}
      </p>
    </div>
  );
}
