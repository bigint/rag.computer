import { DocumentStatusBadge, formatSize } from "@/components/documents/status";
import { Link } from "@/components/link";
import { TimeAgo } from "@/components/page";
import { EmptyRow, Table } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import type { Document } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

const COLUMNS = 7;

export const DocumentsTable = ({
  name,
  documents,
  selected,
  filtered,
  onToggle,
  onToggleAll
}: {
  name: string;
  documents: Document[];
  selected: Set<string>;
  filtered: boolean;
  onToggle: (id: string) => void;
  onToggleAll: () => void;
}) => {
  const all =
    documents.length > 0 && documents.every((d) => selected.has(d.id));
  const some = !all && documents.some((d) => selected.has(d.id));
  return (
    <div className="relative overflow-x-auto">
      <Table>
        <thead>
          <tr>
            <th scope="col" className="w-8">
              <input
                type="checkbox"
                aria-label="Select every shown document"
                checked={all}
                ref={(el) => {
                  if (el) el.indeterminate = some;
                }}
                disabled={documents.length === 0}
                onChange={onToggleAll}
              />
            </th>
            <th scope="col">Document</th>
            <th scope="col">Status</th>
            <th scope="col" className="text-end">
              Chunks
            </th>
            <th scope="col" className="text-end">
              Size
            </th>
            <th scope="col">Type</th>
            <th scope="col">Added</th>
          </tr>
        </thead>
        <tbody>
          {documents.map((d) => (
            <tr key={d.id} aria-selected={selected.has(d.id)}>
              <td>
                <input
                  type="checkbox"
                  aria-label={`Select ${d.filename}`}
                  checked={selected.has(d.id)}
                  onChange={() => onToggle(d.id)}
                />
              </td>
              <th scope="row" className="max-w-96">
                <Link
                  href={`/collections/${encodeURIComponent(name)}/documents/${d.id}`}
                  className="block min-w-0 truncate hover:underline"
                >
                  {d.filename}
                </Link>
                {d.status === "failed" && d.error_message && (
                  <Truncate
                    text={d.error_message}
                    className="text-xs font-normal text-bad"
                  />
                )}
              </th>
              <td>
                <DocumentStatusBadge status={d.status} progress={d.progress} />
              </td>
              <td className="text-end">{formatNumber(d.chunk_count)}</td>
              <td className="text-end whitespace-nowrap">
                {formatSize(d.file_size)}
              </td>
              <td>
                <span className="font-mono text-xs uppercase">
                  {d.file_type}
                </span>
              </td>
              <td className="whitespace-nowrap">
                <TimeAgo time={d.created_at} />
              </td>
            </tr>
          ))}
          {documents.length === 0 && (
            <EmptyRow columns={COLUMNS}>
              {filtered
                ? "No documents match these filters."
                : "No documents yet. Upload files above to fill this collection."}
            </EmptyRow>
          )}
        </tbody>
      </Table>
    </div>
  );
};
