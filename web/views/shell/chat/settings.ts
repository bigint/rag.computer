import type {
  ChatCreateRequest,
  JsonValue,
  Preferences,
  SearchMode
} from "@/lib/api/types";

export type ChatSettings = {
  model: string | null;
  temperature: number | null;
  topK: number | null;
  searchMode: SearchMode | null;
  rerank: boolean | null;
  multimodal: boolean | null;
  systemPrompt: string | null;
  hasKey: boolean;
};

const modes: SearchMode[] = ["semantic", "keyword", "hybrid"];

const textOf = (value: JsonValue | undefined): string | null =>
  typeof value === "string" && value.trim() !== "" ? value : null;

const numberOf = (value: JsonValue | undefined): number | null =>
  typeof value === "number" && Number.isFinite(value) ? value : null;

const flagOf = (value: JsonValue | undefined): boolean | null =>
  typeof value === "boolean" ? value : null;

export const settingsOf = (
  preferences: Preferences | undefined
): ChatSettings => {
  const raw = preferences?.data.chat;
  const chat =
    raw && typeof raw === "object" && !Array.isArray(raw)
      ? (raw as { [key: string]: JsonValue })
      : {};
  const mode = chat.search_mode;
  return {
    model: textOf(chat.model),
    temperature: numberOf(chat.temperature),
    topK: numberOf(chat.top_k),
    searchMode: modes.find((m) => m === mode) ?? null,
    rerank: flagOf(chat.rerank),
    multimodal: flagOf(chat.multimodal),
    systemPrompt: textOf(chat.system_prompt),
    hasKey: chat.has_openai_key === true
  };
};

export const requestOf = (
  message: string,
  collection: string,
  settings: ChatSettings
): ChatCreateRequest => {
  const request: ChatCreateRequest = { message, collection, stream: true };
  if (settings.model) request.model = settings.model;
  if (settings.temperature !== null) request.temperature = settings.temperature;
  if (settings.topK !== null) request.top_k = settings.topK;
  if (settings.searchMode) request.search_mode = settings.searchMode;
  if (settings.rerank !== null) request.rerank = settings.rerank;
  if (settings.multimodal !== null) request.multimodal = settings.multimodal;
  if (settings.systemPrompt) request.system_prompt = settings.systemPrompt;
  return request;
};
