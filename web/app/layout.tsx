import type { Metadata } from "next";
import { Playfair_Display, Plus_Jakarta_Sans } from "next/font/google";
import "./globals.css";
import { SessionProvider } from "@/components/providers/SessionProvider";

const playfair = Playfair_Display({
  subsets: ["latin"],
  variable: "--font-playfair",
  display: "swap",
});

const jakarta = Plus_Jakarta_Sans({
  subsets: ["latin"],
  variable: "--font-jakarta",
  display: "swap",
});

export const metadata: Metadata = {
  title: "ELIRA - Meaningful connections sparked by shared interests",
  description:
    "ELIRA is an intentional, verified dating and curated affinity platform. Interest-first matches, guided audio notes, and human vetting in Paris and beyond.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${playfair.variable} ${jakarta.variable}`}>
      <body className="min-h-screen bg-surface-light font-sans text-obsidian antialiased">
        <SessionProvider>{children}</SessionProvider>
      </body>
    </html>
  );
}
