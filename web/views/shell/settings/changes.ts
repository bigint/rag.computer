import { post, put } from "@/lib/api/client";
import type { JsonValue, SettingsList, Status } from "@/lib/api/types";

export const changePassword = (input: {
  current_password: string;
  new_password: string;
}): Promise<void> => {
  return post("/v1/auth/password", input);
};

export const signOutEverywhere = (): Promise<void> => {
  return post("/v1/auth/logout-all");
};

export const saveSettings = (
  values: Record<string, JsonValue>
): Promise<SettingsList> => {
  return put("/v1/admin/settings", { values });
};

export const resetSettings = (keys: string[]): Promise<Status> => {
  return post("/v1/admin/settings/reset", { keys });
};

export const purgeEmbeddingCache = (): Promise<Status> => {
  return post("/v1/admin/settings/embedding-cache/purge");
};
