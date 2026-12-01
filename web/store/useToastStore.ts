"use client";

import { create } from "zustand";

type ToastState = {
  message: string | null;
  tone: "neutral" | "match" | "error";
  show: (message: string, tone?: ToastState["tone"]) => void;
  clear: () => void;
};

export const useToastStore = create<ToastState>((set) => ({
  message: null,
  tone: "neutral",
  show: (message, tone = "neutral") => set({ message, tone }),
  clear: () => set({ message: null }),
}));
