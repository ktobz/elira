"use client";

import { useCallback, useEffect, useRef, useState } from "react";

/**
 * One playing note at a time across the whole page. Starting a second player
 * pauses the first, which matches how a real voice-note inbox behaves.
 */
const registry: { pause: (() => void) | null } = { pause: null };

export function useVoicePlayer(src: string) {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const selfPause = useRef<() => void>(() => {});
  const [playing, setPlaying] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [duration, setDuration] = useState(0);

  const pause = useCallback(() => {
    audioRef.current?.pause();
    setPlaying(false);
  }, []);

  selfPause.current = pause;

  useEffect(() => {
    const audio = new Audio(src);
    audio.preload = "metadata";
    audioRef.current = audio;

    const onMeta = () => setDuration(Number.isFinite(audio.duration) ? audio.duration : 0);
    const onTime = () => setElapsed(audio.currentTime);
    const onEnd = () => {
      setPlaying(false);
      setElapsed(0);
      try {
        audio.currentTime = 0;
      } catch {
        /* ignore */
      }
    };

    audio.addEventListener("loadedmetadata", onMeta);
    audio.addEventListener("timeupdate", onTime);
    audio.addEventListener("ended", onEnd);

    return () => {
      audio.pause();
      audio.removeEventListener("loadedmetadata", onMeta);
      audio.removeEventListener("timeupdate", onTime);
      audio.removeEventListener("ended", onEnd);
      if (registry.pause === selfPause.current) registry.pause = null;
      audioRef.current = null;
    };
  }, [src]);

  const toggle = useCallback(async () => {
    const audio = audioRef.current;
    if (!audio) return;
    if (!audio.paused) {
      pause();
      return;
    }
    if (registry.pause && registry.pause !== selfPause.current) {
      registry.pause();
    }
    registry.pause = selfPause.current;
    try {
      await audio.play();
      setPlaying(true);
    } catch {
      setPlaying(false);
    }
  }, [pause]);

  const seek = useCallback((fraction: number) => {
    const audio = audioRef.current;
    if (!audio || !Number.isFinite(audio.duration) || audio.duration <= 0) return;
    const next = Math.min(1, Math.max(0, fraction)) * audio.duration;
    audio.currentTime = next;
    setElapsed(next);
  }, []);

  const progress = duration > 0 ? Math.min(1, elapsed / duration) : 0;

  return { playing, elapsed, duration, progress, toggle, seek };
}

export function formatTime(seconds: number) {
  const value = Math.max(0, Math.floor(seconds));
  const mins = Math.floor(value / 60);
  const secs = value % 60;
  return `${mins}:${secs.toString().padStart(2, "0")}`;
}
