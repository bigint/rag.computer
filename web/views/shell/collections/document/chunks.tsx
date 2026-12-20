import { useInfiniteQuery } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import { Spinner } from "@/components/pending";
import { Card, CardHeader } from "@/components/ui/card";
import { Rows, useVirtualRows } from "@/components/ui/virtual";
import { documentQueries } from "@/lib/api/queries-documents";
import type { DocumentChunk, JsonValue } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { formatNumber } from "@/lib/text";

const POSITION_KEYS = new Set(["char_start", "char_end", "page_no"]);

const numberAt = (
  metadata: { [key in string]: JsonValue },
  key: string
): number | null => {
  const value = metadata[key];
  return typeof value === "number" ? value : null;
};

const ChunkRow = ({ chunk }: { chunk: DocumentChunk }) => {
  const start = numberAt(chunk.metadata, "char_start");
  const end = numberAt(chunk.metadata, "char_end");
  const page = numberAt(chunk.metadata, "page_no");
  const extra = Object.entries(chunk.metadata).filter(
    ([key]) => !POSITION_KEYS.has(key)
  );
  return (
    <article className="flex flex-col gap-1.5 border-b border-line px-4 py-3">
      <header className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-muted">
        <span className="font-mono font-medium text-ink">
          #{chunk.chunk_index}
        </span>
        <span className="font-mono">{chunk.id}</span>
        {start != null && end != null && (
          <span>
            Characters {formatNumber(start)} to {formatNumber(end)}
          </span>
        )}
        {page != null && <span>Page {page}</span>}
      </header>
      <p className="text-sm/6 whitespace-pre-wrap text-ink wrap-anywhere">
        {chunk.text}
      </p>
      {extra.length > 0 && (
        <details className="text-xs text-ink-muted">
          <summary className="w-fit cursor-pointer hover:text-ink">
            Metadata, {extra.length} {extra.length === 1 ? "field" : "fields"}
          </summary>
          <dl className="mt-1.5 grid grid-cols-facts gap-x-4 gap-y-0.5 border-s-2 border-line-strong bg-surface px-3 py-2 font-mono">
            {extra.map(([key, value]) => (
              <div key={key} className="contents">
                <dt>{key}</dt>
                <dd className="min-w-0 text-ink wrap-anywhere">
                  {typeof value === "string" ? value : JSON.stringify(value)}
                </dd>
              </div>
            ))}
          </dl>
        </details>
      )}
    </article>
  );
};

export const Chunks = ({
  name,
  id,
  expected,
  processing
}: {
  name: string;
  id: string;
  expected: number;
  processing: boolean;
}) => {
  const read = useInfiniteQuery(documentQueries.chunks(name, id));
  const rows = read.data?.pages.flatMap((p) => p.chunks) ?? [];
  const total = read.data?.pages[0]?.total ?? expected;
  const scroller = useRef<HTMLDivElement>(null);
  const list = useVirtualRows({
    rows,
    keyOf: (chunk) => chunk.id,
    scroller,
    estimate: 140,
    newest: "start"
  });
  const lastShown = list.items.at(-1)?.index ?? 0;
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = read;
  useEffect(() => {
    if (hasNextPage && !isFetchingNextPage && lastShown >= rows.length - 8) {
      void fetchNextPage();
    }
  }, [hasNextPage, isFetchingNextPage, fetchNextPage, lastShown, rows.length]);

  return (
    <Card as="section" aria-labelledby="chunks-title">
      <CardHeader title="Chunks" id="chunks-title">
        <span className="text-xs font-normal text-ink-muted">
          {rows.length < total
            ? `${formatNumber(rows.length)} of ${formatNumber(total)} loaded`
            : `${formatNumber(total)} ${total === 1 ? "chunk" : "chunks"}`}
        </span>
      </CardHeader>
      {read.isPending ? (
        <Spinner />
      ) : rows.length === 0 ? (
        <p className="px-4 py-8 text-center text-ink-muted">
          {processing
            ? "Chunks appear here once the document is embedded."
            : "This document has no chunks."}
        </p>
      ) : (
        <div
          ref={scroller}
          className={cx(
            "overflow-auto overscroll-contain [overflow-anchor:none]",
            rows.length > 3 ? "h-[70svh] min-h-80" : "min-h-32 max-h-96"
          )}
          role="feed"
          aria-label="Chunks"
          aria-busy={isFetchingNextPage}
          // biome-ignore lint/a11y/noNoninteractiveTabindex: a scrolling list must take focus so the keyboard can scroll it
          tabIndex={0}
        >
          <Rows list={list}>
            {list.items.map((item) => {
              const chunk = rows[item.index];
              if (!chunk) return null;
              return (
                <div key={item.key} ref={list.measure} data-index={item.index}>
                  <ChunkRow chunk={chunk} />
                </div>
              );
            })}
          </Rows>
          {isFetchingNextPage && <Spinner />}
        </div>
      )}
    </Card>
  );
};
