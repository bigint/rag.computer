import { queryOptions } from "@tanstack/react-query";
import { get, isStatus } from "./client";
import type {
  Analytics,
  Collection,
  CollectionList,
  CollectionStats,
  CollectionsStatus,
  ConnectorSourceList,
  DocumentList,
  EmbeddingModelList,
  EmbeddingPresetList
} from "./types";

const path = (name: string) => `/v1/collections/${encodeURIComponent(name)}`;

const unlessMissing = async <T>(read: Promise<T>): Promise<T | null> => {
  try {
    return await read;
  } catch (error) {
    if (isStatus(error, 404) || isStatus(error, 403)) return null;
    throw error;
  }
};

export const collectionQueries = {
  list: () =>
    queryOptions({
      queryKey: ["collections", "list"],
      queryFn: () =>
        get<CollectionList>("/v1/collections", {
          limit: 1000,
          include_total: true
        })
    }),
  totals: () =>
    queryOptions({
      queryKey: ["collections", "totals"],
      queryFn: () => get<CollectionsStatus>("/v1/status/collections")
    }),
  one: (name: string) =>
    queryOptions({
      queryKey: ["collections", name],
      queryFn: () => get<Collection>(path(name))
    }),
  stats: (name: string) =>
    queryOptions({
      queryKey: ["collections", name, "stats"],
      queryFn: () => get<CollectionStats>(`${path(name)}/stats`)
    }),
  analytics: (name: string) =>
    queryOptions({
      queryKey: ["collections", name, "analytics"],
      queryFn: () => get<Analytics>(`${path(name)}/analytics`)
    }),
  recentDocuments: (name: string) =>
    queryOptions({
      queryKey: ["collections", name, "documents", "recent"],
      queryFn: () => get<DocumentList>(`${path(name)}/documents`, { limit: 5 })
    }),
  sources: (name: string) =>
    queryOptions({
      queryKey: ["collections", name, "sources"],
      queryFn: () =>
        unlessMissing(
          get<ConnectorSourceList>("/v1/connectors/s3/sources", {
            collection: name
          })
        )
    }),
  presets: () =>
    queryOptions({
      queryKey: ["embedding-presets", "for-collections"],
      queryFn: () =>
        unlessMissing(get<EmbeddingPresetList>("/v1/admin/embedding-presets"))
    }),
  models: () =>
    queryOptions({
      queryKey: ["embedding-models"],
      queryFn: () => get<EmbeddingModelList>("/v1/embeddings/models"),
      staleTime: 300_000
    })
};
