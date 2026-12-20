import { Chart } from "@/components/charts/chart";
import { formatValue } from "@/components/charts/format";
import { ChartGrid } from "@/components/charts/stat-tile";
import type { Usage } from "@/lib/api/types";
import { bucketPoints, spanOf } from "./days";

export const UsageCharts = ({ usage }: { usage: Usage }) => {
  const span = spanOf(usage.window_days);
  const queries = bucketPoints(
    usage.timeline,
    span,
    (d) => d.date,
    (d) => d.queries
  );
  const latency = bucketPoints(
    usage.timeline,
    span,
    (d) => d.date,
    (d) => (d.queries > 0 ? d.avg_latency_ms : null),
    null
  );
  return (
    <ChartGrid label="Query charts" count={2}>
      <Chart
        title="Queries"
        value={formatValue(usage.queries_total, "count")}
        kind="bars"
        unit="count"
        range={span.range}
        from={span.from}
        to={span.to}
        series={[{ key: "queries", label: "Queries", points: queries }]}
      />
      <Chart
        title="Average latency"
        value={
          usage.queries_total > 0
            ? formatValue(usage.avg_latency_ms, "ms")
            : "—"
        }
        kind="line"
        unit="ms"
        range={span.range}
        from={span.from}
        to={span.to}
        series={[
          { key: "latency", label: "Latency", points: latency, tone: "2" }
        ]}
      />
    </ChartGrid>
  );
};
