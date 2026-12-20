import { formatMs } from "@/components/charts/format";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { Link } from "@/components/link";
import { Badge, EmptyState } from "@/components/page";
import { Card, CardHeader } from "@/components/ui/card";
import type { QueryResponse, QueryResult } from "@/lib/api/types";
import { pluralize, sentenceCase } from "@/lib/text";
import { Highlight } from "./highlight";

const HIDDEN_METADATA = new Set([
  "char_start",
  "char_end",
  "page_no",
  "multimodal_elements",
  "content_kinds"
]);

const Timings = ({ response }: { response: QueryResponse }) => {
  const t = response.timings;
  if (!t) return null;
  return (
    <StatGrid label="Timings">
      <StatTile label="Embedding" value={formatMs(t.embed_ms)} />
      <StatTile label="Search" value={formatMs(t.search_ms)} />
      <StatTile label="Rerank" value={formatMs(t.rerank_ms)} />
      <StatTile
        label="Total"
        value={formatMs(t.total_ms)}
        delta={{
          text: t.cache_hit ? "from cache" : "not cached",
          tone: "flat"
        }}
      />
    </StatGrid>
  );
};

const ResultRow = ({
  name,
  query,
  rank,
  result
}: {
  name: string;
  query: string;
  rank: number;
  result: QueryResult;
}) => {
  const extra = Object.entries(result.metadata).filter(
    ([key]) => !HIDDEN_METADATA.has(key)
  );
  return (
    <li className="flex flex-col gap-2 border-t border-line px-4 py-3 first:border-t-0">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-muted">
        <span className="font-mono font-medium text-ink">#{rank}</span>
        <Badge mono>{result.score.toFixed(4)}</Badge>
        {result.document_id ? (
          <Link
            href={`/collections/${encodeURIComponent(name)}/documents/${result.document_id}`}
            className="font-medium text-ink hover:underline"
          >
            {result.document_filename ?? result.document_id}
          </Link>
        ) : (
          <span className="font-mono">{result.id}</span>
        )}
        <span>Chunk {result.chunk_index}</span>
        {result.page_no != null && <span>Page {result.page_no}</span>}
        {result.char_start != null && result.char_end != null && (
          <span>
            Characters {result.char_start} to {result.char_end}
          </span>
        )}
      </div>
      <p className="text-sm/6 whitespace-pre-wrap text-ink wrap-anywhere">
        <Highlight text={result.text} query={query} />
      </p>
      {result.multimodal_elements.length > 0 && (
        <ul className="flex flex-wrap gap-1.5" aria-label="Linked elements">
          {result.multimodal_elements.map((element) => (
            <li key={element.id}>
              <Badge>
                {sentenceCase(element.kind)}
                {element.page_no != null && `, page ${element.page_no}`}
              </Badge>
            </li>
          ))}
        </ul>
      )}
      {extra.length > 0 && (
        <details className="text-xs text-ink-muted">
          <summary className="w-fit cursor-pointer hover:text-ink">
            Metadata, {pluralize(extra.length, "field")}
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
    </li>
  );
};

export const SearchResults = ({
  name,
  response
}: {
  name: string;
  response: QueryResponse;
}) => {
  return (
    <>
      <Timings response={response} />
      {response.results.length === 0 ? (
        <EmptyState title="No matches" icon="search">
          Nothing in this collection scored high enough. Try other words, a
          lower minimum score, or keyword mode.
        </EmptyState>
      ) : (
        <Card as="section" aria-labelledby="results-title">
          <CardHeader title="Results" id="results-title">
            <span className="text-xs font-normal text-ink-muted">
              {pluralize(response.total, "result")} for{" "}
              <span className="text-ink">“{response.query}”</span>
            </span>
          </CardHeader>
          <ol aria-label="Results">
            {response.results.map((result, index) => (
              <ResultRow
                key={result.id}
                name={name}
                query={response.query}
                rank={index + 1}
                result={result}
              />
            ))}
          </ol>
        </Card>
      )}
    </>
  );
};
