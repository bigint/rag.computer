import { useRef } from "react";
import { Icon } from "@/components/icon";
import { Spinner } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Appear } from "@/components/ui/reveal";
import { Rows, useRemeasure, useVirtualRows } from "@/components/ui/virtual";

const NEAR_BOTTOM = 4;
const NEAR_TOP = 48;

export const LogPane = <T,>({
  label,
  rows,
  keyOf,
  renderRow,
  estimate = 20,
  loading = false,
  empty,
  follow,
  setFollow,
  wrap = false,
  onNearTop,
  head
}: {
  label: string;
  rows: readonly T[];
  keyOf: (row: T, index: number) => string | number;
  renderRow: (row: T, index: number) => React.ReactNode;
  estimate?: number;
  loading?: boolean;
  empty: React.ReactNode;
  follow: boolean;
  setFollow: (follow: boolean) => void;
  wrap?: boolean;
  onNearTop?: () => void;
  head?: React.ReactNode;
}) => {
  const scroller = useRef<HTMLDivElement>(null);
  const list = useVirtualRows({
    rows,
    keyOf,
    scroller,
    estimate,
    newest: "end",
    follow
  });
  useRemeasure(list, wrap);

  const scrolled = () => {
    const el = scroller.current;
    if (!el) return;
    const atEnd =
      el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_BOTTOM;
    if (atEnd !== follow) setFollow(atEnd);
    if (el.scrollTop < NEAR_TOP) onNearTop?.();
  };

  return (
    <div
      className="group relative"
      data-logs=""
      data-wrap={wrap ? "" : undefined}
    >
      <div
        className="h-[62svh] min-h-80 overflow-auto overscroll-contain rounded-card [overflow-anchor:none] border border-line bg-surface py-2 font-mono text-xs/5"
        role="log"
        aria-label={label}
        aria-live="off"
        // biome-ignore lint/a11y/noNoninteractiveTabindex: a scrolling log must take focus so the keyboard can scroll it
        tabIndex={0}
        ref={scroller}
        onScroll={scrolled}
      >
        {loading && <Spinner />}
        {head}
        <Rows list={list} className="w-max min-w-full group-data-wrap:w-auto">
          {list.items.map((item) => {
            const row = rows[item.index];
            if (row === undefined) return null;
            return (
              <div key={item.key} ref={list.measure} data-index={item.index}>
                {renderRow(row, item.index)}
              </div>
            );
          })}
        </Rows>
        {!loading && rows.length === 0 && (
          <div className="p-6 text-center font-sans text-sm text-ink-muted">
            {empty}
          </div>
        )}
      </div>
      <Appear
        show={!follow}
        className="absolute inset-x-0 bottom-3 mx-auto w-fit rounded-md shadow-lg"
      >
        <Button type="button" size="small" onClick={() => setFollow(true)}>
          <Icon name="download" />
          Jump to latest
        </Button>
      </Appear>
    </div>
  );
};
