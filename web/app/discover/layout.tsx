import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Discover — ELIRA",
  description: "Bumble-speed mechanics with editorial intention. Swipe, note, connect.",
};

export default function DiscoverLayout({ children }: { children: React.ReactNode }) {
  return children;
}
