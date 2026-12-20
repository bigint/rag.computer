import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { APIKeyList } from "./types";

export const keyQueries = {
  list: () =>
    queryOptions({
      queryKey: ["api-keys"],
      queryFn: () =>
        get<APIKeyList>("/v1/admin/api-keys", {
          limit: 200,
          include_total: true
        })
    })
};
