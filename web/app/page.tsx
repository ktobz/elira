import Link from "next/link";
import {
  ArrowRight,
  AudioLines,
  BadgeCheck,
  Check,
  Film,
  Heart,
  Lock,
  MessageCircleHeart,
  Music,
  Palette,
  ShieldCheck,
  Sparkles,
  Star,
  Wine,
} from "lucide-react";
import { PhoneCarousel } from "@/components/landing/PhoneCarousel";
import { AppHeader } from "@/components/shell/AppHeader";
import { curatedPassions, pricingTiers } from "@/data/profiles";

const iconMap = { palette: Palette, wine: Wine, film: Film, music: Music } as const;

export default function LandingPage() {
  return (
    <div className="min-h-screen">
      <AppHeader />

      <main>
        {/* Hero */}
        <section className="relative overflow-hidden">
          <div className="pointer-events-none absolute -right-40 top-10 h-[520px] w-[520px] rounded-full bg-terracotta/5 blur-3xl" />
          <div className="pointer-events-none absolute -left-40 top-72 h-[420px] w-[420px] rounded-full bg-olive/5 blur-3xl" />

          <div className="mx-auto grid max-w-[1440px] items-center gap-14 px-6 pb-24 pt-16 lg:grid-cols-[1.05fr_0.95fr] lg:gap-10 lg:pt-24">
            <div className="relative z-10">
              <p className="eyebrow flex items-center gap-2">
                <span className="h-1 w-1 rounded-full bg-terracotta" />
                Intentional · Verified · Interest-first
              </p>
              <h1 className="mt-5 max-w-[13ch] font-serif text-[46px] leading-[1.04] tracking-[-0.02em] text-obsidian sm:text-[58px] lg:text-[64px]">
                Meaningful connections sparked by{" "}
                <span className="italic text-terracotta">shared interests.</span>
              </h1>
              <p className="mt-6 max-w-[46ch] text-[15px] leading-relaxed text-obsidian-muted">
                ELIRA is a slower, more considered way to meet. Built around slow food, indie cinema,
                analog photography, and human vetting — for people who would rather have one real
                conversation than twenty forgettable ones.
              </p>

              <div className="mt-8 flex flex-wrap items-center gap-3">
                <Link
                  href="/discover"
                  className="focus-ring inline-flex items-center gap-2 rounded-full bg-terracotta px-7 py-3.5 text-[13px] font-semibold text-white shadow-terracottaGlow transition hover:-translate-y-0.5 hover:bg-terracotta-hover active:translate-y-0"
                >
                  Begin your intro <ArrowRight size={15} />
                </Link>
                <Link
                  href="#circles"
                  className="focus-ring inline-flex items-center gap-2 rounded-full border border-surface-border bg-white px-7 py-3.5 text-[13px] font-semibold text-obsidian transition hover:border-obsidian"
                >
                  Explore circles
                </Link>
              </div>

              <div className="mt-10 flex items-center gap-4">
                <div className="flex -space-x-2">
                  {[
                    "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=80&q=70",
                    "https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?w=80&q=70",
                    "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=80&q=70",
                    "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=80&q=70",
                  ].map((src) => (
                    <img
                      key={src}
                      src={src}
                      alt=""
                      className="h-8 w-8 rounded-full border-2 border-white object-cover"
                    />
                  ))}
                </div>
                <p className="text-[11px] leading-tight text-obsidian-muted">
                  <span className="font-semibold text-obsidian">4,280 vetted members</span>
                  <br />
                  reviewed by humans, nightly, in Paris.
                </p>
              </div>
            </div>

            {/* Editorial composition */}
            <div className="relative mx-auto w-full max-w-[520px]">
              <div className="relative overflow-hidden rounded-[32px] border border-surface-border bg-white shadow-[0_30px_80px_-40px_rgba(26,24,22,0.35)]">
                <img
                  src="https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=1200&q=80"
                  alt="ELIRA member portrait"
                  className="h-[520px] w-full object-cover"
                />
                <div className="absolute inset-0 bg-gradient-to-t from-black/85 via-black/15 to-transparent" />

                <div className="absolute left-5 right-5 top-5 flex items-center justify-between">
                  <span className="inline-flex items-center gap-1.5 rounded-full border border-white/25 bg-black/30 px-3 py-1.5 text-[9px] font-semibold uppercase tracking-[0.12em] text-white backdrop-blur-md">
                    <ShieldCheck size={11} /> Identity vetted
                  </span>
                  <span className="rounded-full border border-white/20 bg-black/25 px-2.5 py-1 text-[10px] text-white/85 backdrop-blur">
                    Paris · 6e
                  </span>
                </div>

                <div className="absolute bottom-0 left-0 right-0 p-6 text-white">
                  <p className="font-serif text-[30px] leading-none">Elena, 30</p>
                  <p className="mt-1 text-[11px] text-white/75">Sound Designer & Composer · 91% resonance</p>
                  <p className="mt-3 max-w-[34ch] font-serif text-[14px] italic leading-snug text-white/90">
                    “I notice the room tone before I notice the room.”
                  </p>
                  <div className="mt-4 flex flex-wrap gap-1.5">
                    {["Field Recording", "Criterion Cinema", "Analog Synths"].map((tag) => (
                      <span
                        key={tag}
                        className="rounded-full border border-white/20 bg-white/10 px-2.5 py-1 text-[9px] text-white/85 backdrop-blur"
                      >
                        {tag}
                      </span>
                    ))}
                  </div>
                </div>
              </div>

              {/* Floating passion pills */}
              <span className="absolute -left-6 top-16 hidden animate-floaty items-center gap-1.5 rounded-full border border-surface-border bg-white px-3.5 py-2 text-[10px] font-medium text-obsidian shadow-luxury sm:inline-flex">
                <Palette size={12} className="text-terracotta" /> Mid-Century Design
              </span>
              <span className="absolute -right-4 top-36 hidden animate-floaty items-center gap-1.5 rounded-full border border-surface-border bg-white px-3.5 py-2 text-[10px] font-medium text-obsidian shadow-luxury [animation-delay:1.2s] sm:inline-flex">
                <Wine size={12} className="text-terracotta" /> Natural Wine
              </span>
              <span className="absolute -left-4 bottom-28 hidden animate-floaty items-center gap-1.5 rounded-full border border-surface-border bg-white px-3.5 py-2 text-[10px] font-medium text-obsidian shadow-luxury [animation-delay:2.1s] sm:inline-flex">
                <Film size={12} className="text-terracotta" /> Analog Photography
              </span>
              <span className="absolute -right-2 bottom-16 hidden animate-floaty items-center gap-1.5 rounded-full border border-surface-border bg-white px-3.5 py-2 text-[10px] font-medium text-obsidian shadow-luxury [animation-delay:0.6s] sm:inline-flex">
                <Music size={12} className="text-terracotta" /> Art Basel
              </span>

              <div className="absolute -bottom-6 left-4 right-4 rounded-2xl border border-surface-border bg-white/95 p-3.5 shadow-luxury backdrop-blur-md sm:-left-8 sm:right-auto sm:w-[280px]">
                <div className="flex items-center gap-2.5">
                  <span className="grid h-9 w-9 place-items-center rounded-full bg-terracotta-light text-terracotta">
                    <Sparkles size={15} />
                  </span>
                  <div>
                    <p className="text-[11px] font-semibold text-obsidian">98% resonance</p>
                    <p className="text-[10px] leading-tight text-obsidian-muted">
                      Elena & Julian matched over Slow Food & Architecture
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Curated by shared interests */}
        <section id="interests" className="border-y border-surface-border bg-white">
          <div className="mx-auto max-w-[1440px] px-6 py-20">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div>
                <p className="eyebrow">Curated by shared interests</p>
                <h2 className="mt-2 max-w-[20ch] font-serif text-[36px] leading-tight tracking-tight text-obsidian">
                  Meet through what you already love.
                </h2>
              </div>
              <Link
                href="/discover"
                className="focus-ring inline-flex items-center gap-2 rounded-full border border-surface-border px-5 py-2.5 text-[12px] font-semibold text-obsidian transition hover:border-obsidian"
              >
                Browse introductions <ArrowRight size={14} />
              </Link>
            </div>

            <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              {curatedPassions.map((passion) => {
                const Icon = iconMap[passion.icon as keyof typeof iconMap];
                return (
                  <Link
                    key={passion.title}
                    href="/discover"
                    className="focus-ring group rounded-2xl border border-surface-border bg-surface-light p-6 transition hover:-translate-y-1 hover:border-terracotta/40 hover:bg-white hover:shadow-luxury"
                  >
                    <span className="grid h-11 w-11 place-items-center rounded-full bg-white text-terracotta shadow-sm transition group-hover:bg-terracotta group-hover:text-white">
                      <Icon size={18} />
                    </span>
                    <h3 className="mt-5 font-serif text-[22px] leading-tight text-obsidian">{passion.title}</h3>
                    <p className="mt-1 text-[10px] uppercase tracking-[0.14em] text-obsidian-light">
                      {passion.count}
                    </p>
                    <p className="mt-3 text-[11px] leading-relaxed text-obsidian-muted">{passion.prompt}</p>
                    <span className="mt-5 inline-flex items-center gap-1 text-[11px] font-semibold text-terracotta">
                      Explore <ArrowRight size={12} />
                    </span>
                  </Link>
                );
              })}
            </div>
          </div>
        </section>

        {/* Thoughtful messaging */}
        <section className="mx-auto max-w-[1440px] px-6 py-20">
          <div className="grid gap-12 lg:grid-cols-[0.9fr_1.1fr]">
            <div>
              <p className="eyebrow">Thoughtful messaging</p>
              <h2 className="mt-2 max-w-[16ch] font-serif text-[38px] leading-tight tracking-tight text-obsidian">
                The first words should sound like you.
              </h2>
              <p className="mt-5 max-w-[42ch] text-[14px] leading-relaxed text-obsidian-muted">
                No opening-line roulette. ELIRA pairs interest-first prompts with guided audio notes,
                so the conversation begins somewhere real — and stays there.
              </p>
              <div className="mt-7 inline-flex items-center gap-2 rounded-full border border-olive-border bg-olive-light px-4 py-2 text-[11px] font-medium text-olive">
                <ShieldCheck size={14} /> 24/7 human moderation · privacy-first
              </div>
            </div>

            <div className="space-y-4">
              <div className="grid gap-4 sm:grid-cols-2">
                {[
                  {
                    icon: BadgeCheck,
                    title: "Verified passions & identity",
                    body: "Every member is identity-checked and every passion prompt is reviewed by a human curator.",
                  },
                  {
                    icon: Heart,
                    title: "Interest-first matching",
                    body: "Resonance is built from rituals, taste and intent — not just a photograph.",
                  },
                  {
                    icon: AudioLines,
                    title: "Guided audio notes",
                    body: "A voice reflection says more than a typed hello. Record up to ninety seconds.",
                  },
                  {
                    icon: MessageCircleHeart,
                    title: "Intentional pacing",
                    body: "A small daily set and a 24-hour reply window keep attention unhurried.",
                  },
                ].map((item) => (
                  <div
                    key={item.title}
                    className="rounded-2xl border border-surface-border bg-white p-5 shadow-luxury"
                  >
                    <span className="grid h-9 w-9 place-items-center rounded-full bg-terracotta-light text-terracotta">
                      <item.icon size={15} />
                    </span>
                    <h3 className="mt-4 text-[13px] font-semibold text-obsidian">{item.title}</h3>
                    <p className="mt-1.5 text-[11px] leading-relaxed text-obsidian-muted">{item.body}</p>
                  </div>
                ))}
              </div>

              <div className="flex flex-col gap-4 rounded-2xl border border-olive-border bg-olive-light p-6 sm:flex-row sm:items-center">
                <span className="grid h-12 w-12 shrink-0 place-items-center rounded-full bg-white text-olive">
                  <ShieldCheck size={22} />
                </span>
                <div>
                  <p className="text-[13px] font-semibold text-olive">Vetted safety, by design</p>
                  <p className="mt-1 text-[11px] leading-relaxed text-olive/90">
                    Manual identity review, 24/7 human moderation, encrypted evidence preservation and a
                    transparent appeals process. Safety is never a growth experiment at ELIRA.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Circles & salons */}
        <section id="circles" className="bg-prestige-noir text-white">
          <div className="mx-auto max-w-[1440px] px-6 py-20">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div>
                <p className="flex items-center gap-2 text-[10px] font-semibold uppercase tracking-[0.18em] text-prestige-gold">
                  <Lock size={12} /> ELIRA NOIR · Circles & Salons
                </p>
                <h2 className="mt-3 max-w-[22ch] font-serif text-[36px] leading-tight tracking-tight">
                  The conversation continues offline.
                </h2>
              </div>
              <Link
                href="/discover"
                className="focus-ring inline-flex items-center gap-2 rounded-full border border-white/20 px-5 py-2.5 text-[12px] font-semibold text-white transition hover:border-prestige-gold hover:text-prestige-gold"
              >
                Request an invitation <ArrowRight size={14} />
              </Link>
            </div>

            <div className="mt-10 grid gap-4 md:grid-cols-3">
              {[
                { name: "Natural Wine Table", place: "Le Marais · Thursday", members: "12 members", icon: Wine },
                { name: "Cinéma Club · 35mm", place: "Latin Quarter · Tuesday", members: "18 members", icon: Film },
                { name: "Japanese Press Jazz", place: "Canal Saint-Martin · Sunday", members: "9 members", icon: Music },
              ].map((salon) => (
                <div
                  key={salon.name}
                  className="rounded-2xl border border-white/10 bg-white/[0.04] p-6 transition hover:border-prestige-gold/40 hover:bg-white/[0.06]"
                >
                  <span className="grid h-10 w-10 place-items-center rounded-full border border-prestige-gold/30 text-prestige-gold">
                    <salon.icon size={16} />
                  </span>
                  <h3 className="mt-5 font-serif text-[21px]">{salon.name}</h3>
                  <p className="mt-1 text-[11px] text-white/55">{salon.place}</p>
                  <p className="mt-4 text-[10px] uppercase tracking-[0.14em] text-prestige-gold/80">
                    {salon.members}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Pricing */}
        <section id="membership" className="border-b border-surface-border bg-surface-light">
          <div className="mx-auto max-w-[1440px] px-6 py-20">
            <div className="mx-auto max-w-[620px] text-center">
              <p className="eyebrow">Membership</p>
              <h2 className="mt-2 font-serif text-[38px] leading-tight tracking-tight text-obsidian">
                Choose how you show up.
              </h2>
              <p className="mt-4 text-[13px] leading-relaxed text-obsidian-muted">
                Membership funds human vetting, safety review, and the small, considered introductions
                that make ELIRA feel different.
              </p>
            </div>

            <div className="mt-12 grid gap-5 lg:grid-cols-3">
              {pricingTiers.map((tier) => (
                <div
                  key={tier.name}
                  className={`relative flex flex-col rounded-3xl border bg-white p-7 ${
                    tier.highlight
                      ? "border-terracotta shadow-[0_20px_60px_-30px_rgba(184,88,39,0.45)]"
                      : "border-surface-border shadow-luxury"
                  }`}
                >
                  {tier.highlight && (
                    <span className="absolute -top-3 left-1/2 -translate-x-1/2 rounded-full bg-terracotta px-3 py-1 text-[9px] font-semibold uppercase tracking-[0.14em] text-white">
                      Most popular
                    </span>
                  )}
                  <div className="flex items-center justify-between">
                    <h3 className="font-serif text-[26px] text-obsidian">{tier.name}</h3>
                    {tier.name === "Preferred" && <Star size={16} className="text-prestige-gold" fill="currentColor" />}
                  </div>
                  <p className="mt-1 text-[11px] text-obsidian-muted">{tier.description}</p>
                  <p className="mt-6 flex items-baseline gap-1.5">
                    <span className="font-serif text-[40px] leading-none text-obsidian">{tier.price}</span>
                    <span className="text-[11px] text-obsidian-light">/ {tier.cadence}</span>
                  </p>
                  <ul className="mt-6 space-y-2.5">
                    {tier.features.map((feature) => (
                      <li key={feature} className="flex items-start gap-2 text-[12px] text-obsidian-muted">
                        <Check size={14} className="mt-0.5 shrink-0 text-olive" />
                        {feature}
                      </li>
                    ))}
                  </ul>
                  <Link
                    href="/discover"
                    className={`focus-ring mt-7 inline-flex items-center justify-center gap-2 rounded-full px-5 py-3 text-[12px] font-semibold transition ${
                      tier.highlight
                        ? "bg-terracotta text-white shadow-terracottaGlow hover:bg-terracotta-hover"
                        : "border border-surface-border bg-white text-obsidian hover:border-obsidian"
                    }`}
                  >
                    {tier.cta} <ArrowRight size={13} />
                  </Link>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Phone preview */}
        <section className="mx-auto max-w-[1440px] px-6 py-24">
          <div className="grid items-center gap-16 lg:grid-cols-[1fr_0.85fr]">
            <div>
              <p className="eyebrow">The ELIRA experience</p>
              <h2 className="mt-2 max-w-[18ch] font-serif text-[38px] leading-tight tracking-tight text-obsidian">
                Swipe with intention. Speak with warmth.
              </h2>
              <p className="mt-5 max-w-[46ch] text-[14px] leading-relaxed text-obsidian-muted">
                A tactile deck with keyboard shortcuts, audio reflections, and private circles you
                request by invitation. The mechanics are quick; the rhythm is deliberately slow.
              </p>

              <div className="mt-8 space-y-3">
                {[
                  { title: "Intentional discovery", body: "A daily set of seven, each with a full dossier and a voice note." },
                  { title: "Guided audio notes", body: "Respond with a ninety-second reflection instead of a cold text." },
                  { title: "Circles & salons", body: "Interest-led gatherings in Paris, reviewed by the ELIRA concierge." },
                ].map((item, i) => (
                  <div key={item.title} className="flex gap-3">
                    <span className="grid h-7 w-7 shrink-0 place-items-center rounded-full border border-terracotta/30 bg-terracotta-light text-[10px] font-semibold text-terracotta">
                      0{i + 1}
                    </span>
                    <div>
                      <p className="text-[13px] font-semibold text-obsidian">{item.title}</p>
                      <p className="mt-0.5 text-[11px] leading-relaxed text-obsidian-muted">{item.body}</p>
                    </div>
                  </div>
                ))}
              </div>

              <Link
                href="/discover"
                className="focus-ring mt-8 inline-flex items-center gap-2 rounded-full bg-obsidian px-7 py-3.5 text-[13px] font-semibold text-white transition hover:bg-prestige-noir"
              >
                Open the deck <ArrowRight size={15} />
              </Link>
            </div>

            <PhoneCarousel />
          </div>
        </section>
      </main>

      <footer className="border-t border-surface-border bg-white">
        <div className="mx-auto flex max-w-[1440px] flex-col gap-8 px-6 py-12 md:flex-row md:items-start md:justify-between">
          <div>
            <p className="font-serif text-[22px] font-semibold uppercase tracking-[0.22em] text-obsidian">
              ELIRA <span className="text-terracotta">·</span> Paris
            </p>
            <p className="mt-3 max-w-[34ch] text-[11px] leading-relaxed text-obsidian-muted">
              Meaningful connections sparked by shared interests. Vetted members, intentional pacing,
              and a quieter kind of attention.
            </p>
          </div>
          <div className="grid grid-cols-2 gap-x-12 gap-y-2 text-[11px] text-obsidian-muted sm:grid-cols-3">
            {["Discover", "Membership", "Circles & Salons", "Safety", "Trust & Vetting", "Privacy", "Terms", "Support"].map(
              (label) => (
                <Link key={label} href="/discover" className="transition hover:text-obsidian">
                  {label}
                </Link>
              ),
            )}
          </div>
        </div>
        <div className="border-t border-surface-border">
          <div className="mx-auto flex max-w-[1440px] flex-wrap items-center justify-between gap-2 px-6 py-5 text-[10px] text-obsidian-light">
            <span>© {new Date().getFullYear()} ELIRA. All rights reserved.</span>
            <span className="inline-flex items-center gap-1.5">
              <ShieldCheck size={11} /> Vetted by humans · Paris
            </span>
          </div>
        </div>
      </footer>
    </div>
  );
}
