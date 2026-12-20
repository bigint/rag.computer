import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { Usage } from "./types";

export const usageQueries = {
  usage: (windowDays: number) =>
    queryOptions({
      queryKey: ["usage", { windowDays }],
      queryFn: () => get<Usage>("/v1/usage", { window_days: windowDays }),
      placeholderData: keepPreviousData
    })
};
