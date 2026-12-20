import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { Range } from "@/components/charts/format";

export type Theme = "light" | "dark" | null;

type Prefs = {
  theme: Theme;
  chartRange: Range;
  logWrap: boolean;
};

type Store = Prefs & {
  setPref: <K extends keyof Prefs>(key: K, value: Prefs[K]) => void;
};

export const usePrefs = create<Store>()(
  persist(
    (set) => ({
      theme: null,
      chartRange: "24h",
      logWrap: false,
      setPref: (key, value) => set({ [key]: value })
    }),
    { name: "bigrag:prefs", version: 1 }
  )
);

export const applyTheme = ({ theme }: { theme: Theme }) => {
  const root = document.documentElement;
  if (theme === null) delete root.dataset.theme;
  else root.dataset.theme = theme;
};
