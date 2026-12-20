import { del, post, put } from "@/lib/api/client";
import type {
  Collection,
  CollectionInput,
  CollectionUpdate,
  EmbeddingCredentialsInput
} from "@/lib/api/types";

const path = (name: string) => `/v1/collections/${encodeURIComponent(name)}`;

export const collectionHref = (name: string) =>
  `/collections/${encodeURIComponent(name)}`;

export const createCollection = (input: CollectionInput) =>
  post<Collection>("/v1/collections", input);

export const updateCollection = (name: string, update: CollectionUpdate) =>
  put<Collection>(path(name), update);

export const truncateCollection = (name: string) =>
  post(`${path(name)}/truncate`);

export const deleteCollection = (name: string) => del(path(name));

export const verifyEmbedding = (input: EmbeddingCredentialsInput) =>
  post("/v1/admin/embedding-presets/test", input);
