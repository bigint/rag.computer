import type { RequestClient } from "../core.js";
import type {
  AnalyticsResponse,
  Collection,
  CollectionListOptions,
  CollectionListResponse,
  CollectionStatsResponse,
  CreateCollectionBody,
  StatusResponse,
  UpdateCollectionBody,
} from "../types/index.js";
import { pageParams, paginate } from "./params.js";

export class CollectionsResource {
  constructor(private readonly _client: RequestClient) {}

  list(options: CollectionListOptions = {}): Promise<CollectionListResponse> {
    const params = pageParams(options);
    if (options.name) params.name = options.name;
    return this._client._request("GET", "/v1/collections", { params });
  }

  listAll(
    options: Omit<CollectionListOptions, "offset" | "cursor"> = {},
  ): AsyncGenerator<Collection> {
    const pageSize = options.limit ?? 100;
    return paginate(
      pageSize,
      (position) => this.list({ ...options, ...position, limit: pageSize }),
      (page) => page.collections,
    );
  }

  get(name: string): Promise<Collection> {
    return this._client._request("GET", `/v1/collections/${encodeURIComponent(name)}`);
  }

  create(body: CreateCollectionBody): Promise<Collection> {
    return this._client._request("POST", "/v1/collections", { json: body });
  }

  update(name: string, body: UpdateCollectionBody): Promise<Collection> {
    return this._client._request("PUT", `/v1/collections/${encodeURIComponent(name)}`, {
      json: body,
    });
  }

  delete(name: string): Promise<StatusResponse> {
    return this._client._request("DELETE", `/v1/collections/${encodeURIComponent(name)}`);
  }

  stats(name: string): Promise<CollectionStatsResponse> {
    return this._client._request("GET", `/v1/collections/${encodeURIComponent(name)}/stats`);
  }

  truncate(name: string): Promise<StatusResponse> {
    return this._client._request("POST", `/v1/collections/${encodeURIComponent(name)}/truncate`);
  }

  analytics(name: string): Promise<AnalyticsResponse> {
    return this._client._request("GET", `/v1/collections/${encodeURIComponent(name)}/analytics`);
  }
}
