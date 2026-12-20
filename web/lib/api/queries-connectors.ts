import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type {
  CollectionList,
  ConnectorSourceList,
  ConnectorSyncJobList
} from "./types";

export const connectorQueries = {
  sources: (collection = "") =>
    queryOptions({
      queryKey: ["connectors", "s3", "sources", { collection }],
      queryFn: () =>
        get<ConnectorSourceList>("/v1/connectors/s3/sources", {
          collection: collection || undefined
        })
    }),
  jobs: ({
    source = "",
    collection = "",
    limit = 20
  }: {
    source?: string;
    collection?: string;
    limit?: number;
  }) =>
    queryOptions({
      queryKey: ["connectors", "s3", "jobs", { source, collection, limit }],
      queryFn: () =>
        get<ConnectorSyncJobList>("/v1/connectors/s3/sync-jobs", {
          source_id: source || undefined,
          collection: collection || undefined,
          limit
        })
    }),
  collections: () =>
    queryOptions({
      queryKey: ["collections", "all"],
      queryFn: () => get<CollectionList>("/v1/collections", { limit: 1000 })
    })
};
