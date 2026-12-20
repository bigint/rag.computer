import { formatValue } from "@/components/charts/format";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import type { Analytics, CollectionStats } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

const count = (stats: CollectionStats, key: string) =>
  stats.status_counts[key] ?? 0;

export const OverviewStats = ({
  stats,
  analytics
}: {
  stats: CollectionStats;
  analytics: Analytics | undefined;
}) => {
  const failed = count(stats, "failed");
  const working = count(stats, "pending") + count(stats, "processing");
  return (
    <StatGrid label="Collection figures">
      <StatTile
        label="Documents"
        value={formatNumber(stats.document_count)}
        delta={
          failed > 0
            ? { text: `${formatNumber(failed)} failed`, tone: "bad" }
            : working > 0
              ? { text: `${formatNumber(working)} in progress`, tone: "flat" }
              : undefined
        }
      />
      <StatTile
        label="Chunks"
        value={formatNumber(stats.total_chunks)}
        delta={{
          text: `${formatValue(stats.total_tokens, "count")} tokens`,
          tone: "flat"
        }}
      />
      <StatTile
        label="Storage"
        value={formatValue(
          stats.total_size_bytes + stats.vectors.table_bytes,
          "bytes"
        )}
        delta={{
          text: `${formatValue(stats.vectors.table_bytes, "bytes")} in vectors`,
          tone: "flat"
        }}
      />
      <StatTile
        label="Queries, 7 days"
        value={analytics ? formatNumber(analytics.period_7d.query_count) : "—"}
      />
    </StatGrid>
  );
};
