import type { RequestClient } from "../../core.js";
import type {
  AccessLogListResponse,
  AccessLogOverviewResponse,
  PageOptions,
} from "../../types/index.js";
import { pageParams, windowParams } from "../params.js";

export class AdminAccessResource {
  constructor(private readonly _client: RequestClient) {}

  logs(
    options: PageOptions & {
      action?: string;
      actorId?: string;
      collection?: string;
      method?: string;
      path?: string;
      statusFamily?: string;
      success?: boolean;
    } = {},
  ): Promise<AccessLogListResponse> {
    const params = pageParams(options);
    if (options.action !== undefined) params.action = options.action;
    if (options.actorId !== undefined) params.actor_id = options.actorId;
    if (options.collection !== undefined) params.collection = options.collection;
    if (options.method !== undefined) params.method = options.method;
    if (options.path !== undefined) params.path = options.path;
    if (options.statusFamily !== undefined) params.status_family = options.statusFamily;
    if (options.success !== undefined) params.success = String(options.success);
    return this._client._request("GET", "/v1/admin/access/logs", { params });
  }

  overview(options: { windowDays?: number } = {}): Promise<AccessLogOverviewResponse> {
    return this._client._request("GET", "/v1/admin/access/overview", {
      params: windowParams(options.windowDays),
    });
  }
}
