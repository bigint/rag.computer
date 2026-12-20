import { Chart } from "@/components/charts/chart";
import { formatValue } from "@/components/charts/format";
import { Meter } from "@/components/charts/meter";
import { ChartGrid, StatGrid, StatTile } from "@/components/charts/stat-tile";
import { Card, CardHeader } from "@/components/ui/card";
import { EmptyRow, Table } from "@/components/ui/table";
import { bucketPoints, spanOf } from "@/components/usage/days";
import type { AccessLogOverview } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

const percent = (value: number): string => formatValue(value, "percent");

const ByAction = ({ overview }: { overview: AccessLogOverview }) => {
  const latency = new Map(
    overview.latency_by_action.map((b) => [b.label, b.avg_latency_ms])
  );
  const busiest = Math.max(1, ...overview.by_action.map((b) => b.count));
  return (
    <Card
      as="section"
      aria-labelledby="h-by-action"
      className="min-w-0 overflow-clip"
    >
      <CardHeader id="h-by-action" title="By action" />
      <Table>
        <thead>
          <tr>
            <th scope="col">Action</th>
            <th scope="col">Requests</th>
            <th scope="col" className="text-end">
              Avg latency
            </th>
          </tr>
        </thead>
        <tbody>
          {overview.by_action.length === 0 && (
            <EmptyRow columns={3}>No requests in this window.</EmptyRow>
          )}
          {overview.by_action.map((bucket) => {
            const took = latency.get(bucket.label) ?? bucket.avg_latency_ms;
            return (
              <tr key={bucket.label}>
                <th scope="row" className="font-mono text-xs">
                  {bucket.label}
                </th>
                <td>
                  <div className="flex items-center gap-2.5">
                    <Meter
                      value={bucket.count}
                      max={busiest}
                      className="w-24"
                    />
                    <span>{formatNumber(bucket.count)}</span>
                  </div>
                </td>
                <td className="text-end whitespace-nowrap">
                  {took == null ? "—" : formatValue(took, "ms")}
                </td>
              </tr>
            );
          })}
        </tbody>
      </Table>
    </Card>
  );
};

export const AccessSummary = ({
  overview
}: {
  overview: AccessLogOverview;
}) => {
  const span = spanOf(overview.window_days, overview.window_days <= 2);
  const dateOf = (p: { bucket: string }) => p.bucket;
  const ok = bucketPoints(
    overview.timeline,
    span,
    dateOf,
    (p) => p.events - p.errors
  );
  const errors = bucketPoints(overview.timeline, span, dateOf, (p) => p.errors);
  const latency = bucketPoints(
    overview.timeline,
    span,
    dateOf,
    (p) => (p.events > 0 ? p.avg_latency_ms : null),
    null
  );
  const any = overview.total_events > 0;
  return (
    <>
      <StatGrid label="Access figures">
        <StatTile
          label="Requests"
          value={formatNumber(overview.total_events)}
        />
        <StatTile
          label="Succeeded"
          value={any ? percent(overview.success_rate) : "—"}
        />
        <StatTile
          label="Failed"
          value={
            <span className={overview.error_rate > 0 ? "text-bad" : undefined}>
              {any ? percent(overview.error_rate) : "—"}
            </span>
          }
        />
        <StatTile
          label="Avg latency"
          value={any ? formatValue(overview.avg_latency_ms, "ms") : "—"}
        />
        <StatTile
          label="P95 latency"
          value={any ? formatValue(overview.p95_latency_ms, "ms") : "—"}
        />
        <StatTile
          label="People and keys"
          value={formatNumber(overview.unique_users)}
        />
      </StatGrid>
      <ChartGrid label="Access charts" count={3}>
        <Chart
          title="Requests"
          value={formatValue(overview.total_events, "count")}
          kind="bars"
          unit="count"
          range={span.range}
          from={span.from}
          to={span.to}
          series={[
            { key: "ok", label: "Succeeded", points: ok, tone: "1" },
            { key: "errors", label: "Failed", points: errors, tone: "bad" }
          ]}
        />
        <Chart
          title="Average latency"
          value={any ? formatValue(overview.avg_latency_ms, "ms") : "—"}
          kind="line"
          unit="ms"
          range={span.range}
          from={span.from}
          to={span.to}
          series={[
            { key: "latency", label: "Latency", points: latency, tone: "2" }
          ]}
        />
        <ByAction overview={overview} />
      </ChartGrid>
    </>
  );
};
