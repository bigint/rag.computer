import type { PageOptions } from "./common.js";
import type { EmbeddingProvider } from "./embeddings.js";

export type ChunkStrategy = "paragraph" | "recursive";

export type SearchMode = "semantic" | "keyword" | "hybrid";

export type VectorIndex = "hnsw" | "exact";

export interface Collection {
  id: string;
  name: string;
  description: string;
  embedding_provider: EmbeddingProvider;
  embedding_model: string;
  dimension: number;
  chunk_size: number;
  chunk_overlap: number;
  chunk_strategy: ChunkStrategy;
  tenant_field: string | null;
  has_metadata_schema: boolean;
  document_count: number;
  has_api_key: boolean;
  embedding_preset_id: string | null;
  reranking_enabled: boolean;
  reranking_model: string;
  has_reranking_api_key: boolean;
  multimodal_enabled: boolean;
  multimodal_enrichment_enabled: boolean;
  default_top_k: number;
  default_min_score: number | null;
  default_search_mode: SearchMode;
  vector_index: VectorIndex;
  metadata: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface CollectionListOptions extends PageOptions {
  name?: string;
}

export interface CollectionListResponse {
  collections: Collection[];
  total: number | null;
  next_cursor: string | null;
}

export interface VectorTableStats {
  rows: number;
  table_bytes: number;
  index: VectorIndex;
}

export interface CollectionStatsResponse {
  collection: string;
  document_count: number;
  total_chunks: number;
  total_tokens: number;
  total_size_bytes: number;
  status_counts: Record<string, number>;
  vectors: VectorTableStats;
}

export interface CreateCollectionBody {
  name: string;
  description?: string;
  embedding_preset_id?: string | null;
  embedding_provider?: EmbeddingProvider | null;
  embedding_model?: string | null;
  embedding_api_key?: string | null;
  embedding_base_url?: string | null;
  dimension?: number | null;
  chunk_size?: number;
  chunk_overlap?: number;
  chunk_strategy?: ChunkStrategy;
  tenant_field?: string | null;
  metadata_schema?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
  reranking_enabled?: boolean;
  reranking_model?: string;
  reranking_api_key?: string | null;
  multimodal_enabled?: boolean;
  multimodal_enrichment_enabled?: boolean;
  default_top_k?: number;
  default_min_score?: number | null;
  default_search_mode?: SearchMode;
}

export interface UpdateCollectionBody {
  description?: string | null;
  metadata?: Record<string, unknown>;
  embedding_api_key?: string | null;
  reranking_enabled?: boolean | null;
  reranking_model?: string | null;
  reranking_api_key?: string | null;
  multimodal_enabled?: boolean | null;
  multimodal_enrichment_enabled?: boolean | null;
  default_top_k?: number | null;
  default_min_score?: number | null;
  default_search_mode?: SearchMode | null;
  chunk_strategy?: ChunkStrategy | null;
  metadata_schema?: Record<string, unknown>;
}
