from __future__ import annotations

from typing import Any, NotRequired, TypedDict


class VectorEntry(TypedDict):
    id: str
    embedding: list[float]
    text: NotRequired[str]
    metadata: NotRequired[dict[str, Any]]


class UpsertResponse(TypedDict):
    status: str
    upserted: int


class DeleteResponse(TypedDict):
    status: str
    deleted: int


class VectorRecord(TypedDict):
    id: str
    document_id: str | None
    chunk_index: int
    text: str
    metadata: dict[str, Any]
    embedding: list[float]


class VectorFetchResponse(TypedDict):
    vectors: list[VectorRecord]
