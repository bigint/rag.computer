import { useImperativeHandle, useRef, useState } from "react";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import type { ChatSource, QueryTimings } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { pluralize } from "@/lib/text";

export type SourcesHandle = { show: (n: number) => void };

const HIGHLIGHT_MS = 1600;

const ms = (value: number): string =>
  value > 0 && value < 1 ? "<1 ms" : `${Math.round(value)} ms`;

const documentHref = (collection: string, id: string): string =>
  `/collections/${encodeURIComponent(collection)}/documents/${encodeURIComponent(id)}`;

export const Sources = ({
  collection,
  sources,
  timings,
  ref
}: {
  collection: string;
  sources: ChatSource[];
  timings: QueryTimings | null;
  ref?: React.Ref<SourcesHandle>;
}) => {
  const details = useRef<HTMLDetailsElement>(null);
  const items = useRef(new Map<number, HTMLLIElement>());
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [lit, setLit] = useState<number | null>(null);

  useImperativeHandle(ref, () => ({
    show: (n) => {
      if (details.current) details.current.open = true;
      requestAnimationFrame(() =>
        items.current.get(n)?.scrollIntoView({ block: "nearest" })
      );
      setLit(n);
      if (timer.current) clearTimeout(timer.current);
      timer.current = setTimeout(() => setLit(null), HIGHLIGHT_MS);
    }
  }));

  if (sources.length === 0) return null;
  return (
    <details ref={details} className="group/sources">
      <summary className="flex w-fit cursor-pointer list-none items-center gap-1.5 rounded-md px-1.5 py-0.5 -ms-1.5 text-xs text-ink-muted hover:bg-raised hover:text-ink [&::-webkit-details-marker]:hidden">
        <Icon
          name="next"
          className="size-3.5 transition-transform group-open/sources:rotate-90"
        />
        {pluralize(sources.length, "source")}
        {timings && (
          <span className="font-mono text-ink-faint">
            {timings.cache_hit ? "cached, " : ""}
            {ms(timings.total_ms)}
          </span>
        )}
      </summary>
      {timings && (
        <p className="mt-1.5 font-mono text-2xs text-ink-faint">
          embed {ms(timings.embed_ms)} · search {ms(timings.search_ms)}
          {timings.rerank_ms > 0 ? ` · rerank ${ms(timings.rerank_ms)}` : ""}
          {timings.cache_hit ? ` · cache ${ms(timings.cache_ms)}` : ""}
        </p>
      )}
      <ol className="mt-2 flex flex-col overflow-hidden rounded-card border border-line bg-canvas">
        {sources.map((source, index) => {
          const n = index + 1;
          const name =
            source.document_filename ??
            (source.document_id ? source.document_id : "Unknown document");
          return (
            <li
              key={source.id}
              ref={(el) => {
                if (el) items.current.set(n, el);
                else items.current.delete(n);
              }}
              className={cx(
                "flex gap-3 border-line px-3 py-2 transition-colors duration-300 not-first:border-t",
                lit === n && "bg-accent-soft"
              )}
            >
              <span className="mt-0.5 h-fit rounded-sm bg-raised px-1 font-mono text-2xs font-medium text-ink">
                {n}
              </span>
              <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                <div className="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5 text-xs">
                  {source.document_id ? (
                    <Link
                      href={documentHref(collection, source.document_id)}
                      className="min-w-0 truncate font-medium text-ink underline decoration-ink-subtle underline-offset-2 hover:decoration-current"
                    >
                      {name}
                    </Link>
                  ) : (
                    <span className="min-w-0 truncate font-medium text-ink">
                      {name}
                    </span>
                  )}
                  {source.page_no !== null && (
                    <span className="text-ink-muted">
                      page {source.page_no}
                    </span>
                  )}
                  {source.chunk_index !== null && (
                    <span className="font-mono text-ink-faint">
                      chunk {source.chunk_index}
                    </span>
                  )}
                  <span className="ms-auto font-mono text-ink-faint">
                    {source.score.toFixed(3)}
                  </span>
                </div>
                <p className="line-clamp-3 text-xs text-ink-muted wrap-anywhere whitespace-pre-wrap">
                  {source.text}
                </p>
              </div>
            </li>
          );
        })}
      </ol>
    </details>
  );
};
