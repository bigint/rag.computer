import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { AuditRow } from "@/components/logs-pages/audit-row";
import { AUDIT_ACTIONS, RESOURCES } from "@/components/logs-pages/audit-words";
import { FilterSelect, useParams } from "@/components/logs-pages/filter-select";
import { Empty, EmptyPage, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { logQueries } from "@/lib/api/queries-logs";
import type { AuditLogEntry } from "@/lib/api/types";
import { useCan } from "@/lib/role";
import { formatNumber } from "@/lib/text";
import { dayKey, longDate, weekday } from "@/lib/time";

const KEYS = ["action", "resource", "actor"] as const;

const dayLabel = (key: string): string => {
  if (key === dayKey(new Date())) return "Today";
  if (key === dayKey(Date.now() - 86_400_000)) return "Yesterday";
  return `${weekday(key, "long")}, ${longDate(key)}`;
};

const byDay = (rows: AuditLogEntry[]): Array<[string, AuditLogEntry[]]> => {
  const days: Array<[string, AuditLogEntry[]]> = [];
  for (const row of rows) {
    const key = dayKey(row.created_at);
    const last = days.at(-1);
    if (last && last[0] === key) last[1].push(row);
    else days.push([key, [row]]);
  }
  return days;
};

const Day = ({ day, rows }: { day: string; rows: AuditLogEntry[] }) => {
  return (
    <section
      aria-labelledby={`audit-${day}`}
      className="border-line/60 not-first:border-t"
    >
      <h2
        id={`audit-${day}`}
        className="px-4 pt-4 pb-1.5 text-xs font-medium text-ink-muted"
      >
        {dayLabel(day)}
      </h2>
      <ol>
        {rows.map((row) => (
          <AuditRow key={row.id} entry={row} />
        ))}
      </ol>
    </section>
  );
};

const AuditLog = () => {
  const [filter, setFilter, clear] = useParams(KEYS);
  const actors = useQuery(logQueries.actors());
  const audit = useInfiniteQuery(logQueries.audit(filter));
  const rows = audit.data?.pages.flatMap((page) => page.entries) ?? [];
  const total = audit.data?.pages[0]?.total ?? null;
  const filtered = KEYS.some((key) => filter[key] !== "");
  return (
    <div className="flex flex-col gap-4">
      <AutoRefresh topics={["settings", "collections", "users", "keys"]} />
      <PageHeader
        title="Audit log"
        meta={
          <>
            <span>Every change by a person or an API key, newest first.</span>
            <span>Times are UTC.</span>
            {total !== null && <span>{formatNumber(total)} events</span>}
          </>
        }
      >
        <FilterSelect
          id="audit-action"
          label="Action"
          value={filter.action}
          onChange={(value) => setFilter("action", value)}
        >
          <option value="">Every action</option>
          {AUDIT_ACTIONS.map((action) => (
            <option key={action} value={action}>
              {action}
            </option>
          ))}
        </FilterSelect>
        <FilterSelect
          id="audit-resource"
          label="Resource"
          value={filter.resource}
          onChange={(value) => setFilter("resource", value)}
        >
          <option value="">Every resource</option>
          {RESOURCES.map(([value, label]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </FilterSelect>
        <FilterSelect
          id="audit-actor"
          label="Actor"
          value={filter.actor}
          onChange={(value) => setFilter("actor", value)}
        >
          <option value="">Every user</option>
          {actors.data?.users.map((user) => (
            <option key={user.id} value={user.id}>
              {user.display_name}
            </option>
          ))}
        </FilterSelect>
      </PageHeader>
      <Card as="section" aria-label="Events" className="min-w-0 overflow-clip">
        {!audit.data ? (
          <Pending queries={[audit]} />
        ) : rows.length === 0 ? (
          <div className="px-6 py-12">
            {filtered ? (
              <Empty
                title="Nothing matches these filters"
                icon="filter"
                action={
                  <Button type="button" size="small" onClick={clear}>
                    Clear filters
                  </Button>
                }
              >
                Try another action, resource or user.
              </Empty>
            ) : (
              <Empty title="No events yet" icon="audit">
                When someone creates a collection, uploads a document, changes a
                setting or a key, or signs in, it shows up here.
              </Empty>
            )}
          </div>
        ) : (
          byDay(rows).map(([day, items]) => (
            <Day key={day} day={day} rows={items} />
          ))
        )}
        {audit.hasNextPage && (
          <div className="flex justify-center border-t border-line/60 p-2.5">
            <Button
              type="button"
              size="small"
              variant="plain"
              disabled={audit.isFetchingNextPage}
              onClick={() => void audit.fetchNextPage()}
            >
              Load older events
            </Button>
          </div>
        )}
      </Card>
    </div>
  );
};

export const AuditView = () => {
  useCrumbs([{ label: "Audit log" }]);
  const admin = useCan("admin");
  if (!admin) {
    return (
      <EmptyPage title="Admins only" icon="audit" action={null}>
        Only an admin can read the audit log.
      </EmptyPage>
    );
  }
  return <AuditLog />;
};
