import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { MCPServerList } from "./types";

export const mcpQueries = {
  list: () =>
    queryOptions({
      queryKey: ["mcp-servers"],
      queryFn: () => get<MCPServerList>("/v1/admin/mcp-servers")
    })
};
