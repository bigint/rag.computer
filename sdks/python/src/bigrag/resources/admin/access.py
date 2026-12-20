from __future__ import annotations

from typing import TYPE_CHECKING

from bigrag._params import page_params, window_params
from bigrag.types.access import AccessLogListResponse, AccessLogOverviewResponse

if TYPE_CHECKING:
    from bigrag._core import BigRAGCore


class AdminAccessResource:
    def __init__(self, client: BigRAGCore) -> None:
        self._client = client

    async def logs(
        self,
        *,
        action: str | None = None,
        actor_id: str | None = None,
        collection: str | None = None,
        method: str | None = None,
        path: str | None = None,
        status_family: str | None = None,
        success: bool | None = None,
        limit: int | None = None,
        offset: int | None = None,
        cursor: str | None = None,
        include_total: bool | None = None,
    ) -> AccessLogListResponse:
        params = page_params(limit=limit, offset=offset, cursor=cursor, include_total=include_total)
        if action is not None:
            params["action"] = action
        if actor_id is not None:
            params["actor_id"] = actor_id
        if collection is not None:
            params["collection"] = collection
        if method is not None:
            params["method"] = method
        if path is not None:
            params["path"] = path
        if status_family is not None:
            params["status_family"] = status_family
        if success is not None:
            params["success"] = "true" if success else "false"
        return await self._client._request("GET", "/v1/admin/access/logs", params=params)

    async def overview(self, *, window_days: int | None = None) -> AccessLogOverviewResponse:
        return await self._client._request(
            "GET", "/v1/admin/access/overview", params=window_params(window_days)
        )
