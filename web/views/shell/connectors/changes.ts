import { del, patch, post } from "@/lib/api/client";
import type {
  ConnectorSource,
  ConnectorSourceInput,
  ConnectorSourceUpdate,
  ConnectorSyncJob
} from "@/lib/api/types";

const base = "/v1/connectors/s3/sources";

export const createSource = (
  input: ConnectorSourceInput
): Promise<ConnectorSource> => {
  return post<ConnectorSource>(base, input);
};

export const updateSource = (
  id: string,
  input: ConnectorSourceUpdate
): Promise<ConnectorSource> => {
  return patch<ConnectorSource>(`${base}/${id}`, input);
};

export const deleteSource = (id: string): Promise<void> => {
  return del(`${base}/${id}`);
};

export const syncSource = (id: string): Promise<ConnectorSyncJob> => {
  return post<ConnectorSyncJob>(`${base}/${id}/sync`);
};
