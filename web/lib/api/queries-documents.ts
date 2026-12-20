import {
  infiniteQueryOptions,
  keepPreviousData,
  queryOptions
} from "@tanstack/react-query";
import { get } from "./client";
import type {
  Document,
  DocumentChunkList,
  DocumentElementList,
  DocumentList,
  UploadSession
} from "./types";

export type DocumentSort =
  "created_at" | "updated_at" | "filename" | "file_size" | "chunk_count";

export type DocumentFilters = {
  q: string;
  status: string;
  sort: DocumentSort;
  order: "asc" | "desc";
};

type DocumentPage = { cursor: string | null; offset: number };

const DOCUMENT_PAGE = 50;
const CHUNK_PAGE = 200;
const ELEMENT_PAGE = 200;

const collectionPath = (name: string): string =>
  `/v1/collections/${encodeURIComponent(name)}`;

const documentPath = (name: string, id: string): string =>
  `${collectionPath(name)}/documents/${encodeURIComponent(id)}`;

export const documentQueries = {
  documents: (name: string, filters: DocumentFilters) =>
    infiniteQueryOptions({
      queryKey: ["collections", name, "documents", filters],
      initialPageParam: { cursor: null, offset: 0 } as DocumentPage,
      queryFn: ({ pageParam }) =>
        get<DocumentList>(`${collectionPath(name)}/documents`, {
          q: filters.q || undefined,
          status: filters.status || undefined,
          sort: filters.sort,
          order: filters.order,
          limit: DOCUMENT_PAGE,
          include_total: pageParam.offset === 0,
          cursor: pageParam.cursor ?? undefined,
          offset:
            filters.sort === "created_at" || pageParam.offset === 0
              ? undefined
              : pageParam.offset
        }),
      getNextPageParam: (last, pages): DocumentPage | undefined => {
        const loaded = pages.reduce((n, page) => n + page.documents.length, 0);
        if (filters.sort === "created_at") {
          return last.next_cursor
            ? { cursor: last.next_cursor, offset: loaded }
            : undefined;
        }
        const total = pages[0]?.total;
        if (total != null && loaded >= total) return undefined;
        return last.documents.length >= DOCUMENT_PAGE
          ? { cursor: null, offset: loaded }
          : undefined;
      },
      placeholderData: keepPreviousData
    }),
  document: (name: string, id: string) =>
    queryOptions({
      queryKey: ["collections", name, "document", id],
      queryFn: () => get<Document>(documentPath(name, id))
    }),
  chunks: (name: string, id: string) =>
    infiniteQueryOptions({
      queryKey: ["collections", name, "document", id, "chunks"],
      initialPageParam: 0,
      queryFn: ({ pageParam }) =>
        get<DocumentChunkList>(`${documentPath(name, id)}/chunks`, {
          limit: CHUNK_PAGE,
          offset: pageParam
        }),
      getNextPageParam: (last, pages) => {
        const loaded = pages.reduce((n, page) => n + page.chunks.length, 0);
        return last.chunks.length >= CHUNK_PAGE && loaded < last.total
          ? loaded
          : undefined;
      }
    }),
  elements: (name: string, id: string) =>
    infiniteQueryOptions({
      queryKey: ["collections", name, "document", id, "elements"],
      initialPageParam: 0,
      queryFn: ({ pageParam }) =>
        get<DocumentElementList>(`${documentPath(name, id)}/elements`, {
          limit: ELEMENT_PAGE,
          offset: pageParam
        }),
      getNextPageParam: (last, pages) => {
        const loaded = pages.reduce((n, page) => n + page.elements.length, 0);
        return last.elements.length >= ELEMENT_PAGE && loaded < last.total
          ? loaded
          : undefined;
      }
    }),
  uploadSession: (name: string, id: string) =>
    queryOptions({
      queryKey: ["collections", name, "upload-session", id],
      queryFn: () =>
        get<UploadSession>(
          `${collectionPath(name)}/upload-sessions/${encodeURIComponent(id)}`
        )
    })
};
