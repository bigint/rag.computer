import { del, patch, post } from "@/lib/api/client";
import type {
  CreatedMCPServer,
  CreateMCPServerInput,
  MCPServer,
  UpdateMCPServerInput
} from "@/lib/api/types";

export const createServer = (
  input: CreateMCPServerInput
): Promise<CreatedMCPServer> => {
  return post<CreatedMCPServer>("/v1/admin/mcp-servers", input);
};

export const updateServer = (
  id: string,
  input: UpdateMCPServerInput
): Promise<MCPServer> => {
  return patch<MCPServer>(`/v1/admin/mcp-servers/${id}`, input);
};

export const rotateServer = (id: string): Promise<CreatedMCPServer> => {
  return post<CreatedMCPServer>(`/v1/admin/mcp-servers/${id}/rotate`);
};

export const deleteServer = (id: string): Promise<void> => {
  return del(`/v1/admin/mcp-servers/${id}`);
};
