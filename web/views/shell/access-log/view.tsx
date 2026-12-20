import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { AccessDetail } from "@/components/logs-pages/access-detail";
import {
  ACCESS_KEYS,
  AccessFilters
} from "@/components/logs-pages/access-filters";
import { AccessSummary } from "@/components/logs-pages/access-summary";
import { AccessTable } from "@/components/logs-pages/access-table";
import { accessCsv, download } from "@/components/logs-pages/export";
import { useParams } from "@/components/logs-pages/filter-select";
import { EmptyPage, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Card, CardHeader } from "@/components/ui/card";
import {
  useWindow,
  WindowPicker,
  windowWords
} from "@/components/usage/window-picker";
import { logQueries } from "@/lib/api/queries-logs";
import type { AccessLogEntry } from "@/lib/api/types";
import { useCan } from "@/lib/role";
import { formatNumber } from "@/lib/text";

const ACCESS_WINDOWS = [1, 7, 30, 90] as const;

const AccessLog = () => {
  const [days, setDays] = useWindow(7, ACCESS_WINDOWS);
  const [filter, setFilter, clear] = useParams(ACCESS_KEYS);
  const [open, setOpen] = useState<AccessLogEntry | null>(null);
  const overview = useQuery(logQueries.accessOverview(days));
  const logs = useInfiniteQuery(logQueries.access(filter));
  const rows = logs.data?.pages.flatMap((page) => page.entries) ?? [];
  const total = logs.data?.pages[0]?.total ?? null;
  const filtered = ACCESS_KEYS.some((key) => filter[key] !== "");
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <PageHeader
        title="Access log"
        meta={
          <>
            <span>
              Queries, vector writes, evaluations and chat answers, by who made
              them.
            </span>
            <span>Figures cover {windowWords(days)}. Times are UTC.</span>
          </>
        }
      >
        <WindowPicker
          value={days}
          onChange={setDays}
          windows={ACCESS_WINDOWS}
        />
        <Button
          type="button"
          disabled={rows.length === 0}
          onClick={() =>
            download("access-log.csv", accessCsv(rows), "text/csv")
          }
          data-tooltip="Download the requests loaded below as CSV"
        >
          <Icon name="download" /> Export
        </Button>
      </PageHeader>
      {overview.data ? (
        <AccessSummary overview={overview.data} />
      ) : (
        <Pending queries={[overview]} />
      )}
      <Card as="section" aria-labelledby="h-requests" className="min-w-0">
        <CardHeader id="h-requests" title="Requests">
          <span className="text-xs font-normal text-ink-muted">
            {total === null
              ? ""
              : rows.length < total
                ? `Showing ${formatNumber(rows.length)} of ${formatNumber(total)}`
                : `${formatNumber(total)} ${total === 1 ? "request" : "requests"}`}
          </span>
        </CardHeader>
        <AccessFilters
          filter={filter}
          onChange={setFilter}
          onClear={filtered ? clear : undefined}
        />
        {logs.data ? (
          <AccessTable
            rows={rows}
            filtered={filtered}
            more={logs.hasNextPage}
            loadingMore={logs.isFetchingNextPage}
            onMore={() => void logs.fetchNextPage()}
            onOpen={setOpen}
          />
        ) : (
          <Pending queries={[logs]} />
        )}
      </Card>
      <AccessDetail entry={open} onClose={() => setOpen(null)} />
    </div>
  );
};

export const AccessLogView = () => {
  useCrumbs([{ label: "Access log" }]);
  const admin = useCan("admin");
  if (!admin) {
    return (
      <EmptyPage title="Admins only" icon="access_log" action={null}>
        Only an admin can read the access log.
      </EmptyPage>
    );
  }
  return <AccessLog />;
};
