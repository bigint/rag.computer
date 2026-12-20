from __future__ import annotations

from typing import TYPE_CHECKING, Any
from urllib.parse import quote

from bigrag.types.vectors import (
    DeleteResponse,
    UpsertResponse,
    VectorEntry,
    VectorFetchResponse,
)

if TYPE_CHECKING:
    from bigrag._core import BigRAGCore


class VectorsResource:
    def __init__(self, client: BigRAGCore) -> None:
        self._client = client

    async def upsert(self, collection: str, vectors: list[VectorEntry]) -> UpsertResponse:
        return await self._client._request(
            "POST", _vectors_path(collection, "upsert"), json={"vectors": vectors}
        )

    async def delete(self, collection: str, ids: list[str]) -> DeleteResponse:
        return await self._client._request(
            "POST", _vectors_path(collection, "delete"), json={"ids": ids}
        )

    async def delete_by_filter(self, collection: str, filter: dict[str, Any]) -> DeleteResponse:
        return await self._client._request(
            "POST", _vectors_path(collection, "delete"), json={"filter": filter}
        )

    async def fetch(self, collection: str, ids: list[str]) -> VectorFetchResponse:
        return await self._client._request(
            "POST", _vectors_path(collection, "fetch"), json={"ids": ids}
        )


def _vectors_path(collection: str, action: str) -> str:
    return f"/v1/collections/{quote(collection, safe='')}/vectors/{action}"
