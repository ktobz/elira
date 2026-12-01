"use client";

import { create } from "zustand";
import { profiles, type Profile } from "@/data/profiles";

export type SwipeAction = "connect" | "pass" | "super";

type HistoryEntry = {
  profile: Profile;
  action: SwipeAction;
  note?: string;
};

type SwipeState = {
  deck: Profile[];
  index: number;
  connected: string[];
  passed: string[];
  superLiked: string[];
  history: HistoryEntry[];
  noteDraft: string;
  impressions: Record<string, string>;

  current: () => Profile | undefined;
  upcoming: (count?: number) => Profile[];
  setNoteDraft: (value: string) => void;
  connect: (note?: string) => void;
  pass: () => void;
  superConnect: (note?: string) => void;
  undo: () => void;
  reset: () => void;
  loadDeck: (next: Profile[]) => void;
  saveImpression: (profileId: string, text: string) => void;
};

const initial = () => ({
  deck: [...profiles],
  index: 0,
  connected: [] as string[],
  passed: [] as string[],
  superLiked: [] as string[],
  history: [] as HistoryEntry[],
  noteDraft: "",
  impressions: {} as Record<string, string>,
});

export const useSwipeStore = create<SwipeState>((set, get) => ({
  ...initial(),

  current: () => {
    const { deck, index } = get();
    return deck[index];
  },

  upcoming: (count = 2) => {
    const { deck, index } = get();
    return deck.slice(index + 1, index + 1 + count);
  },

  setNoteDraft: (value) => set({ noteDraft: value }),

  connect: (note) => {
    const profile = get().current();
    if (!profile) return;
    set((state) => ({
      connected: [...state.connected, profile.id],
      history: [...state.history, { profile, action: "connect", note: note?.trim() || undefined }],
      index: state.index + 1,
      noteDraft: "",
    }));
  },

  pass: () => {
    const profile = get().current();
    if (!profile) return;
    set((state) => ({
      passed: [...state.passed, profile.id],
      history: [...state.history, { profile, action: "pass" }],
      index: state.index + 1,
    }));
  },

  superConnect: (note) => {
    const profile = get().current();
    if (!profile) return;
    set((state) => ({
      connected: [...state.connected, profile.id],
      superLiked: [...state.superLiked, profile.id],
      history: [...state.history, { profile, action: "super", note: note?.trim() || undefined }],
      index: state.index + 1,
      noteDraft: "",
    }));
  },

  undo: () => {
    const { history, index } = get();
    const last = history[history.length - 1];
    if (!last) return;
    set((state) => {
      const connected = state.connected.filter((id) => id !== last.profile.id);
      const superLiked = state.superLiked.filter((id) => id !== last.profile.id);
      return {
        history: state.history.slice(0, -1),
        index: Math.max(0, index - 1),
        // Only remove from the "connected" bucket if there was no earlier connect.
        connected: last.action === "connect" || last.action === "super" ? connected : state.connected,
        superLiked: last.action === "super" ? superLiked : state.superLiked,
      };
    });
  },

  reset: () => set(initial()),

  loadDeck: (next) =>
    set({
      ...initial(),
      deck: next.length ? [...next] : [...profiles],
    }),

  saveImpression: (profileId, text) =>
    set((state) => ({
      impressions: { ...state.impressions, [profileId]: text.trim() },
    })),
}));

export const useCurrentProfile = () =>
  useSwipeStore((state) => state.deck[state.index]);
