import { useInfiniteQuery } from "@tanstack/react-query";
import { Spinner } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { EmptyRow, Table } from "@/components/ui/table";
import { NoValue, Truncate } from "@/components/ui/text";
import { documentQueries } from "@/lib/api/queries-documents";
import type { DocumentElement } from "@/lib/api/types";
import type { Look } from "@/lib/states";
import { formatNumber, sentenceCase } from "@/lib/text";

const enrichmentLooks: Record<string, Look> = {
  pending: { tone: "mute", icon: "queued", label: "Pending" },
  processing: { tone: "info", icon: "processing", label: "Enriching" },
  ready: { tone: "ok", icon: "check", label: "Enriched" },
  failed: { tone: "bad", icon: "bad", label: "Failed" },
  not_requested: { tone: "mute", icon: "off", label: "Not requested" }
};

const enrichmentLook = (status: string): Look =>
  enrichmentLooks[status] ?? {
    tone: "mute",
    icon: "unknown",
    label: sentenceCase(status)
  };

const describe = (element: DocumentElement): string =>
  element.summary || element.caption || element.text || "";

export const Elements = ({
  name,
  id,
  expected
}: {
  name: string;
  id: string;
  expected: number;
}) => {
  const read = useInfiniteQuery(documentQueries.elements(name, id));
  const rows = read.data?.pages.flatMap((p) => p.elements) ?? [];
  const total = read.data?.pages[0]?.total ?? expected;
  return (
    <Card as="section" aria-labelledby="elements-title">
      <CardHeader title="Elements" id="elements-title">
        <span className="text-xs font-normal text-ink-muted">
          Tables, pictures and other parts found while parsing.{" "}
          {formatNumber(total)} in all.
        </span>
      </CardHeader>
      {read.isPending ? (
        <Spinner />
      ) : (
        <div className="relative overflow-x-auto">
          <Table>
            <thead>
              <tr>
                <th scope="col" className="text-end">
                  #
                </th>
                <th scope="col">Kind</th>
                <th scope="col" className="text-end">
                  Page
                </th>
                <th scope="col">Summary or text</th>
                <th scope="col">Enrichment</th>
                <th scope="col">Asset</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((element) => (
                <tr key={element.id}>
                  <td className="text-end font-mono">
                    {element.element_index}
                  </td>
                  <th scope="row" className="whitespace-nowrap">
                    {sentenceCase(element.kind)}
                  </th>
                  <td className="text-end">{element.page_no ?? <NoValue />}</td>
                  <td className="max-w-120">
                    {describe(element) ? (
                      <p className="line-clamp-2 wrap-anywhere">
                        {describe(element)}
                      </p>
                    ) : (
                      <NoValue />
                    )}
                    {element.enrichment_error && (
                      <Truncate
                        text={element.enrichment_error}
                        className="text-xs text-bad"
                      />
                    )}
                  </td>
                  <td>
                    <StatusBadge
                      {...enrichmentLook(element.enrichment_status)}
                    />
                  </td>
                  <td className="max-w-60">
                    {element.asset_path ? (
                      <Truncate
                        text={element.asset_path}
                        mono
                        className="text-xs"
                      />
                    ) : (
                      <NoValue />
                    )}
                  </td>
                </tr>
              ))}
              {rows.length === 0 && (
                <EmptyRow columns={6}>This document has no elements.</EmptyRow>
              )}
            </tbody>
          </Table>
        </div>
      )}
      {read.hasNextPage && (
        <CardFooter
          action={
            <Button
              type="button"
              size="small"
              disabled={read.isFetchingNextPage}
              onClick={() => void read.fetchNextPage()}
            >
              {read.isFetchingNextPage ? "Loading…" : "Load more"}
            </Button>
          }
        >
          Showing {formatNumber(rows.length)} of {formatNumber(total)}.
        </CardFooter>
      )}
    </Card>
  );
};
