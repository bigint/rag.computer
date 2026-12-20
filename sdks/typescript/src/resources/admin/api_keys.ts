import type { RequestClient } from "../../core.js";
import type {
  ApiKey,
  ApiKeyListResponse,
  CreateApiKeyBody,
  CreateApiKeyResponse,
  PageOptions,
  StatusResponse,
  UpdateApiKeyBody,
} from "../../types/index.js";
import { pageParams } from "../params.js";

export class AdminApiKeysResource {
  constructor(private readonly _client: RequestClient) {}

  list(options: PageOptions = {}): Promise<ApiKeyListResponse> {
    return this._client._request("GET", "/v1/admin/api-keys", { params: pageParams(options) });
  }

  create(body: CreateApiKeyBody): Promise<CreateApiKeyResponse> {
    return this._client._request("POST", "/v1/admin/api-keys", { json: body });
  }

  update(keyId: string, body: UpdateApiKeyBody): Promise<ApiKey> {
    return this._client._request("PATCH", `/v1/admin/api-keys/${encodeURIComponent(keyId)}`, {
      json: body,
    });
  }

  rotate(keyId: string): Promise<CreateApiKeyResponse> {
    return this._client._request("POST", `/v1/admin/api-keys/${encodeURIComponent(keyId)}/rotate`);
  }

  delete(keyId: string): Promise<StatusResponse> {
    return this._client._request("DELETE", `/v1/admin/api-keys/${encodeURIComponent(keyId)}`);
  }
}
