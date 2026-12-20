import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { EmbeddingModelList, EmbeddingPresetList } from "./types";

const PRESET_LIMIT = 500;

export const modelQueries = {
  presets: () =>
    queryOptions({
      queryKey: ["embedding-presets"],
      queryFn: () =>
        get<EmbeddingPresetList>("/v1/admin/embedding-presets", {
          limit: PRESET_LIMIT
        })
    }),
  catalog: () =>
    queryOptions({
      queryKey: ["embedding-models"],
      queryFn: () => get<EmbeddingModelList>("/v1/embeddings/models"),
      staleTime: 300_000
    })
};
