import { del, post, put } from "@/lib/api/client";
import type {
  CreatedWebhook,
  Webhook,
  WebhookInput,
  WebhookTestResult,
  WebhookUpdate
} from "@/lib/api/types";

export const createWebhook = (input: WebhookInput): Promise<CreatedWebhook> => {
  return post<CreatedWebhook>("/v1/admin/webhooks", input);
};

export const updateWebhook = (
  id: string,
  input: WebhookUpdate
): Promise<Webhook> => {
  return put<Webhook>(`/v1/admin/webhooks/${id}`, input);
};

export const deleteWebhook = (id: string): Promise<void> => {
  return del(`/v1/admin/webhooks/${id}`);
};

export const testWebhook = (id: string): Promise<WebhookTestResult> => {
  return post<WebhookTestResult>(`/v1/admin/webhooks/${id}/test`);
};

export const redeliver = (
  id: string,
  delivery: string
): Promise<WebhookTestResult> => {
  return post<WebhookTestResult>(
    `/v1/admin/webhooks/${id}/deliveries/${delivery}/replay`
  );
};
