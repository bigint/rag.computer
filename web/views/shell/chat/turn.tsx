import { useCallback, useId, useRef, useState } from "react";
import { Answer } from "@/components/chat/answer";
import { Sources, type SourcesHandle } from "@/components/chat/sources";
import { textareaClass } from "@/components/chat/textarea";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { Modal } from "@/components/ui/modal";
import { clock } from "@/lib/time";
import { useCopy } from "@/lib/use-copy";
import type { Turn } from "./conversations";

const pill = "rounded-sm px-1.5 font-mono text-2xs font-medium";

export const TurnRow = ({
  turn,
  collection,
  busy,
  onEdit,
  onRetry
}: {
  turn: Turn;
  collection: string;
  busy: boolean;
  onEdit?: (text: string) => void;
  onRetry?: () => void;
}) => {
  return (
    <div className="group/turn flex gap-3 px-4 py-3">
      <time
        dateTime={turn.at}
        className="w-12 shrink-0 pt-px font-mono text-xs/5 text-ink-faint max-sm:hidden"
      >
        {clock(turn.at)}
      </time>
      {turn.role === "user" ? (
        <Question turn={turn} busy={busy} onEdit={onEdit} />
      ) : (
        <Reply
          turn={turn}
          collection={collection}
          busy={busy}
          onRetry={onRetry}
        />
      )}
    </div>
  );
};

const Question = ({
  turn,
  busy,
  onEdit
}: {
  turn: Turn;
  busy: boolean;
  onEdit?: (text: string) => void;
}) => {
  const [editing, setEditing] = useState(false);
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1">
      <div className="flex h-5 items-center gap-2">
        <span className={`${pill} bg-raised text-ink-muted`}>you</span>
        {onEdit && (
          <div className="ms-auto flex opacity-0 transition-opacity group-hover/turn:opacity-100 group-focus-within/turn:opacity-100">
            <IconButton
              icon="pencil"
              label="Edit and ask again"
              dense
              disabled={busy}
              onClick={() => setEditing(true)}
            />
          </div>
        )}
      </div>
      <p className="font-medium whitespace-pre-wrap text-ink wrap-anywhere">
        {turn.content}
      </p>
      {onEdit && (
        <EditModal
          open={editing}
          text={turn.content}
          onClose={() => setEditing(false)}
          onSave={onEdit}
        />
      )}
    </div>
  );
};

const Reply = ({
  turn,
  collection,
  busy,
  onRetry
}: {
  turn: Turn;
  collection: string;
  busy: boolean;
  onRetry?: () => void;
}) => {
  const sources = useRef<SourcesHandle>(null);
  const { copied, copy } = useCopy();
  const cite = useCallback((n: number) => sources.current?.show(n), []);
  const writing = turn.status === "streaming";
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-2">
      <div className="flex h-5 items-center gap-2">
        <span className={`${pill} bg-accent-soft text-accent`}>bigRAG</span>
        {writing && (
          <span className="inline-flex items-center gap-1 text-xs text-ink-muted">
            <Icon
              name="spinner"
              className="size-3.5 motion-safe:animate-spin"
            />
            {turn.content === "" ? "Searching and drafting…" : "Writing…"}
          </span>
        )}
        {turn.status === "stopped" && (
          <span className="text-xs text-ink-muted">Stopped.</span>
        )}
        {!writing && (
          <div className="ms-auto flex opacity-0 transition-opacity group-hover/turn:opacity-100 group-focus-within/turn:opacity-100">
            {turn.content && (
              <IconButton
                icon={copied ? "copied" : "copy"}
                label={copied ? "Copied" : "Copy answer"}
                dense
                onClick={() => void copy(turn.content)}
              />
            )}
            {onRetry && (
              <IconButton
                icon="retry"
                label="Ask again"
                dense
                disabled={busy}
                onClick={onRetry}
              />
            )}
          </div>
        )}
      </div>
      {turn.content && (
        <Answer
          content={turn.content}
          sourceCount={turn.sources.length}
          onCite={cite}
        />
      )}
      {turn.status === "error" && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-md border border-bad-line bg-bad-soft px-3 py-2 text-sm text-bad"
        >
          <Icon name="bad" className="mt-0.5 size-4" />
          <span className="min-w-0 wrap-anywhere">
            {turn.error ?? "Chat request failed."}
          </span>
        </div>
      )}
      <Sources
        ref={sources}
        collection={collection}
        sources={turn.sources}
        timings={turn.timings}
      />
    </div>
  );
};

const EditModal = ({
  open,
  text,
  onClose,
  onSave
}: {
  open: boolean;
  text: string;
  onClose: () => void;
  onSave: (text: string) => void;
}) => {
  const id = useId();
  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Edit and ask again"
      description="The answers after this question are replaced."
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          const value = String(
            new FormData(event.currentTarget).get("question") ?? ""
          ).trim();
          if (value === "") return;
          onClose();
          onSave(value);
        }}
      >
        <label htmlFor={id} className="sr-only">
          Question
        </label>
        <textarea
          id={id}
          name="question"
          rows={5}
          defaultValue={text}
          className={textareaClass}
          data-autofocus=""
        />
        <div className="flex flex-wrap justify-end gap-2">
          <Button type="button" variant="plain" size="small" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" variant="primary" size="small">
            Ask again
          </Button>
        </div>
      </form>
    </Modal>
  );
};
