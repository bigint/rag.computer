import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { textareaClass } from "@/components/evaluations/textarea";
import { FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { EmptyPage, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button, ButtonLink } from "@/components/ui/button";
import { Card, CardBody, CardFooter, CardHeader } from "@/components/ui/card";
import { Field, Fields } from "@/components/ui/field";
import { problemsOf, useAction } from "@/lib/api/action";
import { collectionChoices } from "@/lib/api/queries-chat";
import type {
  EvaluationRequest,
  EvaluationResponse,
  JsonValue,
  SearchMode
} from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { caseErrors, casesOf } from "./cases";
import { CasesEditor } from "./cases-editor";
import { runEvaluation } from "./changes";
import { useDraft } from "./draft";
import { PasteModal } from "./paste-modal";
import { Results } from "./results";

const modes: SearchMode[] = ["semantic", "keyword", "hybrid"];

const knownFields = ["collection", "top_k", "search_mode", "filters", "cases"];

type Filters = { [key: string]: JsonValue };

const filtersOf = (text: string): Filters | undefined | Error => {
  if (text.trim() === "") return undefined;
  try {
    const parsed: unknown = JSON.parse(text);
    if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed))
      return new Error("Filters must be a JSON object.");
    return parsed as Filters;
  } catch {
    return new Error("Filters aren't valid JSON.");
  }
};

export const EvaluationsView = () => {
  useCrumbs([{ label: "Evaluations" }]);
  const collections = useQuery(collectionChoices());
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["collections"]} />
      <PageHeader
        title="Evaluations"
        meta={
          <span>
            Measure recall, MRR and nDCG against queries whose right answers you
            know, before changing chunking or embeddings.
          </span>
        }
      />
      {collections.data ? (
        collections.data.collections.length === 0 ? (
          <EmptyPage
            title="No collections to evaluate"
            icon="evaluations"
            action={
              <ButtonLink href="/collections" variant="primary" size="small">
                Go to collections
              </ButtonLink>
            }
          >
            Create a collection and add documents, then come back to measure its
            retrieval.
          </EmptyPage>
        ) : (
          <Runner names={collections.data.collections.map((c) => c.name)} />
        )
      ) : (
        <Pending queries={[collections]} />
      )}
    </div>
  );
};

const Runner = ({ names }: { names: string[] }) => {
  const draft = useDraft();
  const [pasting, setPasting] = useState(false);
  const [filtersProblem, setFiltersProblem] = useState<string | null>(null);
  const [result, setResult] = useState<{
    response: EvaluationResponse;
    topK: number;
  } | null>(null);
  const run = useAction({
    run: runEvaluation,
    done: (response) => ({
      notice: `Evaluated ${pluralize(response.total_cases, "case")}.`
    })
  });

  const { collection, edit } = draft;
  useEffect(() => {
    if (!names.includes(collection)) edit({ collection: names[0] ?? "" });
  }, [names, collection, edit]);

  const state = problemsOf(run.error);
  const problems = caseErrors(state.errors, draft.rows);
  const cases = casesOf(draft.rows);

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const filters = filtersOf(draft.filters);
    if (filters instanceof Error) {
      setFiltersProblem(filters.message);
      return;
    }
    setFiltersProblem(null);
    const topK = Number(draft.topK) || 10;
    const request: EvaluationRequest = {
      collection: draft.collection,
      cases,
      top_k: topK,
      search_mode: draft.mode,
      filters
    };
    run.mutate(request, {
      onSuccess: (response) => setResult({ response, topK })
    });
  };

  return (
    <>
      <Card as="section" aria-labelledby="h-run" className="min-w-0">
        <CardHeader id="h-run" title="Run an evaluation" />
        <form onSubmit={submit} noValidate>
          <CardBody>
            <FormProblems
              error={run.error}
              fields={[
                ...knownFields,
                ...Object.keys(state.errors ?? {}).filter((name) =>
                  name.startsWith("cases.")
                )
              ]}
            />
            <Fields layout="columns">
              <Field label="Collection" name="collection" errors={state.errors}>
                <select
                  id="collection"
                  name="collection"
                  value={draft.collection}
                  onChange={(e) => edit({ collection: e.currentTarget.value })}
                >
                  {names.map((name) => (
                    <option key={name} value={name}>
                      {name}
                    </option>
                  ))}
                </select>
              </Field>
              <Field
                label="Top K"
                name="top_k"
                errors={state.errors}
                hint="Results per query, 1 to 100."
              >
                <input
                  id="top_k"
                  name="top_k"
                  type="number"
                  min={1}
                  max={100}
                  className="max-w-32 font-mono"
                  value={draft.topK}
                  onChange={(e) => edit({ topK: e.currentTarget.value })}
                />
              </Field>
              <Field
                label="Search mode"
                name="search_mode"
                errors={state.errors}
              >
                <select
                  id="search_mode"
                  name="search_mode"
                  value={draft.mode}
                  onChange={(e) =>
                    edit({ mode: e.currentTarget.value as SearchMode })
                  }
                >
                  {modes.map((mode) => (
                    <option key={mode} value={mode}>
                      {mode.charAt(0).toUpperCase() + mode.slice(1)}
                    </option>
                  ))}
                </select>
              </Field>
            </Fields>
            <Field
              label="Filters"
              name="filters"
              errors={
                filtersProblem ? { filters: [filtersProblem] } : state.errors
              }
              hint='Optional metadata filters as JSON, applied to every case, e.g. {"lang": "en"}.'
            >
              <textarea
                id="filters"
                name="filters"
                rows={2}
                spellCheck={false}
                className={textareaClass}
                placeholder="{}"
                value={draft.filters}
                onChange={(e) => edit({ filters: e.currentTarget.value })}
              />
            </Field>
            <CasesEditor problems={problems} onPaste={() => setPasting(true)} />
          </CardBody>
          <CardFooter
            action={
              <Button
                type="submit"
                variant="primary"
                size="small"
                disabled={
                  run.isPending || cases.length === 0 || !draft.collection
                }
              >
                {run.isPending ? (
                  <Icon name="spinner" className="motion-safe:animate-spin" />
                ) : (
                  <Icon name="play" />
                )}
                {run.isPending ? "Running…" : "Run evaluation"}
              </Button>
            }
          >
            {pluralize(cases.length, "case")} to run, at most 500. Relevant ids
            are document ids, found on each document's page.
          </CardFooter>
        </form>
      </Card>
      {result && <Results result={result.response} topK={result.topK} />}
      <PasteModal
        open={pasting}
        onClose={() => setPasting(false)}
        onCases={(rows) => edit({ rows })}
      />
    </>
  );
};
