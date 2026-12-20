import type { RequestClient } from "../../core.js";
import type { AuditLogListResponse, PageOptions } from "../../types/index.js";
import { pageParams } from "../params.js";

export class AdminAuditResource {
  constructor(private readonly _client: RequestClient) {}

  list(
    options: PageOptions & {
      action?: string;
      actorId?: string;
      resourceType?: string;
    } = {},
  ): Promise<AuditLogListResponse> {
    const params = pageParams(options);
    if (options.action !== undefined) params.action = options.action;
    if (options.actorId !== undefined) params.actor_id = options.actorId;
    if (options.resourceType !== undefined) params.resource_type = options.resourceType;
    return this._client._request("GET", "/v1/admin/audit", { params });
  }
}
