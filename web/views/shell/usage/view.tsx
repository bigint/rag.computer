import { useQuery } from "@tanstack/react-query";
import { AutoRefresh } from "@/components/auto-refresh";
import { formatValue } from "@/components/charts/format";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { useCrumbs } from "@/components/crumbs";
import { PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import {
  CollectionsUsage,
  formatCost
} from "@/components/usage/collections-table";
import { UsageCharts } from "@/components/usage/usage-charts";
import {
  useWindow,
  WindowPicker,
  windowWords
} from "@/components/usage/window-picker";
import { usageQueries } from "@/lib/api/queries-usage";
import { formatNumber } from "@/lib/text";

export const UsageView = () => {
  useCrumbs([{ label: "Usage" }]);
  const [days, setDays] = useWindow(30);
  const read = useQuery(usageQueries.usage(days));
  const usage = read.data;
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["collections"]} />
      <PageHeader
        title="Usage"
        meta={
          <span>
            Queries, indexed data and estimated embedding spend over{" "}
            {windowWords(days)}. Times are UTC.
          </span>
        }
      >
        <WindowPicker value={days} onChange={setDays} />
      </PageHeader>
      {!usage ? (
        <Pending queries={[read]} />
      ) : (
        <>
          <StatGrid label="Usage figures">
            <StatTile
              label="Queries"
              value={formatNumber(usage.queries_total)}
            />
            <StatTile
              label="Queries a day"
              value={formatValue(usage.queries_per_day_avg, "count")}
            />
            <StatTile
              label="Avg latency"
              value={
                usage.queries_total > 0
                  ? formatValue(usage.avg_latency_ms, "ms")
                  : "—"
              }
            />
            <StatTile
              label="Storage"
              value={formatValue(usage.storage_bytes_total, "bytes")}
            />
            <StatTile
              label="Embedding tokens"
              value={formatValue(usage.embedding_tokens_total, "count")}
            />
            <StatTile
              label="Cost estimate"
              value={formatCost(usage.embedding_cost_usd_estimate)}
            />
          </StatGrid>
          <UsageCharts usage={usage} />
          <CollectionsUsage
            rows={usage.by_collection}
            words={windowWords(days)}
          />
        </>
      )}
    </div>
  );
};
