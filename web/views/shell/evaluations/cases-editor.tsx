import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import { type CaseRow, idsOf } from "./cases";
import { useDraft } from "./draft";

export const CasesEditor = ({
  problems,
  onPaste
}: {
  problems: Map<string, string[]>;
  onPaste: () => void;
}) => {
  const rows = useDraft((state) => state.rows);
  const addRow = useDraft((state) => state.addRow);
  const edit = useDraft((state) => state.edit);
  return (
    <div className="flex flex-col gap-2.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-xs font-medium text-ink-muted">Cases</h3>
        <div className="flex flex-wrap gap-2">
          <Button type="button" size="small" onClick={onPaste}>
            <Icon name="upload" />
            Paste JSON or CSV
          </Button>
          <Button
            type="button"
            size="small"
            variant="plain"
            onClick={() => edit({ rows: [] })}
          >
            Clear
          </Button>
        </div>
      </div>
      <TableWrap>
        <Table className="w-full">
          <thead>
            <tr>
              <th className="w-10 text-end">#</th>
              <th className="text-start">Query</th>
              <th className="text-start">Relevant ids</th>
              <th className="w-10">
                <span className="sr-only">Remove</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <EmptyRow columns={4}>
                No cases yet. Add one, or paste a list.
              </EmptyRow>
            )}
            {rows.map((row, index) => (
              <CaseLine
                key={row.key}
                row={row}
                index={index}
                problems={problems.get(row.key)}
              />
            ))}
          </tbody>
        </Table>
      </TableWrap>
      <div>
        <Button type="button" size="small" variant="plain" onClick={addRow}>
          <Icon name="plus" />
          Add case
        </Button>
      </div>
    </div>
  );
};

const CaseLine = ({
  row,
  index,
  problems
}: {
  row: CaseRow;
  index: number;
  problems?: string[];
}) => {
  const editRow = useDraft((state) => state.editRow);
  const removeRow = useDraft((state) => state.removeRow);
  const count = idsOf(row.ids).length;
  const failing = Boolean(problems?.length);
  return (
    <tr className={failing ? "bg-bad-soft" : undefined}>
      <td className="text-end align-top font-mono text-xs">{index + 1}</td>
      <td className="align-top">
        <input
          type="text"
          aria-label={`Query ${index + 1}`}
          aria-invalid={failing || undefined}
          className="max-w-none"
          placeholder="How long do refunds take?"
          value={row.query}
          onChange={(e) => editRow(row.key, { query: e.currentTarget.value })}
        />
        {problems?.map((problem) => (
          <p key={problem} role="alert" className="mt-1 text-xs text-bad">
            {problem}
          </p>
        ))}
      </td>
      <td className="align-top">
        <input
          type="text"
          aria-label={`Relevant ids for query ${index + 1}`}
          aria-invalid={failing || undefined}
          className="max-w-none font-mono"
          placeholder="Document ids, split by commas"
          spellCheck={false}
          value={row.ids}
          onChange={(e) => editRow(row.key, { ids: e.currentTarget.value })}
        />
        {count > 1 && (
          <p className="mt-1 text-xs text-ink-faint">{count} ids</p>
        )}
      </td>
      <td className="align-top">
        <IconButton
          icon="close"
          label={`Remove case ${index + 1}`}
          onClick={() => removeRow(row.key)}
        />
      </td>
    </tr>
  );
};
