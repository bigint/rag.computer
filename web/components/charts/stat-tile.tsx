import { Children, Fragment, isValidElement } from "react";
import { cx } from "@/lib/cx";
import type { Delta, DeltaTone } from "./format";

const deltaTone: Record<DeltaTone, string> = {
  good: "text-ok",
  bad: "text-bad",
  flat: "text-ink-muted"
};

export const StatTile = ({
  label,
  value,
  delta
}: {
  label: string;
  value: React.ReactNode;
  delta?: Delta;
}) => {
  return (
    // biome-ignore lint/a11y/useSemanticElements: a figure, not form controls, so not a fieldset
    <div
      className="flex min-w-0 flex-col gap-0.5 bg-canvas px-4 py-2.5"
      role="group"
      aria-label={label}
    >
      <span className="truncate text-xs text-ink-muted">{label}</span>
      <div className="flex flex-wrap items-baseline gap-x-2">
        <span className="text-base/6 font-semibold whitespace-nowrap">
          {value}
        </span>
        {delta && (
          <span
            className={cx(
              "text-xs font-medium whitespace-nowrap",
              deltaTone[delta.tone]
            )}
          >
            {delta.text}
          </span>
        )}
      </div>
    </div>
  );
};

const statColumns: Record<number, string> = {
  1: "grid-cols-1",
  2: "grid-cols-2",
  3: "grid-cols-1 @md:grid-cols-3",
  4: "grid-cols-2 @3xl:grid-cols-4",
  5: "grid-cols-1 @3xl:grid-cols-5",
  6: "grid-cols-2 @xl:grid-cols-3 @5xl:grid-cols-6"
};

const countTiles = (children: React.ReactNode): number => {
  return Children.toArray(children).reduce<number>(
    (n, child) =>
      n +
      (isValidElement<{ children?: React.ReactNode }>(child) &&
      child.type === Fragment
        ? countTiles(child.props.children)
        : 1),
    0
  );
};

export const StatGrid = ({
  label,
  children
}: {
  label: string;
  children: React.ReactNode;
}) => {
  const count = countTiles(children);
  return (
    <section className="@container" aria-label={label}>
      <div
        className={cx(
          "grid gap-px overflow-hidden rounded-card border border-line bg-line",
          statColumns[count] ?? "grid-cols-stats"
        )}
      >
        {children}
      </div>
    </section>
  );
};

const chartColumns = {
  2: "grid-cols-1 @3xl:grid-cols-2",
  3: "grid-cols-1 @5xl:grid-cols-3",
  4: "grid-cols-1 @3xl:grid-cols-2 @7xl:grid-cols-4",
  5: "grid-cols-1 @3xl:grid-cols-2 @3xl:[&>:last-child]:col-span-2",
  6: "grid-cols-1 @3xl:grid-cols-2 @5xl:grid-cols-3"
};

export const ChartGrid = ({
  label,
  count,
  children
}: {
  label: string;
  count: keyof typeof chartColumns;
  children: React.ReactNode;
}) => {
  return (
    <section className="@container" aria-label={label}>
      <div className={cx("grid gap-4", chartColumns[count])}>{children}</div>
    </section>
  );
};
