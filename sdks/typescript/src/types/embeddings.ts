export type EmbeddingProvider = "openai" | "openai_compatible" | "cohere" | "voyage";

export interface EmbeddingModelInfo {
  provider: EmbeddingProvider;
  model: string;
  dimension: number;
  description: string;
}

export interface EmbeddingModelListResponse {
  models: EmbeddingModelInfo[];
}
