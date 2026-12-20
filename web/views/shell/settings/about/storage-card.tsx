import { formatValue } from "@/components/charts/format";
import { Link } from "@/components/link";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import type { VectorStorageOverview } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

const COLUMNS = 5;

export const StorageCard = ({
  storage
}: {
  storage: VectorStorageOverview;
}) => {
  const healthy = storage.health.status === "ok";
  const { totals } = storage;
  return (
    <Card
      as="section"
      aria-labelledby="h-storage"
      className="min-w-0 overflow-clip"
    >
      <CardHeader id="h-storage" title="Vector storage">
        <StatusBadge
          tone={healthy ? "ok" : "bad"}
          icon={healthy ? "check" : "bad"}
          label={
            healthy
              ? `pgvector ${storage.health.version ?? ""}`.trim()
              : "Unavailable"
          }
        />
      </CardHeader>
      {storage.health.error && (
        <p className="border-b border-line px-4 py-2.5 text-bad" role="alert">
          {storage.health.error}
        </p>
      )}
      <TableWrap flush>
        <Table className="min-w-140">
          <thead>
            <tr>
              <th scope="col">Collection</th>
              <th scope="col" className="text-end">
                Chunks
              </th>
              <th scope="col" className="text-end">
                Vectors
              </th>
              <th scope="col" className="text-end">
                Vector size
              </th>
              <th scope="col">Index</th>
            </tr>
          </thead>
          <tbody>
            {storage.collections.length === 0 && (
              <EmptyRow columns={COLUMNS}>No collections yet.</EmptyRow>
            )}
            {storage.collections.map((c) => (
              <tr key={c.name}>
                <th scope="row" className="font-mono text-xs">
                  <Link
                    href={`/collections/${encodeURIComponent(c.name)}`}
                    className="hover:underline"
                  >
                    {c.name}
                  </Link>
                </th>
                <td className="text-end">{formatNumber(c.chunks)}</td>
                <td className="text-end">{formatNumber(c.vector_rows)}</td>
                <td className="text-end whitespace-nowrap">
                  {formatValue(c.vector_bytes, "bytes")}
                </td>
                <td className="font-mono text-xs">{c.vector_index}</td>
              </tr>
            ))}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>
        {formatNumber(totals.vector_rows)} vectors in{" "}
        {formatNumber(totals.collections)} collections take{" "}
        {formatValue(totals.vector_bytes, "bytes")} in Postgres, beside{" "}
        {formatValue(totals.bytes, "bytes")} of source files.
      </CardFooter>
    </Card>
  );
};
