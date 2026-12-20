import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import type { SearchMode } from "@/lib/api/types";
import { blankRow, type CaseRow } from "./cases";

type Draft = {
  collection: string;
  topK: string;
  mode: SearchMode;
  filters: string;
  rows: CaseRow[];
};

type DraftStore = Draft & {
  edit: (change: Partial<Draft>) => void;
  editRow: (key: string, change: Partial<CaseRow>) => void;
  addRow: () => void;
  removeRow: (key: string) => void;
};

export const useDraft = create<DraftStore>()(
  persist(
    (set) => ({
      collection: "",
      topK: "10",
      mode: "semantic",
      filters: "",
      rows: [blankRow(), blankRow()],
      edit: (change) => set(change),
      editRow: (key, change) =>
        set((state) => ({
          rows: state.rows.map((row) =>
            row.key === key ? { ...row, ...change } : row
          )
        })),
      addRow: () => set((state) => ({ rows: [...state.rows, blankRow()] })),
      removeRow: (key) =>
        set((state) => {
          const rows = state.rows.filter((row) => row.key !== key);
          return { rows: rows.length > 0 ? rows : [blankRow()] };
        })
    }),
    {
      name: "bigrag:evaluation-draft",
      version: 1,
      storage: createJSONStorage(() => sessionStorage)
    }
  )
);
