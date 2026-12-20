import type { RequestClient } from "../core.js";
import type {
  DeleteResponse,
  UpsertResponse,
  VectorEntry,
  VectorFetchResponse,
} from "../types/index.js";

export class VectorsResource {
  constructor(private readonly _client: RequestClient) {}

  upsert(collection: string, vectors: VectorEntry[]): Promise<UpsertResponse> {
    return this._client._request("POST", this.path(collection, "upsert"), { json: { vectors } });
  }

  delete(collection: string, ids: string[]): Promise<DeleteResponse> {
    return this._client._request("POST", this.path(collection, "delete"), { json: { ids } });
  }

  deleteByFilter(collection: string, filter: Record<string, unknown>): Promise<DeleteResponse> {
    return this._client._request("POST", this.path(collection, "delete"), { json: { filter } });
  }

  fetch(collection: string, ids: string[]): Promise<VectorFetchResponse> {
    return this._client._request("POST", this.path(collection, "fetch"), { json: { ids } });
  }

  private path(collection: string, action: string): string {
    return `/v1/collections/${encodeURIComponent(collection)}/vectors/${action}`;
  }
}
