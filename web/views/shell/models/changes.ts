import { del, patch, post } from "@/lib/api/client";
import type {
  EmbeddingCredentialsInput,
  EmbeddingPreset,
  EmbeddingPresetInput,
  Status
} from "@/lib/api/types";

const presetsPath = "/v1/admin/embedding-presets";

export const createPreset = (input: EmbeddingPresetInput) =>
  post<EmbeddingPreset>(presetsPath, input);

export const updatePreset = (id: string, input: EmbeddingPresetInput) =>
  patch<EmbeddingPreset>(`${presetsPath}/${id}`, input);

export const deletePreset = (id: string) => del<Status>(`${presetsPath}/${id}`);

export const verifySavedPreset = (id: string) =>
  post<Status>(`${presetsPath}/${id}/test`);

export const verifyCredentials = (input: EmbeddingCredentialsInput) =>
  post<Status>(`${presetsPath}/test`, input);

export const purgeEmbeddingCache = () =>
  post<Status>("/v1/admin/settings/embedding-cache/purge");
