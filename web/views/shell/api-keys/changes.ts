import { del, patch, post } from "@/lib/api/client";
import type {
  APIKey,
  CreateAPIKeyInput,
  CreatedAPIKey,
  UpdateAPIKeyInput
} from "@/lib/api/types";

export const createKey = (input: CreateAPIKeyInput): Promise<CreatedAPIKey> => {
  return post<CreatedAPIKey>("/v1/admin/api-keys", input);
};

export const updateKey = (
  id: string,
  input: UpdateAPIKeyInput
): Promise<APIKey> => {
  return patch<APIKey>(`/v1/admin/api-keys/${id}`, input);
};

export const rotateKey = (id: string): Promise<CreatedAPIKey> => {
  return post<CreatedAPIKey>(`/v1/admin/api-keys/${id}/rotate`);
};

export const deleteKey = (id: string): Promise<void> => {
  return del(`/v1/admin/api-keys/${id}`);
};
