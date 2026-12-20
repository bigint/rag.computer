import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { UserList } from "./types";

export const userQueries = {
  list: () =>
    queryOptions({
      queryKey: ["users"],
      queryFn: () =>
        get<UserList>("/v1/admin/users", { limit: 200, include_total: true })
    })
};
