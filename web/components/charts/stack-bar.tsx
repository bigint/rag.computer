import { cx } from "@/lib/cx";
import { type ChartTone, toneBg } from "./format";
import { percent, useVars } from "./vars";

type StackPart = {
  label: string;
  value: number;
  tone: ChartTone;
};

const share = (part: number, total: number) => (total > 0 ? part / total : 0);

export const StackBar = ({
  parts,
  label
}: {
  parts: readonly StackPart[];
  label: string;
}) => {
  const total = parts.reduce((sum, p) => sum + Math.max(p.value, 0), 0);
  return (
    <div
      className="flex h-2 gap-0.5 overflow-hidden rounded-full bg-raised"
      role="img"
      aria-label={label}
    >
      {parts.map((p) =>
        p.value > 0 ? (
          <Part key={p.label} share={share(p.value, total)} tone={p.tone} />
        ) : null
      )}
    </div>
  );
};

const Part = ({ share, tone }: { share: number; tone: ChartTone }) => {
  const ref = useVars<HTMLElement>({ "--share": percent(share) });
  return (
    <i ref={ref} className={cx("block h-full w-(--share,0%)", toneBg[tone])} />
  );
};

export const Key = ({ tone }: { tone: ChartTone }) => {
  return (
    <span
      className={cx("inline-block w-2.5 h-0.75 rounded-xs", toneBg[tone])}
      aria-hidden="true"
    />
  );
};

export const Legend = ({
  items
}: {
  items: readonly { label: React.ReactNode; tone: ChartTone }[];
}) => {
  return (
    <div className="flex flex-wrap gap-3.5 text-xs text-ink-muted">
      {items.map((item, i) => (
        <span
          // biome-ignore lint/suspicious/noArrayIndexKey: a legend's order is its identity
          key={i}
          className="inline-flex items-center gap-1.5"
        >
          <Key tone={item.tone} />
          {item.label}
        </span>
      ))}
    </div>
  );
};
