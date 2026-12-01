import { profiles, type Profile } from "@/data/profiles";
import type { DiscoveryCard } from "@/lib/backend";

const fallbackVoice = "/audio/canal-saint-martin.wav";

/**
 * The API returns the source of truth for identity, photos, age, city, bio and
 * interests. Local dossiers contribute the editorial layer (role, ritual,
 * archives, voice) when the names match, and sensible defaults otherwise.
 */
export function discoveryCardToProfile(card: DiscoveryCard): Profile {
  const base = profiles.find((p) => p.name.toLowerCase() === card.display_name.toLowerCase());
  const photos = card.photo_urls?.length ? card.photo_urls : base?.photos ?? [];
  const sameCity = !base || !card.city || base.city.toLowerCase() === card.city.toLowerCase();
  const gallery =
    photos.length > 0
      ? photos
      : ["https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=1200&q=80"];

  return {
    id: card.user_id,
    name: card.display_name,
    fullName: sameCity ? base?.fullName ?? card.display_name : card.display_name,
    age: card.age,
    city: card.city || base?.city || "Paris",
    neighborhood: card.city || base?.neighborhood || "Paris",
    role: base?.role ?? "ELIRA member",
    height: base?.height ?? "—",
    languages: base?.languages ?? "FR / EN",
    resonance: base?.resonance ?? 86 + (card.display_name.length % 10),
    quote: card.bio || base?.quote || "A considered introduction, shared slowly.",
    ritual:
      sameCity && base?.ritual ? base.ritual : "A ritual worth asking about.",
    interests: card.interests?.length ? card.interests : base?.interests ?? [],
    photos: gallery,
    voiceSrc: base?.voiceSrc ?? fallbackVoice,
    voiceCaption:
      sameCity && base?.voiceCaption ? base.voiceCaption : "A reflection recorded for ELIRA",
    archives: sameCity && base?.archives?.length ? base.archives : gallery.slice(0, 3),
    vettedSince: card.verified
      ? sameCity && base?.vettedSince
        ? base.vettedSince
        : "Vetted by ELIRA · Identity verified"
      : "Verification review in progress",
  };
}
