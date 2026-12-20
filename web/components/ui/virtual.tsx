import { useVirtualizer } from "@tanstack/react-virtual";
import { useCallback, useLayoutEffect, useRef, useState } from "react";

const OVERSCAN = 12;

export const useVirtualRows = <T,>({
  rows,
  keyOf,
  scroller,
  estimate,
  newest,
  follow = false,
  header = 0
}: {
  rows: readonly T[];
  keyOf: (row: T, index: number) => string | number;
  scroller: React.RefObject<HTMLElement | null>;
  estimate: number;
  newest: "start" | "end";
  follow?: boolean;
  header?: number;
}) => {
  const keys = useRef(keyOf);
  keys.current = keyOf;
  const getItemKey = useCallback(
    (index: number) => {
      const row = rows[index];
      return row === undefined ? index : keys.current(row, index);
    },
    [rows]
  );

  const [margin, setMargin] = useState(0);
  const marker = useRef<HTMLElement | null>(null);
  const start = useCallback((el: HTMLElement | null) => {
    marker.current = el;
  }, []);

  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => scroller.current,
    estimateSize: () => estimate,
    getItemKey,
    overscan: OVERSCAN,
    scrollMargin: margin,
    scrollPaddingStart: header,
    anchorTo:
      newest === "end" || (scroller.current?.scrollTop ?? 0) > 0
        ? "end"
        : "start",
    followOnAppend: newest === "end" && follow
  });

  useLayoutEffect(() => {
    const el = marker.current;
    const box = scroller.current;
    if (!el || !box) return;
    const at =
      el.getBoundingClientRect().top -
      box.getBoundingClientRect().top +
      box.scrollTop;
    if (Math.abs(at - margin) > 0.5) setMargin(at);
  });

  const following = newest === "end" && follow;
  useLayoutEffect(() => {
    if (following && rows.length) virtualizer.scrollToEnd();
  }, [following, rows, virtualizer]);

  const items = virtualizer.getVirtualItems();
  const total = virtualizer.getTotalSize();
  const first = items[0];
  const last = items.at(-1);
  const before = first ? first.start - margin : 0;
  const after = last ? Math.max(0, total - (last.end - margin)) : 0;

  return {
    virtualizer,
    items,
    before,
    after,
    start,
    measure: virtualizer.measureElement
  };
};

export type VirtualRows = ReturnType<typeof useVirtualRows>;

export const useRemeasure = (list: VirtualRows, ...on: unknown[]) => {
  const { virtualizer } = list;
  const mounted = useRef(false);
  useLayoutEffect(() => {
    if (!mounted.current) {
      mounted.current = true;
      return;
    }
    const atEnd = virtualizer.isAtEnd(4);
    const top = virtualizer.getVirtualItemForOffset(
      virtualizer.scrollOffset ?? 0
    );
    virtualizer.measure();
    if (atEnd) virtualizer.scrollToEnd();
    else if (top) virtualizer.scrollToIndex(top.index, { align: "start" });
  }, [virtualizer, ...on]);
};

export const Rows = ({
  list,
  className,
  children
}: {
  list: VirtualRows;
  className?: string;
  children: React.ReactNode;
}) => {
  return (
    <>
      <div ref={list.start} aria-hidden="true" />
      <div
        className={className}
        style={{
          paddingTop: Math.max(list.before, 0),
          marginTop: Math.min(list.before, 0),
          paddingBottom: list.after
        }}
      >
        {children}
      </div>
    </>
  );
};

export const SpacerRow = ({
  height,
  columns,
  ref
}: {
  height: number;
  columns: number;
  ref?: React.Ref<HTMLTableRowElement>;
}) => {
  return (
    <tr ref={ref}>
      <td
        aria-hidden="true"
        colSpan={columns}
        style={{
          height: Math.max(height, 0),
          padding: 0,
          border: 0
        }}
      />
    </tr>
  );
};
