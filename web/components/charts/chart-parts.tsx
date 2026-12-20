import type { ChartTone } from "./format";
import { Key } from "./stack-bar";
import { useVars } from "./vars";

export const Ticks = ({
  ticks,
  height
}: {
  ticks: readonly string[];
  height: number;
}) => {
  const ref = useVars<HTMLDivElement>({ "--chart-h": `${height}px` });
  return (
    <div
      ref={ref}
      className="flex h-(--chart-h) flex-col justify-between text-end text-2xs leading-none text-ink-muted"
      aria-hidden="true"
    >
      {ticks.map((tick, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: the ticks are top, half and zero
        <span key={i} className="whitespace-nowrap">
          {tick}
        </span>
      ))}
    </div>
  );
};

export const XLabels = ({ xs }: { xs: readonly string[] }) => (
  <div
    className="col-start-2 flex justify-between pt-1.5 text-2xs text-ink-muted"
    aria-hidden="true"
  >
    {xs.map((label, i) => (
      // biome-ignore lint/suspicious/noArrayIndexKey: five evenly spaced times
      <span key={i}>{label}</span>
    ))}
  </div>
);

type Row = {
  key: string;
  label: string;
  tone: ChartTone;
  value: string;
};

export const ChartLegend = ({ rows }: { rows: readonly Row[] }) =>
  rows.length > 0 && (
    <div className="flex flex-wrap gap-x-3.5 gap-y-1 text-xs text-ink-muted">
      {rows.map((row) => (
        <span key={row.key} className="inline-flex items-center gap-1.5">
          <Key tone={row.tone} />
          {row.label}
          <span className="font-medium text-ink">{row.value}</span>
        </span>
      ))}
    </div>
  );
