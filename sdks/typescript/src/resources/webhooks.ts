import type { RequestClient } from "../core.js";
import type {
  CreateWebhookBody,
  CreateWebhookResponse,
  PageOptions,
  StatusResponse,
  UpdateWebhookBody,
  Webhook,
  WebhookDeliveryListResponse,
  WebhookListResponse,
  WebhookTestResponse,
} from "../types/index.js";
import { pageParams } from "./params.js";

export class WebhooksResource {
  constructor(private readonly _client: RequestClient) {}

  create(body: CreateWebhookBody): Promise<CreateWebhookResponse> {
    return this._client._request("POST", "/v1/admin/webhooks", { json: body });
  }

  list(options: PageOptions = {}): Promise<WebhookListResponse> {
    return this._client._request("GET", "/v1/admin/webhooks", { params: pageParams(options) });
  }

  get(id: string): Promise<Webhook> {
    return this._client._request("GET", `/v1/admin/webhooks/${encodeURIComponent(id)}`);
  }

  update(id: string, body: UpdateWebhookBody): Promise<Webhook> {
    return this._client._request("PUT", `/v1/admin/webhooks/${encodeURIComponent(id)}`, {
      json: body,
    });
  }

  delete(id: string): Promise<StatusResponse> {
    return this._client._request("DELETE", `/v1/admin/webhooks/${encodeURIComponent(id)}`);
  }

  listDeliveries(id: string, options: PageOptions = {}): Promise<WebhookDeliveryListResponse> {
    return this._client._request("GET", `/v1/admin/webhooks/${encodeURIComponent(id)}/deliveries`, {
      params: pageParams(options),
    });
  }

  test(id: string): Promise<WebhookTestResponse> {
    return this._client._request("POST", `/v1/admin/webhooks/${encodeURIComponent(id)}/test`);
  }

  replayDelivery(id: string, deliveryId: string): Promise<WebhookTestResponse> {
    return this._client._request(
      "POST",
      `/v1/admin/webhooks/${encodeURIComponent(id)}/deliveries/${encodeURIComponent(deliveryId)}/replay`,
    );
  }
}
