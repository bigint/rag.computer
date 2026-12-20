import { formatValue } from "@/components/charts/format";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import type { CollectionsStatus } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

export const CollectionsSummary = ({
  totals,
  failed
}: {
  totals: CollectionsStatus;
  failed: number;
}) => {
  const working = totals.documents_pending + totals.documents_processing;
  return (
    <StatGrid label="Collection totals">
      <StatTile
        label="Collections"
        value={formatNumber(totals.collections_total)}
      />
      <StatTile
        label="Documents"
        value={formatNumber(totals.documents_total)}
        delta={
          failed > 0
            ? { text: `${formatNumber(failed)} failed`, tone: "bad" }
            : {
                text: `${formatNumber(totals.documents_ready)} ready`,
                tone: "flat"
              }
        }
      />
      <StatTile
        label="Chunks"
        value={formatNumber(totals.total_chunks)}
        delta={{
          text: `${formatValue(totals.total_tokens, "count")} tokens from ${formatValue(totals.total_size_bytes, "bytes")}`,
          tone: "flat"
        }}
      />
      <StatTile
        label="Processing"
        value={formatNumber(working)}
        delta={
          working > 0
            ? {
                text: `${formatNumber(totals.documents_pending)} queued`,
                tone: "flat"
              }
            : undefined
        }
      />
    </StatGrid>
  );
};
