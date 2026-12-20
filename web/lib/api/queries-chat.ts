import { queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type {
  ChatQuestionSuggestionsResponse,
  CollectionList,
  Preferences
} from "./types";

const COLLECTION_LIMIT = 1000;

export const collectionChoices = () =>
  queryOptions({
    queryKey: ["collections", "all"],
    queryFn: () =>
      get<CollectionList>("/v1/collections", { limit: COLLECTION_LIMIT })
  });

export const chatQueries = {
  preferences: () =>
    queryOptions({
      queryKey: ["preferences"],
      queryFn: () => get<Preferences>("/v1/auth/preferences")
    }),
  suggestions: (collection: string) =>
    queryOptions({
      queryKey: ["collections", collection, "question-suggestions"],
      queryFn: () =>
        get<ChatQuestionSuggestionsResponse>("/v1/chat/question-suggestions", {
          collection
        }),
      enabled: collection !== ""
    })
};
