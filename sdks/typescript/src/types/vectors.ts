export interface VectorEntry {
  id: string;
  embedding: number[];
  text?: string;
  metadata?: Record<string, unknown>;
}

export interface UpsertResponse {
  status: string;
  upserted: number;
}

export interface DeleteResponse {
  status: string;
  deleted: number;
}

export interface VectorRecord {
  id: string;
  document_id: string | null;
  chunk_index: number;
  text: string;
  metadata: Record<string, unknown>;
  embedding: number[];
}

export interface VectorFetchResponse {
  vectors: VectorRecord[];
}
