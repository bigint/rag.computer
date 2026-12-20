import type { SearchMode } from "./collections.js";
import type { MultimodalElementRef } from "./documents.js";

export interface QueryBody {
  query: string;
  top_k?: number;
  filters?: Record<string, unknown>;
  min_score?: number;
  search_mode?: SearchMode;
  rerank?: boolean;
  multimodal?: boolean;
  skip_cache?: boolean;
}

export interface QueryResult {
  id: string;
  text: string;
  score: number;
  document_id: string | null;
  document_filename: string | null;
  chunk_index: number;
  page_no: number | null;
  char_start: number | null;
  char_end: number | null;
  multimodal_elements: MultimodalElementRef[];
  metadata: Record<string, unknown>;
  collection?: string;
}

export interface QueryTimings {
  embed_ms: number;
  search_ms: number;
  rerank_ms: number;
  cache_ms: number;
  total_ms: number;
  cache_hit: boolean;
}

export interface QueryResponse {
  results: QueryResult[];
  query: string;
  collection: string;
  total: number;
  timings?: QueryTimings;
}

export interface MultiQueryBody extends QueryBody {
  collections: string[];
}

export interface MultiQueryResult extends QueryResult {
  collection: string;
}

export interface MultiQueryResponse {
  results: MultiQueryResult[];
  query: string;
  collections: string[];
  total: number;
}

export interface BatchQueryItem extends QueryBody {
  collection: string;
}

export interface BatchQueryBody {
  queries: BatchQueryItem[];
}

export type BatchQueryResultItem = QueryResponse;

export interface BatchQueryResponse {
  results: BatchQueryResultItem[];
}
