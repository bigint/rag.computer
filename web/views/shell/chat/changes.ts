import { post, put } from "@/lib/api/client";
import type {
  ChatQuestionSuggestionsResponse,
  JsonValue,
  Preferences
} from "@/lib/api/types";

export const saveChatPreferences = (chat: { [key: string]: JsonValue }) =>
  put<Preferences>("/v1/auth/preferences", { data: { chat } });

export const suggestQuestions = (collection: string, model: string | null) =>
  post<ChatQuestionSuggestionsResponse>("/v1/chat/question-suggestions", {
    collection,
    ...(model ? { model } : {})
  });
