import { StatusMix } from "@/components/collections/status-mix";
import { DocumentStatusBadge } from "@/components/documents/status";
import { Link } from "@/components/link";
import { TimeAgo } from "@/components/page";
import { ButtonLink } from "@/components/ui/button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { EmptyRow, Table } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import type { Collection, CollectionStats, Document } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";
import { collectionHref } from "../../changes";

export const RecentDocuments = ({
  collection,
  stats,
  documents
}: {
  collection: Collection;
  stats: CollectionStats;
  documents: Document[] | undefined;
}) => {
  const base = collectionHref(collection.name);
  return (
    <Card as="section" aria-labelledby="h-recent" className="min-w-0">
      <CardHeader id="h-recent" title="Documents">
        <ButtonLink href={`${base}/documents`} size="small" variant="plain">
          All documents
        </ButtonLink>
      </CardHeader>
      {stats.document_count > 0 && (
        <div className="border-b border-line">
          <CardBody>
            <StatusMix counts={stats.status_counts} />
          </CardBody>
        </div>
      )}
      <div className="relative overflow-x-auto">
        <Table className="head-cells:border-t-0">
          <thead>
            <tr>
              <th scope="col">Recent</th>
              <th scope="col">Status</th>
              <th scope="col" className="text-end">
                Chunks
              </th>
              <th scope="col">Added</th>
            </tr>
          </thead>
          <tbody>
            {(documents ?? []).map((d) => (
              <tr key={d.id}>
                <th scope="row" className="max-w-72">
                  <Link
                    href={`${base}/documents/${d.id}`}
                    className="block min-w-0 hover:underline"
                  >
                    <Truncate text={d.filename} />
                  </Link>
                </th>
                <td>
                  <DocumentStatusBadge
                    status={d.status}
                    progress={d.progress}
                  />
                </td>
                <td className="text-end">{formatNumber(d.chunk_count)}</td>
                <td className="whitespace-nowrap">
                  <TimeAgo time={d.created_at} />
                </td>
              </tr>
            ))}
            {documents?.length === 0 && (
              <EmptyRow columns={4}>
                No documents yet. Upload files on the Documents tab.
              </EmptyRow>
            )}
          </tbody>
        </Table>
      </div>
    </Card>
  );
};
