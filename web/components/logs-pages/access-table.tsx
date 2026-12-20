import { memo, useRef } from "react";
import { formatValue } from "@/components/charts/format";
import { Icon } from "@/components/icon";
import { Badge } from "@/components/page";
import { Button } from "@/components/ui/button";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import { statusTone } from "@/components/ui/tone";
import { SpacerRow, useVirtualRows } from "@/components/ui/virtual";
import type { AccessLogEntry } from "@/lib/api/types";
import { clockSeconds, shortDate } from "@/lib/time";
import { principalOf } from "./access-words";

const COLUMNS = 9;
const ROW = 37;

const AccessRow = memo(
  ({
    entry,
    index,
    measure,
    onOpen
  }: {
    entry: AccessLogEntry;
    index: number;
    measure: (el: HTMLElement | null) => void;
    onOpen: (entry: AccessLogEntry) => void;
  }) => {
    return (
      <tr ref={measure} data-index={index}>
        <td className="whitespace-nowrap">
          <span className="text-ink-faint">{shortDate(entry.created_at)}</span>{" "}
          {clockSeconds(entry.created_at)}
        </td>
        <td className="text-end">
          <Badge tone={statusTone(entry.status_code)} mono>
            {entry.status_code}
          </Badge>
        </td>
        <td>{entry.method}</td>
        <td className="min-w-0">
          <button
            type="button"
            className="block w-full min-w-0 cursor-pointer truncate text-start text-ink hover:underline"
            onClick={() => onOpen(entry)}
          >
            {entry.path}
          </button>
        </td>
        <td className="truncate">{entry.action}</td>
        <td className="truncate">{entry.collection_name ?? ""}</td>
        <td className="min-w-0">
          <Truncate text={principalOf(entry)} className="font-sans" />
        </td>
        <td className="truncate">{entry.ip ?? ""}</td>
        <td className="text-end whitespace-nowrap">
          {formatValue(entry.latency_ms, "ms")}
        </td>
      </tr>
    );
  }
);
AccessRow.displayName = "AccessRow";

const AccessHead = () => (
  <thead className="sticky top-0 z-10">
    <tr>
      <th scope="col" className="w-36">
        Time (UTC)
      </th>
      <th scope="col" className="w-18 text-end">
        Code
      </th>
      <th scope="col" className="w-20">
        Method
      </th>
      <th scope="col">Path</th>
      <th scope="col" className="w-32">
        Action
      </th>
      <th scope="col" className="w-32">
        Collection
      </th>
      <th scope="col" className="w-44">
        Who
      </th>
      <th scope="col" className="w-28">
        IP
      </th>
      <th scope="col" className="w-22 text-end">
        Took
      </th>
    </tr>
  </thead>
);

export const AccessTable = ({
  rows,
  filtered,
  more,
  loadingMore,
  onMore,
  onOpen
}: {
  rows: readonly AccessLogEntry[];
  filtered: boolean;
  more: boolean;
  loadingMore: boolean;
  onMore: () => void;
  onOpen: (entry: AccessLogEntry) => void;
}) => {
  const scroller = useRef<HTMLDivElement>(null);
  const list = useVirtualRows({
    rows,
    keyOf: (entry) => entry.id,
    scroller,
    estimate: ROW,
    newest: "start"
  });
  return (
    <TableWrap flush>
      <div
        ref={scroller}
        className="max-h-160 overflow-y-auto [overflow-anchor:none]"
      >
        <Table
          className="w-full min-w-240 table-fixed"
          aria-label="Access log, newest first"
        >
          <AccessHead />
          <tbody className="font-mono text-xs">
            {rows.length === 0 && (
              <EmptyRow columns={COLUMNS}>
                {filtered
                  ? "Nothing matches these filters."
                  : "No requests yet. Queries, vector writes, evaluations and chat answers show up here."}
              </EmptyRow>
            )}
            <SpacerRow
              ref={list.start}
              height={list.before}
              columns={COLUMNS}
            />
            {list.items.map((item) => {
              const entry = rows[item.index];
              if (!entry) return null;
              return (
                <AccessRow
                  key={item.key}
                  entry={entry}
                  index={item.index}
                  measure={list.measure}
                  onOpen={onOpen}
                />
              );
            })}
            <SpacerRow height={list.after} columns={COLUMNS} />
            {more && (
              <tr>
                <td colSpan={COLUMNS} className="text-center">
                  {loadingMore ? (
                    <span
                      className="inline-flex items-center gap-2 py-1 font-sans text-ink-faint"
                      role="status"
                    >
                      <Icon
                        name="spinner"
                        className="motion-safe:animate-spin"
                      />
                      Loading older requests
                    </span>
                  ) : (
                    <Button type="button" size="small" onClick={onMore}>
                      Load older
                    </Button>
                  )}
                </td>
              </tr>
            )}
          </tbody>
        </Table>
      </div>
    </TableWrap>
  );
};
