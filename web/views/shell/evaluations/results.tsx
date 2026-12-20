import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { Icon } from "@/components/icon";
import { badgeClass } from "@/components/ui/badge";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { Table, TableWrap } from "@/components/ui/table";
import type { EvaluationResponse } from "@/lib/api/types";
import { formatNumber, pluralize } from "@/lib/text";

const score = (value: number): string => value.toFixed(3);

const SHORT = 12;

const IdChip = ({ id, hit }: { id: string; hit: boolean }) => {
  const long = id.length > SHORT;
  return (
    <span
      className={badgeClass(hit ? "ok" : "mute", true)}
      data-tooltip={long ? id : undefined}
      tabIndex={long ? 0 : undefined}
    >
      <Icon name={hit ? "check" : "off"} />
      {long ? `${id.slice(0, 8)}…` : id}
      <span className="sr-only">{hit ? " found" : " missed"}</span>
    </span>
  );
};

export const Results = ({
  result,
  topK
}: {
  result: EvaluationResponse;
  topK: number;
}) => {
  return (
    <section aria-labelledby="h-results" className="flex flex-col gap-5">
      <h2 id="h-results" className="sr-only">
        Results
      </h2>
      <StatGrid label="Averages">
        <StatTile label="Cases" value={formatNumber(result.total_cases)} />
        <StatTile
          label={`Recall@${topK}`}
          value={score(result.recall_at_k_avg)}
        />
        <StatTile label="MRR" value={score(result.mrr)} />
        <StatTile label={`nDCG@${topK}`} value={score(result.ndcg_at_k_avg)} />
      </StatGrid>
      <Card as="section" aria-labelledby="h-per-case" className="min-w-0">
        <CardHeader id="h-per-case" title="Per case">
          <span className="text-xs font-normal text-ink-muted">
            <span className="font-mono">{result.collection}</span>
          </span>
        </CardHeader>
        <TableWrap flush>
          <Table className="w-full">
            <thead>
              <tr>
                <th className="text-start">Query</th>
                <th className="text-end">Recall</th>
                <th className="text-end">RR</th>
                <th className="text-end">nDCG</th>
                <th className="text-start">Expected</th>
                <th className="text-start">Hits</th>
              </tr>
            </thead>
            <tbody>
              {result.per_case.map((row, index) => {
                const hits = new Set(row.hit_ids);
                const expected = new Set(row.expected_ids);
                const found = row.expected_ids.filter((id) => hits.has(id));
                const first = row.hit_ids.findIndex((id) => expected.has(id));
                return (
                  <tr
                    // biome-ignore lint/suspicious/noArrayIndexKey: a run's cases never reorder, and two cases can share a query
                    key={`${index}:${row.query}`}
                    className={
                      found.length === 0
                        ? "bg-warn-soft [&>:first-child]:border-l-2 [&>:first-child]:border-l-warn"
                        : undefined
                    }
                  >
                    <th scope="row" className="max-w-96 text-start font-normal">
                      <span className="line-clamp-2">{row.query}</span>
                    </th>
                    <td className="text-end font-mono text-xs">
                      {score(row.recall_at_k)}
                    </td>
                    <td className="text-end font-mono text-xs">
                      {score(row.reciprocal_rank)}
                    </td>
                    <td className="text-end font-mono text-xs">
                      {score(row.ndcg_at_k)}
                    </td>
                    <td>
                      <div className="flex flex-wrap gap-1">
                        {row.expected_ids.map((id) => (
                          <IdChip key={id} id={id} hit={hits.has(id)} />
                        ))}
                      </div>
                    </td>
                    <td className="text-xs whitespace-nowrap">
                      {found.length} of {row.expected_ids.length} found
                      <span className="block text-ink-faint">
                        {first >= 0
                          ? `First at rank ${first + 1} of ${row.hit_ids.length}`
                          : pluralize(row.hit_ids.length, "result")}
                      </span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </Table>
        </TableWrap>
        <CardFooter>
          A hit counts when a result's document id, or its chunk id when it has
          no document, is one of the expected ids. Cases that found nothing are
          marked on the left.
        </CardFooter>
      </Card>
    </section>
  );
};
