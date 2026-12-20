import type { AuditLogEntry } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { actorOf, isFailure, sentenceOf } from "./audit-words";

export const AuditSentence = ({ entry }: { entry: AuditLogEntry }) => {
  const sentence = sentenceOf(entry);
  return (
    <span
      className={cx(
        "min-w-0",
        isFailure(entry.action) ? "text-bad" : "text-ink-muted"
      )}
    >
      <span className="font-medium text-ink">{actorOf(entry)}</span>{" "}
      {sentence.known ? (
        sentence.verb
      ) : (
        <span className="font-mono text-xs">{sentence.verb}</span>
      )}
      {sentence.target !== null && (
        <>
          <span className="font-medium text-ink wrap-anywhere">
            {sentence.target}
          </span>
          {sentence.rest}
        </>
      )}
    </span>
  );
};
