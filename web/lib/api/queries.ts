import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { Me, SetupStatus } from "./types";

type CollectionNames = { collections: { name: string }[] };

export const queries = {
  me: () =>
    queryOptions({
      queryKey: ["me"],
      queryFn: () => get<Me>("/v1/auth/me")
    }),
  setupStatus: () =>
    queryOptions({
      queryKey: ["setup-status"],
      queryFn: () => get<SetupStatus>("/v1/auth/setup-status"),
      staleTime: 60_000
    }),
  collectionNames: (name: string, limit = 50) =>
    queryOptions({
      queryKey: ["collections", "names", { name, limit }],
      queryFn: () =>
        get<CollectionNames>("/v1/collections", {
          name: name || undefined,
          limit
        }),
      placeholderData: keepPreviousData
    })
};
