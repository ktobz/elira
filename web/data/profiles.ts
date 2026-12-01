export type Profile = {
  id: string;
  name: string;
  fullName: string;
  age: number;
  city: string;
  neighborhood: string;
  role: string;
  height: string;
  languages: string;
  resonance: number;
  quote: string;
  ritual: string;
  interests: string[];
  photos: string[];
  voiceSrc: string;
  voiceCaption: string;
  archives: string[];
  vettedSince: string;
};

export const profiles: Profile[] = [
  {
    id: "marceau",
    name: "Marceau",
    fullName: "Marceau de Saint-Cyr",
    age: 28,
    city: "Paris",
    neighborhood: "Le Marais 4e",
    role: "Art Director & Photographer",
    height: "187 cm (6'1\")",
    languages: "FR / EN",
    resonance: 96,
    quote:
      "Sunday morning espresso and medium-format rolls at Marché d'Aligre, before the city remembers it has somewhere to be.",
    ritual:
      "Searching for Japanese press jazz vinyl, then an unfiltered flat white at the corner of Rue de Charonne.",
    interests: ["Leica M6 35mm", "Natural Wine", "Criterion Cinema"],
    photos: [
      "https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?w=1200&q=80",
      "https://images.unsplash.com/photo-1519085360753-af0119f7cbe7?w=1200&q=80",
      "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=1200&q=80",
    ],
    voiceSrc: "/audio/canal-saint-martin.wav",
    voiceCaption: "Sounds from Canal Saint-Martin at dusk",
    archives: [
      "https://images.unsplash.com/photo-1499856871958-5b9627545d1a?w=800&q=80",
      "https://images.unsplash.com/photo-1502602898657-3e91760cbb34?w=800&q=80",
      "https://images.unsplash.com/photo-1493707553966-283afac8c358?w=800&q=80",
    ],
    vettedSince: "Vetted by ELIRA Paris · November 2024",
  },
  {
    id: "camille",
    name: "Camille",
    fullName: "Camille Laurent",
    age: 31,
    city: "Paris",
    neighborhood: "Saint-Germain 6e",
    role: "Curator, Contemporary Art",
    height: "171 cm (5'7\")",
    languages: "FR / EN / IT",
    resonance: 92,
    quote:
      "I collect quiet rooms: the hour before a gallery opens, the last table at a wine bar, the pause after a good question.",
    ritual:
      "A single espresso at Café de Flore, then walking the same three streets until a thought arrives.",
    interests: ["Arte Povera", "Natural Wine", "Slow Food"],
    photos: [
      "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=1200&q=80",
      "https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=1200&q=80",
      "https://images.unsplash.com/photo-1517841905240-472988babdf9?w=1200&q=80",
    ],
    voiceSrc: "/audio/canal-saint-martin.wav",
    voiceCaption: "An answer recorded in the 6e, late afternoon",
    archives: [
      "https://images.unsplash.com/photo-1544967082-d9d25d867d66?w=800&q=80",
      "https://images.unsplash.com/photo-1511739001486-6bfe10ce785f?w=800&q=80",
      "https://images.unsplash.com/photo-1549144511-f099e773c147?w=800&q=80",
    ],
    vettedSince: "Vetted by ELIRA Paris · October 2024",
  },
  {
    id: "antoine",
    name: "Antoine",
    fullName: "Antoine Mercier",
    age: 34,
    city: "Paris",
    neighborhood: "Canal Saint-Martin 10e",
    role: "Architect, Atelier Mercier",
    height: "181 cm (5'11\")",
    languages: "FR / EN",
    resonance: 88,
    quote:
      "I care how light falls across a room at 5pm, and whether a conversation can survive a second glass of wine.",
    ritual:
      "Buying too much bread at Du Pain et des Idées, then reading on the canal until the light goes.",
    interests: ["Brutalist Architecture", "Ceramics", "Jazz Vinyl"],
    photos: [
      "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=1200&q=80",
      "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=1200&q=80",
      "https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?w=1200&q=80",
    ],
    voiceSrc: "/audio/canal-saint-martin.wav",
    voiceCaption: "Rooftop recording above the 10e",
    archives: [
      "https://images.unsplash.com/photo-1502602898657-3e91760cbb34?w=800&q=80",
      "https://images.unsplash.com/photo-1499856871958-5b9627545d1a?w=800&q=80",
      "https://images.unsplash.com/photo-1508050919630-b135583b29ab?w=800&q=80",
    ],
    vettedSince: "Vetted by ELIRA Paris · September 2024",
  },
  {
    id: "lea",
    name: "Léa",
    fullName: "Léa Moreau",
    age: 29,
    city: "Paris",
    neighborhood: "Montmartre 18e",
    role: "Food Writer & Recipe Editor",
    height: "166 cm (5'5\")",
    languages: "FR / EN / ES",
    resonance: 94,
    quote:
      "The best meals I remember had no reservation and no plan — just a market, a friend, and an afternoon that refused to end.",
    ritual:
      "Sunday at the Marché d'Aligre: three kinds of cheese, one impossible tomato, and a conversation with the vendor.",
    interests: ["Slow Food", "Natural Wine", "Indie Cinema"],
    photos: [
      "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=1200&q=80",
      "https://images.unsplash.com/photo-1529626455594-4ff0802cfb7e?w=1200&q=80",
      "https://images.unsplash.com/photo-1488426862026-3ee34a7d66df?w=1200&q=80",
    ],
    voiceSrc: "/audio/canal-saint-martin.wav",
    voiceCaption: "Recorded between two courses in the 18e",
    archives: [
      "https://images.unsplash.com/photo-1504674900247-0877df9cc836?w=800&q=80",
      "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800&q=80",
      "https://images.unsplash.com/photo-1414235077428-338989a2e8c0?w=800&q=80",
    ],
    vettedSince: "Vetted by ELIRA Paris · December 2024",
  },
  {
    id: "elena",
    name: "Elena",
    fullName: "Elena Rossi",
    age: 30,
    city: "Paris",
    neighborhood: "Batignolles 17e",
    role: "Sound Designer & Composer",
    height: "173 cm (5'8\")",
    languages: "IT / FR / EN",
    resonance: 91,
    quote:
      "I notice the room tone before I notice the room. I am looking for someone who listens the same way.",
    ritual:
      "A Tuesday matinée at Le Champo, then a long walk home with no music — just the city.",
    interests: ["Field Recording", "Criterion Cinema", "Analog Synths"],
    photos: [
      "https://images.unsplash.com/photo-1517841905240-472988babdf9?w=1200&q=80",
      "https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=1200&q=80",
      "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=1200&q=80",
    ],
    voiceSrc: "/audio/canal-saint-martin.wav",
    voiceCaption: "A field recording from Batignolles",
    archives: [
      "https://images.unsplash.com/photo-1470225620780-dba8ba36b745?w=800&q=80",
      "https://images.unsplash.com/photo-1511379938547-c1f69419868d?w=800&q=80",
      "https://images.unsplash.com/photo-1516280440614-37939bbacd81?w=800&q=80",
    ],
    vettedSince: "Vetted by ELIRA Paris · November 2024",
  },
];

