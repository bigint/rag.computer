import { toast } from "sonner";
import { ConfirmButton } from "@/components/confirm-button";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/api/action";
import type { DocumentBatchError } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { deleteDocuments, reprocessDocuments } from "./changes";

const BATCH = 100;

const inBatches = async <T,>(
  ids: string[],
  run: (part: string[]) => Promise<T>
): Promise<T[]> => {
  const answers: T[] = [];
  for (let start = 0; start < ids.length; start += BATCH) {
    answers.push(await run(ids.slice(start, start + BATCH)));
  }
  return answers;
};

type Answer = { errors: DocumentBatchError[] };

const report = (
  answers: Answer[],
  succeeded: number,
  done: string,
  verb: string
): { notice?: string } => {
  const errors = answers.flatMap((a) => a.errors);
  if (errors.length === 0) return { notice: done };
  const first = errors[0]?.error ?? "";
  toast.error(
    `${pluralize(errors.length, "document")} couldn't be ${verb}. ${first}`.trim()
  );
  return succeeded > 0 ? { notice: done } : {};
};

export const BatchActions = ({
  name,
  ids,
  onDone
}: {
  name: string;
  ids: string[];
  onDone: () => void;
}) => {
  const reprocess = useAction({
    run: () => inBatches(ids, (part) => reprocessDocuments(name, part)),
    done: (answers) => {
      onDone();
      const queued = answers.reduce((n, a) => n + a.queued, 0);
      return report(
        answers,
        queued,
        `Queued ${pluralize(queued, "document")} for reprocessing.`,
        "queued"
      );
    },
    alert: true
  });
  const remove = useAction({
    run: () => inBatches(ids, (part) => deleteDocuments(name, part)),
    done: (answers) => {
      onDone();
      const deleted = answers.reduce((n, a) => n + a.deleted, 0);
      return report(
        answers,
        deleted,
        `Deleted ${pluralize(deleted, "document")}.`,
        "deleted"
      );
    },
    alert: true
  });
  const busy = reprocess.isPending || remove.isPending;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-sm font-medium" role="status">
        {pluralize(ids.length, "document")} selected
      </span>
      <ConfirmButton
        size="small"
        disabled={busy}
        message={`Reprocess ${pluralize(ids.length, "document")}?`}
        detail="Their chunks are dropped and rebuilt from the stored files with the collection's current settings."
        confirmLabel="Reprocess"
        onConfirm={() => reprocess.mutate()}
      >
        <Icon name="retry" />
        Reprocess
      </ConfirmButton>
      <ConfirmButton
        size="small"
        variant="danger"
        disabled={busy}
        message={`Delete ${pluralize(ids.length, "document")}?`}
        detail="The files, their chunks and their vectors are removed. This can't be undone."
        confirmLabel="Delete"
        onConfirm={() => remove.mutate()}
      >
        <Icon name="trash" />
        Delete
      </ConfirmButton>
      <Button type="button" size="small" variant="plain" onClick={onDone}>
        Clear selection
      </Button>
    </div>
  );
};
