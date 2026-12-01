"use client";

import { useEffect } from "react";
import { Toast } from "@/components/ui/Toast";
import { useInboxStore } from "@/store/useInboxStore";
import { useSessionStore } from "@/store/useSessionStore";

export function SessionProvider({ children }: { children: React.ReactNode }) {
  const hydrated = useSessionStore((s) => s.hydrated);
  const authenticated = useSessionStore((s) => s.authenticated);
  const bootstrap = useSessionStore((s) => s.bootstrap);
  const loadInbox = useInboxStore((s) => s.load);

  useEffect(() => {
    bootstrap();
  }, [bootstrap]);

  useEffect(() => {
    if (hydrated) loadInbox();
  }, [hydrated, authenticated, loadInbox]);

  return (
    <>
      {children}
      <Toast />
    </>
  );
}
