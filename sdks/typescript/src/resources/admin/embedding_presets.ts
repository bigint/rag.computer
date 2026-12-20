import type { RequestClient } from "../../core.js";
import type {
  CreateEmbeddingPresetBody,
  EmbeddingPreset,
  EmbeddingPresetListResponse,
  PageOptions,
  StatusResponse,
  TestEmbeddingCredentialsBody,
  UpdateEmbeddingPresetBody,
} from "../../types/index.js";
import { pageParams } from "../params.js";

export class AdminEmbeddingPresetsResource {
  constructor(private readonly _client: RequestClient) {}

  list(options: PageOptions = {}): Promise<EmbeddingPresetListResponse> {
    return this._client._request("GET", "/v1/admin/embedding-presets", {
      params: pageParams(options),
    });
  }

  create(body: CreateEmbeddingPresetBody): Promise<EmbeddingPreset> {
    return this._client._request("POST", "/v1/admin/embedding-presets", { json: body });
  }

  update(presetId: string, body: UpdateEmbeddingPresetBody): Promise<EmbeddingPreset> {
    return this._client._request(
      "PATCH",
      `/v1/admin/embedding-presets/${encodeURIComponent(presetId)}`,
      { json: body },
    );
  }

  test(body: TestEmbeddingCredentialsBody): Promise<StatusResponse> {
    return this._client._request("POST", "/v1/admin/embedding-presets/test", { json: body });
  }

  testSaved(presetId: string): Promise<StatusResponse> {
    return this._client._request(
      "POST",
      `/v1/admin/embedding-presets/${encodeURIComponent(presetId)}/test`,
    );
  }

  delete(presetId: string): Promise<StatusResponse> {
    return this._client._request(
      "DELETE",
      `/v1/admin/embedding-presets/${encodeURIComponent(presetId)}`,
    );
  }
}
