import type { PageOptions } from "./common.js";

export type DocumentStatusValue = "pending" | "processing" | "ready" | "failed";

export interface DocumentProgress {
  document_id: string;
  collection_name: string;
  step: string;
  status: string;
  message: string;
  progress: number;
  detail: Record<string, unknown>;
}

export interface Document {
  id: string;
  collection_id: string;
  filename: string;
  file_type: string;
  file_size: number;
  chunk_count: number;
  multimodal_element_count: number;
  status: DocumentStatusValue;
  error_message: string | null;
  metadata: Record<string, unknown>;
  content_hash: string | null;
  deduped: boolean;
  progress: DocumentProgress;
  created_at: string;
  updated_at: string;
}

export interface GlobalDocument extends Document {
  collection_name: string;
}

export interface DocumentListResponse {
  documents: Document[];
  total: number | null;
  next_cursor?: string | null;
}

export interface GlobalDocumentListResponse {
  documents: GlobalDocument[];
  total: number | null;
  next_cursor: string | null;
}

export type DocumentSort =
  | "created_at"
  | "updated_at"
  | "filename"
  | "file_size"
  | "chunk_count"
  | "status";

export interface DocumentListOptions extends PageOptions {
  order?: "asc" | "desc";
  q?: string;
  sort?: DocumentSort;
  status?: DocumentStatusValue;
}

export interface GlobalDocumentListOptions extends DocumentListOptions {
  collection?: string;
}

export interface DocumentChunk {
  id: string;
  document_id: string | null;
  chunk_index: number;
  text: string;
  metadata: Record<string, unknown>;
}

export interface DocumentChunkListResponse {
  chunks: DocumentChunk[];
  total: number;
}

export interface MultimodalElementRef {
  id: string;
  kind: string;
  page_no: number | null;
  text: string;
  summary: string | null;
  asset_url: string | null;
}

export interface DocumentElement {
  id: string;
  document_id: string;
  collection_id: string;
  element_index: number;
  kind: string;
  text: string;
  summary: string | null;
  caption: string | null;
  asset_path: string | null;
  page_no: number | null;
  bbox: unknown;
  char_start: number | null;
  char_end: number | null;
  surrounding_context: string | null;
  metadata: Record<string, unknown>;
  enrichment_status: "not_requested" | "pending" | "ready" | "failed" | (string & {});
  enrichment_error: string | null;
  created_at: string;
  updated_at: string;
}

export interface DocumentElementListResponse {
  elements: DocumentElement[];
  total: number;
}

export interface DocumentStatus {
  id: string;
  status: DocumentStatusValue;
  error_message: string | null;
  chunk_count: number;
  multimodal_element_count: number;
  progress: DocumentProgress;
}

export interface BatchStatusResponse {
  documents: DocumentStatus[];
  total: number;
}

export interface BatchGetDocumentsResponse {
  documents: Document[];
  total: number;
}

export interface DocumentBatchError {
  document_id: string;
  error: string;
}

export interface BatchDeleteDocumentsResponse {
  status: string;
  deleted: number;
  errors: DocumentBatchError[];
}

export interface BatchReprocessDocumentsResponse {
  status: string;
  queued: number;
  errors: DocumentBatchError[];
}

export interface UploadSessionCreateRequest {
  total_files: number;
  total_bytes: number;
  metadata?: Record<string, unknown>;
}

export interface UploadSessionItem {
  id: string;
  client_item_id: string;
  document_id: string | null;
  filename: string;
  file_type: string;
  file_size: number;
  content_hash: string | null;
  status: string;
  document_status: DocumentStatusValue | null;
  error_message: string | null;
  created_at: string;
  updated_at: string;
}

export interface UploadSession {
  id: string;
  collection_id: string;
  collection_name: string;
  status: string;
  total_files: number;
  total_bytes: number;
  uploaded_files: number;
  queued_files: number;
  processing_files: number;
  completed_files: number;
  failed_files: number;
  canceled_files: number;
  active_files: number;
  recent_items: UploadSessionItem[];
  metadata: Record<string, unknown>;
  created_at: string;
  updated_at: string;
  closed_at: string | null;
}

export interface UploadSessionFileResponse {
  item: UploadSessionItem;
  session: UploadSession;
}

export type FileInput = File | Blob | Buffer | Uint8Array | { path: string; name?: string };
