import { useQuery } from "@tanstack/react-query";
import { Icon } from "@/components/icon";
import { Empty } from "@/components/page";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/api/action";
import { chatQueries } from "@/lib/api/queries-chat";
import { suggestQuestions } from "./changes";

export const Starters = ({
  collection,
  model,
  busy,
  onAsk
}: {
  collection: string;
  model: string | null;
  busy: boolean;
  onAsk: (question: string) => void;
}) => {
  const suggestions = useQuery(chatQueries.suggestions(collection));
  const suggest = useAction({
    run: () => suggestQuestions(collection, model),
    done: (answer) => ({
      notice:
        answer.questions.length > 0
          ? "New questions are ready."
          : "No questions came back. Add documents and try again."
    }),
    alert: true
  });
  const questions = suggestions.data?.questions ?? [];
  return (
    <div className="flex flex-col items-center gap-6 px-4 py-10">
      <Empty title="Ask your collection." icon="chat">
        {collection ? (
          <>
            Answers come from{" "}
            <span className="font-mono text-ink">{collection}</span>, with the
            sources they cite.
          </>
        ) : (
          "Choose a collection below to start."
        )}
      </Empty>
      {collection && (
        <div className="w-full max-w-xl overflow-hidden rounded-card border border-line bg-canvas">
          <div className="flex items-center justify-between gap-2 border-b border-line px-4 py-2.5">
            <h2 className="text-sm font-semibold">Suggested questions</h2>
            <Button
              type="button"
              size="small"
              variant={questions.length > 0 ? "plain" : "default"}
              disabled={suggest.isPending}
              onClick={() => suggest.mutate()}
            >
              <Icon
                name={suggest.isPending ? "spinner" : "suggest"}
                className={
                  suggest.isPending ? "motion-safe:animate-spin" : undefined
                }
              />
              {questions.length > 0 ? "New questions" : "Suggest questions"}
            </Button>
          </div>
          {questions.length > 0 ? (
            <ul>
              {questions.map((question) => (
                <li key={question} className="border-line not-first:border-t">
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => onAsk(question)}
                    className="group flex w-full cursor-pointer items-center gap-3 px-4 py-2.5 text-start text-sm text-ink hover:bg-surface disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    <span className="min-w-0 flex-1">{question}</span>
                    <Icon
                      name="send"
                      className="size-3.5 text-ink-subtle group-hover:text-ink-muted"
                    />
                  </button>
                </li>
              ))}
            </ul>
          ) : (
            <p className="px-4 py-3 text-xs text-ink-muted">
              {suggestions.isPending
                ? "Loading…"
                : "bigRAG can read this collection's documents and suggest five questions to start with."}
            </p>
          )}
        </div>
      )}
    </div>
  );
};
