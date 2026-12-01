"use client";

import { useEffect } from "react";
import { useSwipeStore } from "@/store/useSwipeStore";

type Handlers = {
  onNextPhoto?: () => void;
  onOpenDossier?: () => void;
  onToggleNote?: () => void;
  onConnect?: () => void;
  onPass?: () => void;
};

function isTypingTarget(target: EventTarget | null) {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName.toLowerCase();
  return tag === "input" || tag === "textarea" || tag === "select" || target.isContentEditable;
}

/**
 * Global desktop shortcuts for the swipe deck:
 *   ← Pass        → Connect        Space Next photo
 *   ↑ Open dossier                 N  Attach a note
 *
 * Actions live in the Zustand store; this hook only translates keys.
 */
export function useSwipeKeyboard({ onNextPhoto, onOpenDossier, onToggleNote, onConnect, onPass }: Handlers = {}) {
  const connect = useSwipeStore((s) => s.connect);
  const pass = useSwipeStore((s) => s.pass);
  const noteDraft = useSwipeStore((s) => s.noteDraft);

  useEffect(() => {
    const handler = (event: KeyboardEvent) => {
      if (isTypingTarget(event.target)) return;
      if (event.metaKey || event.ctrlKey || event.altKey) return;

      switch (event.key) {
        case "ArrowRight":
          event.preventDefault();
          if (onConnect) onConnect();
          else connect(noteDraft);
          break;
        case "ArrowLeft":
          event.preventDefault();
          if (onPass) onPass();
          else pass();
          break;
        case " ":
          event.preventDefault();
          onNextPhoto?.();
          break;
        case "ArrowUp":
          event.preventDefault();
          onOpenDossier?.();
          break;
        case "n":
        case "N":
          event.preventDefault();
          onToggleNote?.();
          break;
        default:
          break;
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [connect, pass, noteDraft, onNextPhoto, onOpenDossier, onToggleNote, onConnect, onPass]);
}
