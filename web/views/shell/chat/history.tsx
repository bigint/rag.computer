import { useState } from "react";
import { Icon } from "@/components/icon";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { IconButton } from "@/components/ui/icon-button";
import { cx } from "@/lib/cx";
import { clock, sameDay, shortDate } from "@/lib/time";
import { type Conversation, useConversations } from "./conversations";

const rowLook =
  "flex w-full min-w-0 cursor-pointer flex-col items-start gap-0.5 rounded-lg border-0 bg-transparent px-2.5 py-2 text-start text-ink-muted hover:bg-raised hover:text-ink aria-[current=page]:bg-accent-soft aria-[current=page]:text-accent";

export const History = ({ busyId }: { busyId: string | null }) => {
  const conversations = useConversations((state) => state.conversations);
  const currentId = useConversations((state) => state.currentId);
  const open = useConversations((state) => state.open);
  const [doomed, setDoomed] = useState<Conversation | null>(null);
  const remove = useConversations((state) => state.remove);
  return (
    <nav
      aria-label="Chats"
      className="flex max-h-[calc(100svh-8rem)] max-w-64 min-w-0 flex-[1_1_200px] flex-col gap-1 max-md:max-h-56 max-md:max-w-none lg:sticky lg:top-17"
    >
      <button
        type="button"
        onClick={() => open(null)}
        aria-current={currentId === null ? "page" : undefined}
        className="flex w-full cursor-pointer items-center gap-3 rounded-lg border-0 bg-transparent px-2.5 py-2 text-sm text-ink-muted icons:size-4.5 hover:bg-raised hover:text-ink aria-[current=page]:bg-accent-soft aria-[current=page]:font-medium aria-[current=page]:text-accent"
      >
        <Icon name="plus" />
        New chat
      </button>
      {conversations.length > 0 && (
        <p className="mt-3 px-2.5 text-xs font-medium text-ink-muted">
          Recent, in this browser
        </p>
      )}
      <ul className="flex min-h-0 flex-col gap-0.5 overflow-y-auto">
        {conversations.map((conversation) => (
          <HistoryRow
            key={conversation.id}
            conversation={conversation}
            current={conversation.id === currentId}
            busy={conversation.id === busyId}
            onOpen={() => open(conversation.id)}
            onDelete={() => setDoomed(conversation)}
          />
        ))}
      </ul>
      <ConfirmDialog
        open={doomed !== null}
        onCancel={() => setDoomed(null)}
        title="Delete this chat?"
        detail={
          doomed
            ? `"${doomed.title}" is kept only in this browser, so it can't be brought back.`
            : undefined
        }
        confirmLabel="Delete chat"
        onConfirm={() => {
          if (doomed) remove(doomed.id);
        }}
      />
    </nav>
  );
};

const HistoryRow = ({
  conversation,
  current,
  busy,
  onOpen,
  onDelete
}: {
  conversation: Conversation;
  current: boolean;
  busy: boolean;
  onOpen: () => void;
  onDelete: () => void;
}) => {
  const rename = useConversations((state) => state.rename);
  const [editing, setEditing] = useState(false);
  if (editing) {
    return (
      <li className="px-1 py-1">
        <form
          onSubmit={(event) => {
            event.preventDefault();
            const title = String(
              new FormData(event.currentTarget).get("title") ?? ""
            ).trim();
            if (title !== "") rename(conversation.id, title);
            setEditing(false);
          }}
        >
          <label htmlFor={`rename-${conversation.id}`} className="sr-only">
            Chat name
          </label>
          <input
            id={`rename-${conversation.id}`}
            name="title"
            type="text"
            maxLength={120}
            defaultValue={conversation.title}
            // biome-ignore lint/a11y/noAutofocus: the field appears because the user asked to rename this chat
            autoFocus
            onFocus={(event) => event.currentTarget.select()}
            onBlur={(event) => event.currentTarget.form?.requestSubmit()}
            onKeyDown={(event) => {
              if (event.key === "Escape") {
                event.preventDefault();
                setEditing(false);
              }
            }}
          />
        </form>
      </li>
    );
  }
  return (
    <li className="group/row relative">
      <button
        type="button"
        onClick={onOpen}
        aria-current={current ? "page" : undefined}
        className={cx(rowLook, "pe-16")}
      >
        <span
          className={cx(
            "w-full truncate text-sm",
            current ? "font-medium" : "text-ink"
          )}
        >
          {conversation.title}
        </span>
        <span className="flex w-full items-center gap-1.5 text-xs text-ink-faint">
          {busy && (
            <Icon name="spinner" className="size-3 motion-safe:animate-spin" />
          )}
          <span className="truncate font-mono">{conversation.collection}</span>
          <span aria-hidden="true">·</span>
          <span className="shrink-0">
            {sameDay(conversation.updatedAt, Date.now())
              ? clock(conversation.updatedAt)
              : shortDate(conversation.updatedAt)}
          </span>
        </span>
      </button>
      <div className="absolute end-1 top-1.5 flex opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100">
        <IconButton
          icon="pencil"
          label="Rename chat"
          dense
          onClick={() => setEditing(true)}
        />
        <IconButton
          icon="trash"
          label="Delete chat"
          dense
          disabled={busy}
          onClick={onDelete}
        />
      </div>
    </li>
  );
};
