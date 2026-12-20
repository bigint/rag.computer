from __future__ import annotations

from typing import Literal, TypedDict

EmbeddingProvider = Literal["openai", "openai_compatible", "cohere", "voyage"]


class EmbeddingModelInfo(TypedDict):
    provider: EmbeddingProvider
    model: str
    dimension: int
    description: str


class EmbeddingModelListResponse(TypedDict):
    models: list[EmbeddingModelInfo]
