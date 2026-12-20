import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { Health, SettingsList, VectorStorageOverview } from "./types";

export const settingsQueries = {
  settings: () =>
    queryOptions({
      queryKey: ["settings"],
      queryFn: () => get<SettingsList>("/v1/admin/settings")
    }),
  vectorStorage: () =>
    queryOptions({
      queryKey: ["vector-storage"],
      queryFn: () =>
        get<VectorStorageOverview>("/v1/admin/vector-storage/overview")
    }),
  health: () =>
    queryOptions({
      queryKey: ["health"],
      queryFn: () => get<Health>("/health"),
      staleTime: 60_000
    })
};
