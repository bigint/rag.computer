from __future__ import annotations

from collections.abc import AsyncGenerator
from typing import TYPE_CHECKING, Any
from urllib.parse import quote

from bigrag._params import page_params, paginate
from bigrag.types.analytics import AnalyticsResponse
from bigrag.types.collections import (
    Collection,
    CollectionListResponse,
    CollectionStatsResponse,
    CreateCollectionBody,
    UpdateCollectionBody,
)
from bigrag.types.common import StatusResponse

if TYPE_CHECKING:
    from bigrag._core import BigRAGCore


class CollectionsResource:
    def __init__(self, client: BigRAGCore) -> None:
        self._client = client

    async def list(
        self,
        *,
        name: str | None = None,
        limit: int | None = None,
        offset: int | None = None,
        cursor: str | None = None,
        include_total: bool | None = None,
    ) -> CollectionListResponse:
        params = page_params(limit=limit, offset=offset, cursor=cursor, include_total=include_total)
        if name is not None:
            params["name"] = name
        return await self._client._request("GET", "/v1/collections", params=params)

    async def list_all(
        self,
        *,
        name: str | None = None,
        limit: int | None = None,
    ) -> AsyncGenerator[Collection, None]:
        page_size = limit if limit is not None else 100

        async def fetch(**position: Any) -> CollectionListResponse:
            return await self.list(name=name, limit=page_size, **position)

        async for collection in paginate(page_size, fetch, "collections"):
            yield collection

    async def get(self, name: str) -> Collection:
        return await self._client._request("GET", f"/v1/collections/{quote(name, safe='')}")

    async def create(self, body: CreateCollectionBody) -> Collection:
        return await self._client._request("POST", "/v1/collections", json=body)

    async def update(self, name: str, body: UpdateCollectionBody) -> Collection:
        return await self._client._request(
            "PUT", f"/v1/collections/{quote(name, safe='')}", json=body
        )

    async def delete(self, name: str) -> StatusResponse:
        return await self._client._request("DELETE", f"/v1/collections/{quote(name, safe='')}")

    async def stats(self, name: str) -> CollectionStatsResponse:
        return await self._client._request("GET", f"/v1/collections/{quote(name, safe='')}/stats")

    async def analytics(self, name: str) -> AnalyticsResponse:
        return await self._client._request(
            "GET", f"/v1/collections/{quote(name, safe='')}/analytics"
        )

    async def truncate(self, name: str) -> StatusResponse:
        return await self._client._request(
            "POST", f"/v1/collections/{quote(name, safe='')}/truncate"
        )
