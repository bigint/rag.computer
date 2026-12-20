import { cx } from "@/lib/cx";
import { type Plot, W } from "./draw";
import { RANGE_WORDS, type Range, toneText } from "./format";
import { HoverLayer } from "./metric-hover";
import { Cursor, Dot, LimitLabel } from "./plot-marks";

type Drawn = Plot["drawn"][number];

const lineClass = (s: Drawn, focus: string | null | undefined) => {
  if (focus === undefined) return toneText[s.tone];
  if (focus === null) return cx(toneText.green, "opacity-70");
  return s.key === focus ? toneText.green : "text-ink-subtle opacity-50";
};

export const MetricPlot = ({
  plot,
  height: H,
  title,
  range,
  focus,
  limit,
  t
}: {
  plot: Plot;
  height: number;
  title: string;
  range: Range;
  focus?: string | null;
  limit?: string;
  t: number | null;
}) => {
  const lines = [...plot.drawn].sort(
    (a, b) => Number(a.key === focus) - Number(b.key === focus)
  );
  const dotted =
    focus === undefined
      ? plot.drawn.filter((s) => s.line)
      : plot.drawn.filter((s) => s.key === focus);
  return (
    <div className="relative">
      <svg
        className="block w-full overflow-visible"
        viewBox={`0 0 ${W} ${H}`}
        height={H}
        preserveAspectRatio="none"
        role="img"
        aria-label={`${title}, ${RANGE_WORDS[range]}. ${plot.latest}`}
      >
        <path data-chart="grid" d={plot.grid} />
        {plot.drawn.map(
          (s) =>
            s.area && (
              <path
                key={`area-${s.key}`}
                data-chart="area"
                className={toneText[s.tone]}
                d={s.area}
              />
            )
        )}
        {plot.drawn.map(
          (s) =>
            s.bars && (
              <path
                key={`bars-${s.key}`}
                data-chart="bars"
                className={toneText[s.tone]}
                d={s.bars}
              />
            )
        )}
        {lines.map(
          (s) =>
            s.line && (
              <path
                key={`line-${s.key}`}
                data-chart="line"
                data-thin={
                  focus !== undefined && s.key !== focus ? "" : undefined
                }
                className={lineClass(s, focus)}
                d={s.line}
              />
            )
        )}
        {plot.limitD && <path data-chart="limit" d={plot.limitD} />}
        {plot.deployD && <path data-chart="deploy" d={plot.deployD} />}
        <path data-chart="base" d={plot.base} />
      </svg>
      {t != null && <Cursor at={plot.x(t) / W} />}
      {t != null &&
        dotted.map((s) => {
          const v = s.values.get(t);
          return v == null ? null : (
            <Dot
              key={s.key}
              x={plot.x(t) / W}
              y={plot.y(v) / H}
              tone={focus === undefined ? toneText[s.tone] : toneText.green}
            />
          );
        })}
      {limit && <LimitLabel top={plot.limitTop} label={limit} />}
      <HoverLayer plot={plot} title={title} />
      {plot.empty && (
        <p className="absolute inset-0 flex items-center justify-center text-xs text-ink-muted">
          No data in this range.
        </p>
      )}
    </div>
  );
};
