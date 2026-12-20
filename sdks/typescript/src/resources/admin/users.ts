import type { RequestClient } from "../../core.js";
import type {
  CreateUserBody,
  PageOptions,
  StatusResponse,
  UpdateUserBody,
  User,
  UserListResponse,
} from "../../types/index.js";
import { pageParams } from "../params.js";

export class AdminUsersResource {
  constructor(private readonly _client: RequestClient) {}

  list(options: PageOptions = {}): Promise<UserListResponse> {
    return this._client._request("GET", "/v1/admin/users", { params: pageParams(options) });
  }

  create(body: CreateUserBody): Promise<User> {
    return this._client._request("POST", "/v1/admin/users", { json: body });
  }

  update(userId: string, body: UpdateUserBody): Promise<User> {
    return this._client._request("PATCH", `/v1/admin/users/${encodeURIComponent(userId)}`, {
      json: body,
    });
  }

  delete(userId: string): Promise<StatusResponse> {
    return this._client._request("DELETE", `/v1/admin/users/${encodeURIComponent(userId)}`);
  }
}
