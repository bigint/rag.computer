import type { SearchMode } from "./collections.js";
import type { QueryTimings } from "./query.js";

export type ChatProvider = "openai" | "openai_compatible";

export type ChatRole = "user" | "assistant" | "system";

export interface ChatQuestionSuggestionsBody {
  collection: string;
  model?: string;
  temperature?: number;
}

export interface ChatQuestionSuggestionsResponse {
  collection: string;
  questions: string[];
  generated_at: string | null;
  model: string | null;
}

export interface ChatCreateBody {
  message: string;
  collection: string;
  stream?: boolean;
  model_provider?: ChatProvider;
  model?: string;
  temperature?: number;
  top_k?: number;
  search_mode?: SearchMode;
  min_score?: number;
  rerank?: boolean;
  filters?: Record<string, unknown>;
  multimodal?: boolean;
  system_prompt?: string;
  provider_api_key?: string;
  provider_base_url?: string;
}

export interface ChatElementRef {
  document_id: string | null;
  element_index: number;
  kind: string;
  text: string;
  summary: string | null;
  caption: string | null;
  asset_path: string | null;
  page_no: number | null;
  bbox: unknown;
  metadata: Record<string, unknown>;
}

export interface ChatSource {
  id: string;
  text: string;
  score: number;
  document_id: string | null;
  document_filename: string | null;
  chunk_index: number | null;
  page_no: number | null;
  char_start: number | null;
  char_end: number | null;
  multimodal_elements: ChatElementRef[];
  metadata: Record<string, unknown>;
}

export interface ChatMessage {
  id: string;
  role: ChatRole;
  content: string;
  status: "complete" | "error";
  error_message: string | null;
  model_provider: string | null;
  model: string | null;
  retrieval: Record<string, unknown>;
  sources: ChatSource[];
  created_at: string;
}

export interface ChatCreateResponse {
  message: ChatMessage;
  assistant_message: ChatMessage;
  sources: ChatSource[];
  timings: QueryTimings | null;
}

export interface ChatSourcesEvent {
  collection: string;
  sources: ChatSource[];
  timings: QueryTimings;
}

export type ChatStreamEvent =
  | { event: "user_message"; data: ChatMessage }
  | { event: "sources"; data: ChatSourcesEvent }
  | { event: "delta"; data: { delta: string } }
  | { event: "assistant_message"; data: ChatMessage }
  | { event: "done"; data: Record<string, never> }
  | { event: "error"; data: { error: string } };
