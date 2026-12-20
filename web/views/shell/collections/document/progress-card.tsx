import { Meter } from "@/components/charts/meter";
import { progressPercent, stepLabel } from "@/components/documents/status";
import { Icon } from "@/components/icon";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { ink } from "@/components/ui/tone";
import type { Document, JsonValue } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { formatNumber } from "@/lib/text";

const STAGES = ["Queued", "Parsing", "Chunking", "Embedding", "Ready"];

const STAGE_OF: Record<string, number> = {
  queued: 0,
  processing: 0,
  model_loaded: 0,
  retrying: 0,
  converting: 1,
  converted: 1,
  text_extracted: 1,
  chunked: 2,
  embedding: 3,
  complete: 4
};

const numberAt = (
  detail: { [key in string]: JsonValue },
  key: string
): number | null => {
  const value = detail[key];
  return typeof value === "number" && Number.isFinite(value) ? value : null;
};

const detailLine = (detail: { [key in string]: JsonValue }): string | null => {
  const batch = numberAt(detail, "batch");
  const batches = numberAt(detail, "total_batches");
  if (batch && batches) {
    return `Batch ${formatNumber(batch)} of ${formatNumber(batches)}, ${formatNumber(numberAt(detail, "inserted") ?? 0)} vectors stored.`;
  }
  const chars = numberAt(detail, "chars");
  if (chars) return `${formatNumber(chars)} characters extracted.`;
  const attempt = numberAt(detail, "attempt") ?? numberAt(detail, "attempts");
  const max = numberAt(detail, "max_attempts");
  if (attempt && max) return `Attempt ${attempt} of ${max}.`;
  if (attempt) return `Attempt ${attempt}.`;
  return null;
};

type StageState = "done" | "now" | "later" | "failed";

const stageLooks: Record<
  StageState,
  { icon: "check" | "spinner" | "bad" | "queued"; className: string }
> = {
  done: { icon: "check", className: ink.ok },
  now: { icon: "spinner", className: cx(ink.info, "motion-safe:animate-spin") },
  later: { icon: "queued", className: "text-ink-subtle" },
  failed: { icon: "bad", className: ink.bad }
};

export const ProgressCard = ({ document }: { document: Document }) => {
  const progress = document.progress;
  const failed = document.status === "failed";
  const ready = document.status === "ready";
  const known = STAGE_OF[progress.step];
  const current = ready || (failed && known === undefined) ? 4 : (known ?? 0);
  const stateOf = (index: number): StageState => {
    if (ready) return "done";
    if (failed && known === undefined) return index === 4 ? "failed" : "later";
    if (failed)
      return index === current ? "failed" : index < current ? "done" : "later";
    if (index < current) return "done";
    if (index === current)
      return document.status === "pending" ? "later" : "now";
    return "later";
  };
  const line = detailLine(progress.detail);
  return (
    <Card as="section" aria-labelledby="progress-title">
      <CardHeader title="Ingestion" id="progress-title">
        <span className="text-xs font-normal text-ink-muted">
          {stepLabel(progress.step)}, {progressPercent(progress)}%
        </span>
      </CardHeader>
      <CardBody>
        <ol
          className="grid grid-cols-[repeat(auto-fit,minmax(--spacing(22),1fr))] gap-2"
          aria-label="Ingestion steps"
        >
          {STAGES.map((stage, index) => {
            const state = stateOf(index);
            const look = stageLooks[state];
            return (
              <li
                key={stage}
                className="flex min-w-0 flex-col gap-1.5"
                aria-current={state === "now" ? "step" : undefined}
              >
                <span
                  className={cx(
                    "block h-1 rounded-full",
                    state === "done" && "bg-ok",
                    state === "now" && "bg-info",
                    state === "failed" && "bg-bad",
                    state === "later" && "bg-line-strong"
                  )}
                />
                <span className="flex min-w-0 items-center gap-1.5 text-xs">
                  <Icon name={look.icon} size={14} className={look.className} />
                  <span
                    className={cx(
                      "truncate",
                      state === "later"
                        ? "text-ink-muted"
                        : "font-medium text-ink"
                    )}
                  >
                    {failed && index === 4 && state === "failed"
                      ? stepLabel(progress.step)
                      : stage}
                  </span>
                </span>
              </li>
            );
          })}
        </ol>
        {!ready && !failed && (
          <Meter value={progress.progress} max={1} className="w-full" />
        )}
        <div className="flex flex-col gap-0.5">
          <p className={failed ? "text-bad" : "text-ink"}>{progress.message}</p>
          {line && <p className="text-xs text-ink-muted">{line}</p>}
        </div>
      </CardBody>
    </Card>
  );
};
