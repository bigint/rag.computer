import { useMutation } from "@tanstack/react-query";
import { useId, useState } from "react";
import { JsonField, parseJsonObject } from "@/components/documents/json-field";
import { FieldErrors, FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { Card, CardBody, CardFooter, CardHeader } from "@/components/ui/card";
import { Field, Hint } from "@/components/ui/field";
import { Segmented, segment } from "@/components/ui/segmented";
import { Toggle } from "@/components/ui/toggle";
import { problemsOf } from "@/lib/api/action";
import { post } from "@/lib/api/client";
import type {
  Collection,
  QueryRequest,
  QueryResponse,
  SearchMode
} from "@/lib/api/types";
import { useCollection } from "../name/frame";
import { SearchResults } from "./results";

const MODES: { value: SearchMode; label: string; hint: string }[] = [
  {
    value: "semantic",
    label: "Semantic",
    hint: "Matches meaning through the embedding model."
  },
  {
    value: "keyword",
    label: "Keyword",
    hint: "Matches words with Postgres full-text search."
  },
  {
    value: "hybrid",
    label: "Hybrid",
    hint: "Runs both and merges the rankings."
  }
];

const runQuery = (name: string, request: QueryRequest) =>
  post<QueryResponse>(
    `/v1/collections/${encodeURIComponent(name)}/query`,
    request
  );

const Switch = ({
  label,
  hint,
  on,
  disabled,
  onChange
}: {
  label: string;
  hint: string;
  on: boolean;
  disabled?: boolean;
  onChange: (on: boolean) => void;
}) => {
  return (
    <div className="flex items-start gap-2.5">
      <Toggle on={on} label={label} disabled={disabled} onChange={onChange} />
      <div className="flex flex-col">
        <span className="text-sm font-medium">{label}</span>
        <Hint>{hint}</Hint>
      </div>
    </div>
  );
};

const Playground = ({ collection }: { collection: Collection }) => {
  const [query, setQuery] = useState("");
  const [mode, setMode] = useState<SearchMode>(collection.default_search_mode);
  const [topK, setTopK] = useState(String(collection.default_top_k || 10));
  const [minScore, setMinScore] = useState(
    collection.default_min_score == null
      ? ""
      : String(collection.default_min_score)
  );
  const [rerank, setRerank] = useState(collection.reranking_enabled);
  const [multimodal, setMultimodal] = useState(collection.multimodal_enabled);
  const [skipCache, setSkipCache] = useState(false);
  const [filters, setFilters] = useState("");
  const filtersId = useId();
  const parsedFilters = parseJsonObject(filters);
  const search = useMutation({
    mutationFn: (request: QueryRequest) => runQuery(collection.name, request)
  });
  const errors = problemsOf(search.error).errors;

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!query.trim() || !parsedFilters.ok) return;
    const score = minScore.trim() === "" ? undefined : Number(minScore);
    search.mutate({
      query: query.trim(),
      search_mode: mode,
      top_k: Number(topK) || undefined,
      min_score: Number.isFinite(score) ? score : undefined,
      rerank,
      multimodal: collection.multimodal_enabled ? multimodal : undefined,
      skip_cache: skipCache || undefined,
      filters: parsedFilters.value
    });
  };

  const modeHint = MODES.find((m) => m.value === mode)?.hint;

  return (
    <>
      <Card as="section" aria-labelledby="playground-title">
        <CardHeader title="Search playground" id="playground-title">
          <span className="text-xs font-normal text-ink-muted">
            Runs a real query against this collection, as an API client would.
          </span>
        </CardHeader>
        <form onSubmit={submit} noValidate>
          <CardBody>
            <FormProblems
              title="The search didn't run"
              error={search.error}
              fields={["query", "top_k", "search_mode"]}
            />
            <div className="flex flex-col gap-1">
              <label htmlFor="query" className="sr-only">
                Query
              </label>
              <div className="flex flex-wrap items-center gap-2">
                <input
                  type="search"
                  id="query"
                  className="max-w-none min-w-0 flex-1 basis-72"
                  value={query}
                  maxLength={16000}
                  placeholder="Ask something the documents answer"
                  autoComplete="off"
                  onChange={(e) => setQuery(e.currentTarget.value)}
                  aria-describedby="query-error"
                />
                <Button
                  type="submit"
                  variant="primary"
                  disabled={
                    search.isPending || !query.trim() || !parsedFilters.ok
                  }
                >
                  <Icon name="search" />
                  {search.isPending ? "Searching…" : "Search"}
                </Button>
              </div>
              <FieldErrors errors={errors} name="query" id="query-error" />
            </div>
            <div className="flex flex-wrap items-end gap-x-6 gap-y-4">
              <div className="flex flex-col gap-1">
                <span className="text-xs font-medium text-ink-muted">Mode</span>
                <Segmented role="group" aria-label="Search mode">
                  {MODES.map((m) => (
                    <button
                      key={m.value}
                      type="button"
                      className={segment}
                      aria-pressed={mode === m.value}
                      onClick={() => setMode(m.value)}
                    >
                      {m.label}
                    </button>
                  ))}
                </Segmented>
              </div>
              <Field label="Top K" name="top_k" errors={errors}>
                <input
                  type="number"
                  id="top_k"
                  min={1}
                  max={200}
                  className="w-24"
                  value={topK}
                  onChange={(e) => setTopK(e.currentTarget.value)}
                />
              </Field>
              <Field label="Minimum score" name="min_score" errors={errors}>
                <input
                  type="number"
                  id="min_score"
                  min={0}
                  max={1}
                  step={0.01}
                  className="w-28"
                  placeholder="None"
                  value={minScore}
                  onChange={(e) => setMinScore(e.currentTarget.value)}
                />
              </Field>
            </div>
            {modeHint && <Hint>{modeHint}</Hint>}
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <Switch
                label="Rerank"
                hint={
                  collection.reranking_enabled
                    ? `Reorders hits with ${collection.reranking_model}.`
                    : "Reranking isn't set up for this collection."
                }
                on={rerank}
                disabled={!collection.reranking_enabled}
                onChange={setRerank}
              />
              <Switch
                label="Multimodal"
                hint={
                  collection.multimodal_enabled
                    ? "Attaches tables and pictures linked to each hit."
                    : "Multimodal parsing is off for this collection."
                }
                on={multimodal}
                disabled={!collection.multimodal_enabled}
                onChange={setMultimodal}
              />
              <Switch
                label="Skip cache"
                hint="Runs the query fresh even when a cached answer exists."
                on={skipCache}
                onChange={setSkipCache}
              />
            </div>
            <details className="text-sm">
              <summary className="cursor-pointer text-xs font-medium text-ink-muted hover:text-ink">
                Metadata filters
                {parsedFilters.ok && parsedFilters.value && (
                  <span className="ms-1.5 font-normal">(on)</span>
                )}
              </summary>
              <div className="mt-2 max-w-160">
                <JsonField
                  id={filtersId}
                  label="Filters JSON"
                  hint="Only chunks whose metadata matches are searched. Operators such as $eq, $ne, $in, $gte and $regex work too."
                  placeholder={
                    '{\n  "source": "handbook",\n  "year": { "$gte": 2025 }\n}'
                  }
                  value={filters}
                  onChange={setFilters}
                />
              </div>
            </details>
          </CardBody>
          <CardFooter>
            Defaults come from the collection: {collection.default_top_k}{" "}
            results, {collection.default_search_mode} mode
            {collection.default_min_score != null &&
              `, minimum score ${collection.default_min_score}`}
            .
          </CardFooter>
        </form>
      </Card>
      {search.data && (
        <SearchResults name={collection.name} response={search.data} />
      )}
    </>
  );
};

export const CollectionSearchView = () => {
  const collection = useCollection();
  return <Playground key={collection.id} collection={collection} />;
};
