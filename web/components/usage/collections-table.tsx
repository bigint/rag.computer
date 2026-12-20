import { formatValue } from "@/components/charts/format";
import { Meter } from "@/components/charts/meter";
import { Link } from "@/components/link";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import type { CollectionUsage } from "@/lib/api/types";
import { formatNumber, pluralize } from "@/lib/text";

const COLUMNS = 8;

export const formatCost = (usd: number): string =>
  usd > 0 && usd < 0.01 ? "< $0.01" : `$${usd.toFixed(2)}`;

export const CollectionsUsage = ({
  rows,
  words
}: {
  rows: CollectionUsage[];
  words: string;
}) => {
  const busiest = Math.max(1, ...rows.map((row) => row.queries));
  return (
    <Card as="section" aria-labelledby="h-by-collection" className="min-w-0">
      <CardHeader id="h-by-collection" title="By collection">
        <span className="text-xs font-normal text-ink-muted">
          {pluralize(rows.length, "collection")}
        </span>
      </CardHeader>
      <TableWrap flush>
        <Table className="min-w-200">
          <thead>
            <tr>
              <th scope="col">Collection</th>
              <th scope="col" className="text-end">
                Documents
              </th>
              <th scope="col" className="text-end">
                Chunks
              </th>
              <th scope="col" className="text-end">
                Storage
              </th>
              <th scope="col" className="text-end">
                Embedding tokens
              </th>
              <th scope="col" className="text-end">
                Cost estimate
              </th>
              <th scope="col" className="w-48">
                Queries
              </th>
              <th scope="col" className="text-end">
                Avg latency
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <EmptyRow columns={COLUMNS}>No collections yet.</EmptyRow>
            )}
            {rows.map((row) => (
              <tr key={row.collection}>
                <th scope="row" className="font-mono text-xs">
                  <Link
                    href={`/collections/${encodeURIComponent(row.collection)}`}
                    className="hover:underline"
                  >
                    {row.collection}
                  </Link>
                </th>
                <td className="text-end">{formatNumber(row.documents)}</td>
                <td className="text-end">{formatNumber(row.chunks)}</td>
                <td className="text-end whitespace-nowrap">
                  {formatValue(row.storage_bytes, "bytes")}
                </td>
                <td className="text-end">
                  {formatNumber(row.embedding_tokens)}
                </td>
                <td className="text-end">
                  {formatCost(row.embedding_cost_usd_estimate)}
                </td>
                <td>
                  <div className="flex items-center gap-2.5">
                    <Meter value={row.queries} max={busiest} className="w-24" />
                    <span>{formatNumber(row.queries)}</span>
                  </div>
                </td>
                <td className="text-end whitespace-nowrap">
                  {row.queries > 0
                    ? formatValue(row.avg_latency_ms, "ms")
                    : "—"}
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>
        Queries and latency cover {words}; documents, storage and tokens are
        totals. Costs are estimates from a built-in rate card, so check your
        provider&apos;s bill for the real figure.
      </CardFooter>
    </Card>
  );
};
