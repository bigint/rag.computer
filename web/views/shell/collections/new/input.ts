import { field } from "@/lib/api/action";
import type {
  ChunkStrategy,
  CollectionInput,
  EmbeddingCredentialsInput,
  EmbeddingProvider,
  JsonValue,
  SearchMode
} from "@/lib/api/types";

type JsonObject = { [key in string]: JsonValue };

type Built =
  | { ok: true; input: CollectionInput }
  | { ok: false; errors: Record<string, string[]> };

const numberOr = (form: FormData, name: string): number | undefined => {
  const text = field(form, name).trim();
  return text === "" ? undefined : Number(text);
};

export const schemaOf = (
  text: string
): { ok: true; value: JsonObject | undefined } | { ok: false } => {
  if (text.trim() === "") return { ok: true, value: undefined };
  try {
    const parsed: unknown = JSON.parse(text);
    if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed))
      return { ok: false };
    return { ok: true, value: parsed as JsonObject };
  } catch {
    return { ok: false };
  }
};

export const credentialsOf = (form: FormData): EmbeddingCredentialsInput => {
  const provider = field(form, "embedding_provider") as EmbeddingProvider;
  const baseUrl = field(form, "embedding_base_url").trim();
  return {
    provider,
    model: field(form, "embedding_model").trim(),
    api_key: field(form, "embedding_api_key"),
    base_url: provider === "openai_compatible" && baseUrl ? baseUrl : null
  };
};

export const collectionInputOf = (form: FormData): Built => {
  const preset = field(form, "embedding_preset_id");
  const schema = schemaOf(field(form, "metadata_schema"));
  if (!schema.ok) {
    return {
      ok: false,
      errors: { metadata_schema: ["must be a JSON object"] }
    };
  }
  const minScore = field(form, "default_min_score").trim();
  const embedding: Partial<CollectionInput> = preset
    ? { embedding_preset_id: preset }
    : (() => {
        const credentials = credentialsOf(form);
        return {
          embedding_provider: credentials.provider,
          embedding_model: credentials.model,
          embedding_api_key: credentials.api_key || null,
          embedding_base_url: credentials.base_url,
          dimension: numberOr(form, "dimension") ?? null
        };
      })();
  const rerankingKey = field(form, "reranking_api_key").trim();
  const tenant = field(form, "tenant_field").trim();
  return {
    ok: true,
    input: {
      name: field(form, "name").trim(),
      description: field(form, "description").trim(),
      ...embedding,
      chunk_strategy: field(form, "chunk_strategy") as ChunkStrategy,
      chunk_size: numberOr(form, "chunk_size"),
      chunk_overlap: numberOr(form, "chunk_overlap"),
      default_search_mode: field(form, "default_search_mode") as SearchMode,
      default_top_k: numberOr(form, "default_top_k"),
      default_min_score: minScore === "" ? null : Number(minScore),
      reranking_enabled: form.get("reranking_enabled") === "on",
      reranking_model: field(form, "reranking_model").trim() || undefined,
      reranking_api_key: rerankingKey || null,
      multimodal_enabled: form.get("multimodal_enabled") === "on",
      multimodal_enrichment_enabled:
        form.get("multimodal_enrichment_enabled") === "on",
      tenant_field: tenant || null,
      metadata_schema: schema.value
    }
  };
};
