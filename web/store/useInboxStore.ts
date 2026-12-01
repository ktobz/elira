"use client";

import { create } from "zustand";
import {
  beeline as fetchBeeline,
  conversations as fetchConversations,
  matches as fetchMatches,
  type BeelineItem,
  type MatchItem,
} from "@/lib/backend";
import { useSessionStore } from "@/store/useSessionStore";

type InboxState = {
  beeline: BeelineItem[];
  beelineCount: number;
  matches: MatchItem[];
  unread: number;
  loading: boolean;
  loaded: boolean;
  load: () => Promise<void>;
  reset: () => void;
};

export const useInboxStore = create<InboxState>((set) => ({
  beeline: [],
  beelineCount: 0,
  matches: [],
  unread: 0,
  loading: false,
  loaded: false,

  load: async () => {
    if (!useSessionStore.getState().authenticated) {
      set({ beeline: [], beelineCount: 0, matches: [], unread: 0, loaded: true });
      return;
    }
    set({ loading: true });
    try {
      const [admirers, conversations, matchList] = await Promise.all([fetchBeeline(), fetchConversations(), fetchMatches()]);
      set({
        beeline: admirers.data ?? [],
        beelineCount: admirers.count ?? admirers.data?.length ?? 0,
        matches: matchList.data ?? [],
        unread: (conversations.data ?? []).reduce((sum, c) => sum + (c.unread_count ?? 0), 0),
        loaded: true,
      });
    } catch {
      set({ loaded: true });
    } finally {
      set({ loading: false });
    }
  },

  reset: () => set({ beeline: [], beelineCount: 0, matches: [], unread: 0, loaded: false }),
}));
