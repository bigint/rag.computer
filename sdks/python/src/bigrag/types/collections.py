from __future__ import annotations

from typing import Any, Literal, NotRequired, TypedDict

from .embeddings import EmbeddingProvider
from .query import SearchMode

ChunkStrategy = Literal["paragraph", "recursive"]
VectorIndex = Literal["hnsw", "exact"]


class Collection(TypedDict):
    id: str
    name: str
    description: str
    embedding_provider: EmbeddingProvider
    embedding_model: str
    dimension: int
    chunk_size: int
    chunk_overlap: int
    chunk_strategy: ChunkStrategy
    tenant_field: str | None
    has_metadata_schema: bool
    document_count: int
    has_api_key: bool
    embedding_preset_id: str | None
    reranking_enabled: bool
    reranking_model: str
    has_reranking_api_key: bool
    multimodal_enabled: bool
    multimodal_enrichment_enabled: bool
    default_top_k: int
    default_min_score: float | None
    default_search_mode: SearchMode
    vector_index: VectorIndex
    metadata: dict[str, Any]
    created_at: str
    updated_at: str


class CollectionListResponse(TypedDict):
    collections: list[Collection]
    total: int | None
    next_cursor: str | None


class VectorTableStats(TypedDict):
    rows: int
    table_bytes: int
    index: VectorIndex


class CollectionStatsResponse(TypedDict):
    collection: str
    document_count: int
    total_chunks: int
    total_tokens: int
    total_size_bytes: int
    status_counts: dict[str, int]
    vectors: VectorTableStats


class CreateCollectionBody(TypedDict):
    name: str
    description: NotRequired[str]
    embedding_preset_id: NotRequired[str | None]
    embedding_provider: NotRequired[EmbeddingProvider | None]
    embedding_model: NotRequired[str | None]
    embedding_api_key: NotRequired[str | None]
    embedding_base_url: NotRequired[str | None]
    dimension: NotRequired[int | None]
    chunk_size: NotRequired[int]
    chunk_overlap: NotRequired[int]
    chunk_strategy: NotRequired[ChunkStrategy]
    tenant_field: NotRequired[str | None]
    metadata_schema: NotRequired[dict[str, Any]]
    metadata: NotRequired[dict[str, Any]]
    reranking_enabled: NotRequired[bool]
    reranking_model: NotRequired[str]
    reranking_api_key: NotRequired[str | None]
    multimodal_enabled: NotRequired[bool]
    multimodal_enrichment_enabled: NotRequired[bool]
    default_top_k: NotRequired[int]
    default_min_score: NotRequired[float | None]
    default_search_mode: NotRequired[SearchMode]


class UpdateCollectionBody(TypedDict, total=False):
    description: str | None
    metadata: dict[str, Any]
    embedding_api_key: str | None
    reranking_enabled: bool | None
    reranking_model: str | None
    reranking_api_key: str | None
    multimodal_enabled: bool | None
    multimodal_enrichment_enabled: bool | None
    default_top_k: int | None
    default_min_score: float | None
    default_search_mode: SearchMode | None
    chunk_strategy: ChunkStrategy | None
    metadata_schema: dict[str, Any]
