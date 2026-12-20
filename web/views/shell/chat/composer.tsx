import { useRef, useState } from "react";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import type { Collection } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

const MAX_HEIGHT = 200;

export const Composer = ({
  collections,
  collection,
  locked,
  busy,
  note,
  onCollection,
  onSend,
  onStop
}: {
  collections: Collection[];
  collection: string;
  locked: boolean;
  busy: boolean;
  note: React.ReactNode;
  onCollection: (name: string) => void;
  onSend: (text: string) => void;
  onStop: () => void;
}) => {
  const [text, setText] = useState("");
  const box = useRef<HTMLTextAreaElement>(null);
  const ready = text.trim() !== "" && collection !== "" && !busy;

  const grow = (el: HTMLTextAreaElement) => {
    el.style.setProperty("height", "auto");
    el.style.setProperty(
      "height",
      `${Math.min(el.scrollHeight, MAX_HEIGHT)}px`
    );
  };

  const send = () => {
    if (!ready) return;
    onSend(text.trim());
    setText("");
    if (box.current) {
      box.current.style.removeProperty("height");
    }
  };

  return (
    <form
      className="rounded-card border border-line bg-canvas focus-within:border-accent focus-within:ring-4 focus-within:ring-accent-soft"
      onSubmit={(event) => {
        event.preventDefault();
        send();
      }}
    >
      <label htmlFor="chat-message" className="sr-only">
        Message
      </label>
      <textarea
        id="chat-message"
        ref={box}
        rows={2}
        value={text}
        placeholder={
          collection
            ? `Ask ${collection} a question…`
            : "Choose a collection first."
        }
        className="block max-h-50 w-full resize-none rounded-t-card border-0 bg-transparent px-3.5 pt-3 pb-1 text-sm outline-none placeholder:text-ink-faint focus-visible:outline-none"
        onChange={(event) => {
          setText(event.currentTarget.value);
          grow(event.currentTarget);
        }}
        onKeyDown={(event) => {
          if (
            event.key !== "Enter" ||
            event.shiftKey ||
            event.nativeEvent.isComposing
          )
            return;
          event.preventDefault();
          send();
        }}
      />
      <div
        className="flex flex-wrap items-center gap-2 px-2.5 pt-1 pb-2.5"
        data-dense=""
      >
        <label htmlFor="chat-collection" className="sr-only">
          Collection
        </label>
        <select
          id="chat-collection"
          value={collection}
          disabled={locked || busy}
          data-tooltip={
            locked
              ? "A chat keeps its collection. Start a new chat to ask another."
              : undefined
          }
          onChange={(event) => onCollection(event.currentTarget.value)}
        >
          {collection === "" && <option value="">Choose a collection</option>}
          {collections.map((item) => (
            <option key={item.id} value={item.name}>
              {item.name} · {formatNumber(item.document_count)}{" "}
              {item.document_count === 1 ? "document" : "documents"}
            </option>
          ))}
        </select>
        <div className="min-w-0 flex-1 truncate text-xs text-ink-muted">
          {note}
        </div>
        {busy ? (
          <Button type="button" size="small" onClick={onStop}>
            <Icon name="pause" />
            Stop
          </Button>
        ) : (
          <Button
            type="submit"
            size="small"
            variant="primary"
            disabled={!ready}
          >
            <Icon name="send" />
            Send
          </Button>
        )}
      </div>
    </form>
  );
};
