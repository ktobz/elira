import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./hooks/**/*.{ts,tsx}",
    "./store/**/*.{ts,tsx}",
    "./data/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        canvas: "#FFFFFF",
        surface: {
          light: "#FCFBF9",
          dim: "#F6F3EE",
          container: "#F0ECE6",
          border: "#ECE8E2",
        },
        terracotta: {
          DEFAULT: "#B85827",
          hover: "#A0491F",
          light: "#FBF2ED",
          glow: "rgba(184, 88, 39, 0.16)",
        },
        obsidian: {
          DEFAULT: "#1A1816",
          muted: "#6B6661",
          light: "#9E9890",
        },
        olive: {
          DEFAULT: "#5E6D55",
          light: "#EDF1EA",
          border: "#D6DFD1",
        },
        prestige: {
          noir: "#121110",
          gold: "#C5A880",
        },
      },
      fontFamily: {
        serif: ["var(--font-playfair)", "Georgia", "serif"],
        sans: ["var(--font-jakarta)", "Inter", "sans-serif"],
      },
      boxShadow: {
        luxury:
          "0 8px 32px -4px rgba(26, 24, 22, 0.06), 0 2px 8px -2px rgba(26, 24, 22, 0.03)",
        cardStack:
          "0 16px 40px -8px rgba(26, 24, 22, 0.08), 0 0 0 1px rgba(236, 232, 226, 0.8)",
        terracottaGlow: "0 8px 24px -2px rgba(184, 88, 39, 0.35)",
      },
      borderRadius: {
        "4xl": "2rem",
      },
      keyframes: {
        floaty: {
          "0%, 100%": { transform: "translateY(0px)" },
          "50%": { transform: "translateY(-8px)" },
        },
        pulseBar: {
          "0%, 100%": { transform: "scaleY(0.35)" },
          "50%": { transform: "scaleY(1)" },
        },
        shimmer: {
          to: { backgroundPosition: "-200% 0" },
        },
      },
      animation: {
        floaty: "floaty 7s ease-in-out infinite",
        shimmer: "shimmer 1.4s linear infinite",
      },
    },
  },
  plugins: [],
};

export default config;