export const beelineCount = 14;

export const awaitingFirstWord = [
  {
    id: "camille",
    name: "Camille",
    photo: "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=200&q=80",
    hoursLeft: 18,
    totalHours: 24,
  },
  {
    id: "antoine",
    name: "Antoine",
    photo: "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=200&q=80",
    hoursLeft: 6,
    totalHours: 24,
  },
  {
    id: "lea",
    name: "Léa",
    photo: "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=200&q=80",
    hoursLeft: 12,
    totalHours: 24,
  },
];

export const beelineTeasers = [
  "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=200&q=70",
  "https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=200&q=70",
  "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=200&q=70",
];

export const curatedPassions = [
  {
    title: "Arts & Design",
    count: "2,340 members",
    prompt: "Mid-Century Design · Arte Povera · Brutalism",
    icon: "palette",
  },
  {
    title: "Culinary & Wine",
    count: "1,980 members",
    prompt: "Slow Food · Natural Wine · Sunday Markets",
    icon: "wine",
  },
  {
    title: "Cinema & Literature",
    count: "1,460 members",
    prompt: "Criterion Cinema · Marguerite Duras · Film Photography",
    icon: "film",
  },
  {
    title: "Sound & Vinyl",
    count: "1,120 members",
    prompt: "Japanese Press Jazz · Analog Synths · Field Recording",
    icon: "music",
  },
];

export const pricingTiers = [
  {
    name: "Essential",
    price: "$0",
    cadence: "forever",
    description: "A considered introduction to ELIRA.",
    features: ["Seven curated introductions daily", "Interest-first matching", "Human-vetted members", "Thoughtful messaging"],
    cta: "Begin free",
    highlight: false,
  },
  {
    name: "Premium",
    price: "$29",
    cadence: "per month",
    description: "More room for intention and discovery.",
    features: ["Unlimited connections", "Advanced affinity filters", "Guided audio notes", "Quiet read receipts", "Priority vetting review"],
    cta: "Choose Premium",
    highlight: true,
  },
  {
    name: "Preferred",
    price: "$59",
    cadence: "per month",
    description: "The full ELIRA experience, with concierge.",
    features: ["Everything in Premium", "Dedicated membership concierge", "Paris & Arles private salons", "Editorial profile commission"],
    cta: "Choose Preferred",
    highlight: false,
  },
];
