import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { AuditLogList, OverviewStatus } from "./types";

export const overviewQueries = {
  status: () =>
    queryOptions({
      queryKey: ["overview", "status"],
      queryFn: () => get<OverviewStatus>("/v1/status/overview")
    }),
  activity: (limit = 8) =>
    queryOptions({
      queryKey: ["audit", "recent", { limit }],
      queryFn: () => get<AuditLogList>("/v1/admin/audit", { limit })
    })
};
