import { cx } from "@/lib/cx";
import type { Point } from "./draw";
import { toneText } from "./format";

const W = 120;
const H = 32;

const pointValue = ([, v]: Point): number | null =>
  v != null && Number.isFinite(v) ? v : null;

const sparkPaths = (
  points: readonly Point[],
  { max }: { max?: number }
): string => {
  const values = points.map(pointValue);
  const n = values.length;
  if (n < 2) return "";

  const peak = Math.max(0, ...values.filter((v): v is number => v != null));
  const top = max ?? peak;
  const span = top > 0 ? top : 1;
  const x = (i: number) => (i / (n - 1)) * W;
  const y = (v: number) => H - Math.min(Math.max(v / span, 0), 1) * 30;

  let line = "";
  let segment = 0;
  const close = () => {
    if (segment === 1) line += "h0.01";
    segment = 0;
  };
  values.forEach((v, i) => {
    if (v == null) {
      close();
      return;
    }
    line += `${segment ? "L" : "M"}${x(i).toFixed(1)} ${y(v).toFixed(1)}`;
    segment++;
  });
  close();
  return line;
};

export const Sparkline = ({
  points,
  max,
  label,
  className
}: {
  points: readonly Point[];
  max?: number;
  label?: string;
  className: string;
}) => {
  const line = sparkPaths(points, { max });
  return (
    <svg
      className={cx(className, toneText["1"])}
      viewBox={`0 0 ${W} ${H}`}
      preserveAspectRatio="none"
      role={label ? "img" : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    >
      {line && <path data-chart="line" d={line} />}
    </svg>
  );
};
