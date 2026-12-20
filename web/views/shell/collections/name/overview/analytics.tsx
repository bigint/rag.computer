import { useState } from "react";
import { formatMs } from "@/components/charts/format";
import { Meter } from "@/components/charts/meter";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Segmented, segment } from "@/components/ui/segmented";
import { EmptyRow, Table } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import type { Analytics, PeriodStats } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

const PERIODS = [
  ["24h", "24 hours"],
  ["7d", "7 days"],
  ["30d", "30 days"]
] as const;

type Period = (typeof PERIODS)[number][0];

const periodOf = (analytics: Analytics, period: Period): PeriodStats =>
  period === "24h"
    ? analytics.period_24h
    : period === "7d"
      ? analytics.period_7d
      : analytics.period_30d;

export const AnalyticsCard = ({ analytics }: { analytics: Analytics }) => {
  const [period, setPeriod] = useState<Period>("7d");
  const figures = periodOf(analytics, period);
  const asked = figures.query_count > 0;
  const top = analytics.top_queries;
  const most = Math.max(1, ...top.map((q) => q.count));
  return (
    <Card as="section" aria-labelledby="h-analytics">
      <CardHeader id="h-analytics" title="Queries">
        <Segmented>
          {PERIODS.map(([id, label]) => (
            <button
              key={id}
              type="button"
              className={segment}
              aria-pressed={period === id}
              aria-label={label}
              onClick={() => setPeriod(id)}
            >
              {id}
            </button>
          ))}
        </Segmented>
      </CardHeader>
      <CardBody>
        <StatGrid label="Query figures">
          <StatTile label="Queries" value={formatNumber(figures.query_count)} />
          <StatTile
            label="Average latency"
            value={asked ? formatMs(figures.avg_latency_ms) : "—"}
          />
          <StatTile
            label="Average score"
            value={asked ? figures.avg_score.toFixed(3) : "—"}
          />
          <StatTile
            label="Average results"
            value={asked ? figures.avg_result_count.toFixed(1) : "—"}
          />
        </StatGrid>
      </CardBody>
      <div className="relative overflow-x-auto border-t border-line">
        <Table>
          <thead>
            <tr>
              <th scope="col">Top queries, 7 days</th>
              <th scope="col" className="w-48">
                <span className="sr-only">Share</span>
              </th>
              <th scope="col" className="text-end">
                Times
              </th>
            </tr>
          </thead>
          <tbody>
            {top.map((q) => (
              <tr key={q.query}>
                <th scope="row" className="max-w-120 font-normal">
                  <Truncate text={q.query} />
                </th>
                <td>
                  <Meter
                    value={q.count}
                    max={most}
                    tone="2"
                    className="w-full"
                  />
                </td>
                <td className="text-end">{formatNumber(q.count)}</td>
              </tr>
            ))}
            {top.length === 0 && (
              <EmptyRow columns={3}>
                No one has searched this collection in the last 7 days.
              </EmptyRow>
            )}
          </tbody>
        </Table>
      </div>
    </Card>
  );
};
