from __future__ import annotations

from typing import TYPE_CHECKING

from bigrag._params import page_params
from bigrag.types.admin import AuditLogListResponse

if TYPE_CHECKING:
    from bigrag._core import BigRAGCore


class AdminAuditResource:
    def __init__(self, client: BigRAGCore) -> None:
        self._client = client

    async def list(
        self,
        *,
        action: str | None = None,
        actor_id: str | None = None,
        resource_type: str | None = None,
        limit: int | None = None,
        offset: int | None = None,
        cursor: str | None = None,
        include_total: bool | None = None,
    ) -> AuditLogListResponse:
        params = page_params(limit=limit, offset=offset, cursor=cursor, include_total=include_total)
        if action is not None:
            params["action"] = action
        if actor_id is not None:
            params["actor_id"] = actor_id
        if resource_type is not None:
            params["resource_type"] = resource_type
        return await self._client._request("GET", "/v1/admin/audit", params=params)
