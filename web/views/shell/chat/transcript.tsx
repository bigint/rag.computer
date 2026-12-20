import { useLayoutEffect, useRef, useState } from "react";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { Appear } from "@/components/ui/reveal";
import type { Conversation } from "./conversations";
import { TurnRow } from "./turn";

const NEAR_BOTTOM = 24;

export const Transcript = ({
  conversation,
  busy,
  empty,
  onResend
}: {
  conversation: Conversation | null;
  busy: boolean;
  empty: React.ReactNode;
  onResend: (fromIndex: number, text: string) => void;
}) => {
  const scroller = useRef<HTMLDivElement>(null);
  const [follow, setFollow] = useState(true);
  const turns = conversation?.turns ?? [];
  const last = turns[turns.length - 1];
  const tail = `${conversation?.id}:${turns.length}:${last?.content.length}:${last?.sources.length}:${last?.status}`;

  useLayoutEffect(() => {
    const el = scroller.current;
    if (el && follow && tail) el.scrollTop = el.scrollHeight;
  }, [tail, follow]);

  useLayoutEffect(() => {
    if (conversation?.id !== undefined) setFollow(true);
  }, [conversation?.id]);

  const scrolled = () => {
    const el = scroller.current;
    if (!el) return;
    const atEnd =
      el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_BOTTOM;
    if (atEnd !== follow) setFollow(atEnd);
  };

  return (
    <div className="relative">
      <div
        ref={scroller}
        onScroll={scrolled}
        role="log"
        aria-label="Chat transcript"
        aria-live="polite"
        aria-busy={busy}
        // biome-ignore lint/a11y/noNoninteractiveTabindex: a scrolling transcript must take focus so the keyboard can scroll it
        tabIndex={0}
        className="h-[calc(100svh-19rem)] min-h-96 overflow-auto overscroll-contain rounded-card border border-line bg-surface py-1"
      >
        {turns.length === 0 ? (
          empty
        ) : (
          <div className="flex flex-col">
            {turns.map((turn, index) => {
              const question =
                turn.role === "assistant" ? turns[index - 1] : undefined;
              return (
                <TurnRow
                  key={turn.id}
                  turn={turn}
                  collection={conversation?.collection ?? ""}
                  busy={busy}
                  onEdit={
                    turn.role === "user"
                      ? (text) => onResend(index, text)
                      : undefined
                  }
                  onRetry={
                    question?.role === "user"
                      ? () => onResend(index - 1, question.content)
                      : undefined
                  }
                />
              );
            })}
          </div>
        )}
      </div>
      <Appear
        show={!follow && turns.length > 0}
        className="absolute inset-x-0 bottom-3 mx-auto w-fit rounded-md shadow-lg"
      >
        <Button
          type="button"
          size="small"
          onClick={() => {
            const el = scroller.current;
            if (el) el.scrollTop = el.scrollHeight;
            setFollow(true);
          }}
        >
          <Icon name="download" />
          Jump to latest
        </Button>
      </Appear>
    </div>
  );
};
