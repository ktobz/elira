"use client";

import { create } from "zustand";
import {
  BackendError,
  DEMO_EMAIL,
  DEMO_PASSWORD,
  api,
  clearSessionStorage,
  getAccessToken,
  loadStoredUser,
  login as loginRequest,
  logoutRemote,
  storeUser,
  type ApiUser,
} from "@/lib/backend";

type SessionState = {
  hydrated: boolean;
  authenticated: boolean;
  loading: boolean;
  user: ApiUser | null;
  error: string | null;
  bootstrap: () => Promise<void>;
  signIn: (email: string, password: string) => Promise<boolean>;
  demoSignIn: () => Promise<boolean>;
  signOut: () => Promise<void>;
};

let bootstrapStarted = false;

export const useSessionStore = create<SessionState>((set, get) => ({
  hydrated: false,
  authenticated: false,
  loading: false,
  user: null,
  error: null,

  bootstrap: async () => {
    if (bootstrapStarted || get().hydrated) return;
    bootstrapStarted = true;

    const access = getAccessToken();
    if (!access) {
      set({ hydrated: true, authenticated: false });
      return;
    }

    const stored = loadStoredUser();
    set({ hydrated: true, authenticated: true, user: stored });

    // Validate the session without forcing a sign-out on a missing profile (404).
    try {
      await api("/profile");
    } catch (error) {
      if (error instanceof BackendError && error.status === 401) {
        clearSessionStorage();
        set({ authenticated: false, user: null });
      }
    }
  },

  signIn: async (email, password) => {
    set({ loading: true, error: null });
    try {
      const data = await loginRequest(email.trim(), password);
      storeUser(data.user);
      set({ authenticated: true, user: data.user, error: null });
      return true;
    } catch (error) {
      const message =
        error instanceof BackendError ? error.message : "Could not sign in. Please try again.";
      set({ error: message });
      return false;
    } finally {
      set({ loading: false });
    }
  },

  demoSignIn: async () => {
    const { signIn } = get();
    return signIn(DEMO_EMAIL, DEMO_PASSWORD);
  },

  signOut: async () => {
    await logoutRemote();
    set({ authenticated: false, user: null, error: null });
    bootstrapStarted = false;
  },
}));
