import {
  infiniteQueryOptions,
  keepPreviousData,
  queryOptions
} from "@tanstack/react-query";
import { get } from "./client";
import type {
  AccessLogList,
  AccessLogOverview,
  AuditLogList,
  UserList
} from "./types";

export type AccessFilter = {
  method: string;
  status: string;
  outcome: string;
  path: string;
  collection: string;
  action: string;
  actor: string;
};

export type AuditFilter = {
  action: string;
  resource: string;
  actor: string;
};

const PAGE = 100;

const successOf = (outcome: string): boolean | undefined => {
  if (outcome === "ok") return true;
  if (outcome === "failed") return false;
  return undefined;
};

export const logQueries = {
  accessOverview: (windowDays: number) =>
    queryOptions({
      queryKey: ["access", "overview", { windowDays }],
      queryFn: () =>
        get<AccessLogOverview>("/v1/admin/access/overview", {
          window_days: windowDays
        }),
      placeholderData: keepPreviousData
    }),
  access: (filter: AccessFilter) =>
    infiniteQueryOptions({
      queryKey: ["access", "logs", filter],
      queryFn: ({ pageParam }) =>
        get<AccessLogList>("/v1/admin/access/logs", {
          limit: PAGE,
          include_total: pageParam === "",
          cursor: pageParam || undefined,
          method: filter.method || undefined,
          status_family: filter.status || undefined,
          success: successOf(filter.outcome),
          path: filter.path || undefined,
          collection: filter.collection || undefined,
          action: filter.action || undefined,
          actor_id: filter.actor || undefined
        }),
      initialPageParam: "",
      getNextPageParam: (last) => last.next_cursor ?? undefined,
      placeholderData: keepPreviousData
    }),
  audit: (filter: AuditFilter) =>
    infiniteQueryOptions({
      queryKey: ["audit", "list", filter],
      queryFn: ({ pageParam }) =>
        get<AuditLogList>("/v1/admin/audit", {
          limit: PAGE,
          include_total: pageParam === "",
          cursor: pageParam || undefined,
          action: filter.action || undefined,
          resource_type: filter.resource || undefined,
          actor_id: filter.actor || undefined
        }),
      initialPageParam: "",
      getNextPageParam: (last) => last.next_cursor ?? undefined,
      placeholderData: keepPreviousData
    }),
  actors: () =>
    queryOptions({
      queryKey: ["users", "actors"],
      queryFn: () => get<UserList>("/v1/admin/users", { limit: 200 }),
      staleTime: 60_000
    })
};
