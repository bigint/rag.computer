import { Link } from "@/components/link";
import { AuditSentence } from "@/components/logs-pages/audit-sentence";
import { TimeAgo } from "@/components/page";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import type { AuditLogEntry } from "@/lib/api/types";

export const ActivityCard = ({ entries }: { entries: AuditLogEntry[] }) => {
  return (
    <Card as="section" aria-labelledby="h-activity" className="min-w-0">
      <CardHeader id="h-activity" title="Recent activity" />
      {entries.length === 0 ? (
        <p className="px-4 py-6 text-center text-ink-muted">
          Nothing has changed yet. Changes to collections, keys, users and
          settings show up here.
        </p>
      ) : (
        <ol>
          {entries.map((entry) => (
            <li
              key={entry.id}
              className="flex items-baseline gap-3 border-t border-line px-4 py-2 first:border-t-0"
            >
              <AuditSentence entry={entry} />
              <span className="ms-auto shrink-0 text-xs text-ink-faint">
                <TimeAgo time={entry.created_at} />
              </span>
            </li>
          ))}
        </ol>
      )}
      <CardFooter
        action={
          <Link
            href="/audit"
            className="text-xs font-medium text-ink hover:underline"
          >
            Open the audit log
          </Link>
        }
      />
    </Card>
  );
};
