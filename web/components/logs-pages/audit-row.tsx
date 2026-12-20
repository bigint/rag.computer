import { useId, useState } from "react";
import { IconButton } from "@/components/ui/icon-button";
import type { AuditLogEntry } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { clock, longTime } from "@/lib/time";
import { AuditSentence } from "./audit-sentence";
import { MetadataFacts } from "./metadata-facts";

export const AuditRow = ({ entry }: { entry: AuditLogEntry }) => {
  const [open, setOpen] = useState(false);
  const detailsId = useId();
  return (
    <li className="border-t border-line/60 hover:bg-surface">
      <div className="grid grid-cols-[3rem_minmax(0,1fr)_auto] items-baseline gap-x-4 gap-y-0.5 px-4 py-2 sm:grid-cols-[3rem_minmax(0,1fr)_minmax(0,12rem)_auto]">
        <time
          dateTime={entry.created_at}
          data-tooltip={longTime(entry.created_at)}
          className="font-mono text-xs text-ink-faint"
        >
          {clock(entry.created_at)}
        </time>
        <AuditSentence entry={entry} />
        <span className="hidden truncate text-end font-mono text-xs text-ink-faint sm:block">
          {entry.action}
        </span>
        <IconButton
          icon="chevron"
          label={open ? "Hide details" : "Show details"}
          dense
          aria-expanded={open}
          aria-controls={detailsId}
          className={cx(
            "self-center motion-safe:transition-transform",
            open && "rotate-180"
          )}
          onClick={() => setOpen(!open)}
        />
      </div>
      {open && (
        <div id={detailsId} className="px-4 pb-3 sm:ps-20">
          <MetadataFacts
            facts={[
              ["action", entry.action],
              ["resource", entry.resource_type],
              ["resource_id", entry.resource_id],
              ["actor_id", entry.actor_id],
              ["api_key_id", entry.api_key_id],
              ["ip", entry.ip],
              ["user_agent", entry.user_agent],
              ["time", longTime(entry.created_at)]
            ]}
            metadata={entry.metadata}
          />
        </div>
      )}
    </li>
  );
};
