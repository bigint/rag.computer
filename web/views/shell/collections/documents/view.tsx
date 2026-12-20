import { useInfiniteQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useState } from "react";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import {
  type DocumentSort,
  documentQueries,
  type DocumentFilters as Filters
} from "@/lib/api/queries-documents";
import type { Document } from "@/lib/api/types";
import { usePathname, useRouter, useSearchParams } from "@/lib/navigation";
import { formatNumber, pluralize } from "@/lib/text";
import { useCollection } from "../name/frame";
import { BatchActions } from "./batch-actions";
import { DocumentFilters, sortValue } from "./document-filters";
import { DocumentsTable } from "./documents-table";
import { UploadPanel } from "./upload-panel";

const SORTABLE: DocumentSort[] = [
  "created_at",
  "updated_at",
  "filename",
  "file_size",
  "chunk_count"
];

const readFilters = (search: URLSearchParams): Filters => {
  const [sort = "", order = ""] = (search.get("sort") ?? "").split(":");
  return {
    q: (search.get("q") ?? "").trim(),
    status: search.get("status") ?? "",
    sort: (SORTABLE as string[]).includes(sort)
      ? (sort as DocumentSort)
      : "created_at",
    order: order === "asc" ? "asc" : "desc"
  };
};

export const DocumentsView = () => {
  const { name = "" } = useParams({ strict: false });
  const router = useRouter();
  const path = usePathname();
  const search = useSearchParams();
  const filters = readFilters(search);
  const collection = useCollection();
  const list = useInfiniteQuery(documentQueries.documents(name, filters));
  const [selected, setSelected] = useState<Set<string>>(new Set());

  if (!list.data) {
    return <Pending queries={[list]} />;
  }

  const documents: Document[] = list.data.pages.flatMap((p) => p.documents);
  const total = list.data.pages[0]?.total ?? null;
  const shownIds = new Set(documents.map((d) => d.id));
  const chosen = [...selected].filter((id) => shownIds.has(id));
  const filtered = Boolean(filters.q || filters.status);

  const setParam = (key: string, value: string) => {
    const next = new URLSearchParams(search.toString());
    if (value) next.set(key, value);
    else next.delete(key);
    const text = next.toString();
    setSelected(new Set());
    router.replace(text ? `${path}?${text}` : path);
  };

  const toggle = (id: string) => {
    setSelected((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const toggleAll = () => {
    setSelected(
      documents.every((d) => selected.has(d.id))
        ? new Set()
        : new Set(documents.map((d) => d.id))
    );
  };

  return (
    <>
      <UploadPanel collection={collection} />
      <Card as="section" aria-label="Documents">
        <CardHeader>
          {chosen.length > 0 ? (
            <BatchActions
              name={name}
              ids={chosen}
              onDone={() => setSelected(new Set())}
            />
          ) : (
            <DocumentFilters
              q={search.get("q") ?? ""}
              status={filters.status}
              sort={sortValue(filters.sort, filters.order)}
              setParam={setParam}
            />
          )}
          <span className="text-xs font-normal text-ink-muted">
            {total == null
              ? `Showing ${pluralize(documents.length, "document")}`
              : documents.length === total
                ? `Showing ${pluralize(total, "document")}`
                : `Showing ${formatNumber(documents.length)} of ${pluralize(total, "document")}`}
          </span>
        </CardHeader>
        <DocumentsTable
          name={name}
          documents={documents}
          selected={selected}
          filtered={filtered}
          onToggle={toggle}
          onToggleAll={toggleAll}
        />
        {list.hasNextPage && (
          <CardFooter
            action={
              <Button
                type="button"
                size="small"
                disabled={list.isFetchingNextPage}
                onClick={() => void list.fetchNextPage()}
              >
                {list.isFetchingNextPage ? "Loading…" : "Load more"}
              </Button>
            }
          >
            More documents match. Load them in pages of 50.
          </CardFooter>
        )}
      </Card>
    </>
  );
};
