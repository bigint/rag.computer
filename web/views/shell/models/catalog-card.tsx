import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import type { EmbeddingModel } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { providerNames } from "./preset-modal";

export const CatalogCard = ({ models }: { models: EmbeddingModel[] }) => {
  return (
    <Card as="section" aria-labelledby="h-catalog" className="min-w-0">
      <CardHeader id="h-catalog" title="Available models">
        <span className="text-xs font-normal text-ink-muted">
          {pluralize(models.length, "model")}
        </span>
      </CardHeader>
      <TableWrap flush>
        <Table className="w-full">
          <thead>
            <tr>
              <th className="text-start">Model</th>
              <th className="text-start">Provider</th>
              <th className="text-end">Dimension</th>
              <th className="text-start">Description</th>
            </tr>
          </thead>
          <tbody>
            {models.length === 0 && (
              <EmptyRow columns={4}>No models are listed.</EmptyRow>
            )}
            {models.map((model) => (
              <tr key={`${model.provider}:${model.model}`}>
                <th
                  scope="row"
                  className="text-start font-mono text-xs whitespace-nowrap"
                >
                  {model.model}
                </th>
                <td className="whitespace-nowrap">
                  {providerNames[model.provider]}
                </td>
                <td className="text-end font-mono text-xs">
                  {model.dimension}
                </td>
                <td>{model.description}</td>
              </tr>
            ))}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>
        Models bigRAG knows the dimension of. A preset can name any other model
        its provider serves.
      </CardFooter>
    </Card>
  );
};
