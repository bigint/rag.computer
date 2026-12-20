import {
  type ChartTone,
  formatAxis,
  formatValue,
  niceMax,
  RANGE_MS,
  type Range,
  toneAt,
  type Unit,
  xLabels
} from "./format";
import { percent } from "./vars";

export type Point = [number, number | null];

export type ChartSeries = {
  key: string;
  label: string;
  points: readonly Point[];
  tone?: ChartTone;
};

export type ChartDeploy = {
  at: number;
  label: string;
};

export type ChartKind = "area" | "line" | "bars";

export const W = 600;
export const NO_DEPLOYS: readonly ChartDeploy[] = [];
const MAX_SLOTS = 400;

type Drawn = {
  key: string;
  label: string;
  tone: ChartTone;
  values: Map<number, number | null>;
  line: string;
  area: string;
  bars: string;
};

type Mark = {
  label: string;
  t: number;
  at: number;
};

const f1 = (n: number) => n.toFixed(1);

const readSeries = (shown: readonly ChartSeries[]) => {
  const read = shown.map((s) => {
    const values = new Map<number, number | null>();
    for (const [t, v] of s.points) {
      values.set(t * 1000, v != null && Number.isFinite(v) ? v : null);
    }
    return values;
  });
  const times = [...new Set(read.flatMap((m) => [...m.keys()]))].sort(
    (a, b) => a - b
  );
  return { read, times };
};

const slotCount = (kind: ChartKind, times: number[], span: number) => {
  let step = Number.POSITIVE_INFINITY;
  for (let i = 1; i < times.length; i++) {
    const a = times[i - 1];
    const b = times[i];
    if (a !== undefined && b !== undefined && b > a) {
      step = Math.min(step, b - a);
    }
  }
  return kind === "bars"
    ? Number.isFinite(step)
      ? Math.min(Math.round(span / step) + 1, MAX_SLOTS)
      : Math.max(times.length, 1)
    : 0;
};

const peakOf = (kind: ChartKind, read: Map<number, number | null>[]) => {
  const stacks = new Map<number, number>();
  let peak = 0;
  read.forEach((values) => {
    for (const [t, v] of values) {
      if (v == null) continue;
      if (kind === "bars") {
        const total = (stacks.get(t) ?? 0) + Math.max(v, 0);
        stacks.set(t, total);
        peak = Math.max(peak, total);
      } else {
        peak = Math.max(peak, v);
      }
    }
  });
  return peak;
};

type Scale = {
  kind: ChartKind;
  H: number;
  slot: number;
  times: number[];
  below: Map<number, number>;
  x: (t: number) => number;
  y: (v: number) => number;
};

const barsPath = (values: Map<number, number | null>, sc: Scale) => {
  const { slot, below, x, y } = sc;
  let bars = "";
  const width = slot * 0.68;
  for (const [t, v] of values) {
    if (v == null || v <= 0) continue;
    const base = below.get(t) ?? 0;
    below.set(t, base + v);
    const h = y(base) - y(base + v);
    if (h > 0.2) {
      bars += `M${f1(x(t) - width / 2)} ${f1(y(base + v))}h${f1(width)}v${f1(h)}h-${f1(width)}Z`;
    }
  }
  return bars;
};

const linePaths = (values: Map<number, number | null>, sc: Scale) => {
  const { H, times, x, y } = sc;
  let line = "";
  let area = "";
  let first: number | null = null;
  let last: number | null = null;
  let segment = "";
  const close = () => {
    if (first != null && last != null && last > first) {
      area += `${segment}L${f1(x(last))} ${H}L${f1(x(first))} ${H}Z`;
    }
    if (first != null && first === last) line += "h0.01";
    first = null;
    last = null;
    segment = "";
  };
  for (const t of times) {
    if (!values.has(t)) continue;
    const v = values.get(t);
    if (v == null) {
      close();
      continue;
    }
    const move = `${segment ? "L" : "M"}${f1(x(t))} ${f1(y(v))}`;
    segment += move;
    line += move;
    first ??= t;
    last = t;
  }
  close();
  return { line, area };
};

const drawSeries = (
  s: ChartSeries,
  si: number,
  read: Map<number, number | null>[],
  sc: Scale
): Drawn => {
  const values = read[si] ?? new Map<number, number | null>();
  const tone = s.tone ?? toneAt(si);
  let line = "";
  let area = "";
  let bars = "";
  if (sc.kind === "bars") {
    bars = barsPath(values, sc);
  } else {
    ({ line, area } = linePaths(values, sc));
    const shaded = sc.kind === "area" && /^([1-4]|green)$/.test(tone);
    if (!shaded) area = "";
  }
  return { key: s.key, label: s.label, tone, values, line, area, bars };
};

const deployMarks = (
  deploys: readonly ChartDeploy[],
  start: number,
  end: number,
  x: (t: number) => number
): Mark[] =>
  deploys
    .map((d) => ({ d, t: d.at * 1000 }))
    .filter((m) => m.t >= start && m.t <= end)
    .sort((a, b) => a.t - b.t)
    .map(({ d, t }) => ({
      label: d.label,
      t,
      at: x(t) / W
    }));

export const latestOf = (s: Drawn, times: readonly number[]) => {
  for (let i = times.length - 1; i >= 0; i--) {
    const v = s.values.get(times[i] ?? Number.NaN);
    if (v != null) return v;
  }
  return null;
};

export const draw = ({
  kind,
  series,
  deploys,
  unit,
  max,
  limit,
  height: H,
  range,
  from,
  to,
  now,
  cap
}: {
  kind: ChartKind;
  series: readonly ChartSeries[];
  deploys: readonly ChartDeploy[];
  unit: Unit;
  max?: number;
  limit?: { value: number; label: string };
  height: number;
  range: Range;
  from?: number;
  to?: number;
  now: number;
  cap: number;
}) => {
  const shown = series.slice(0, cap);
  const { read, times } = readSeries(shown);

  const end = times[times.length - 1] ?? (to != null ? to * 1000 : now);
  const start =
    from != null ? from * 1000 : (times[0] ?? end - RANGE_MS[range]);
  const span = end > start ? end - start : RANGE_MS[range];

  const slots = slotCount(kind, times, span);
  const slot = slots ? W / slots : 0;
  const x = (t: number) => slot / 2 + ((t - start) / span) * (W - slot);

  let peak = peakOf(kind, read);
  if (limit) peak = Math.max(peak, limit.value);
  const top = max != null && max > 0 ? max : niceMax(peak, unit);
  const y = (v: number) => H - Math.min(Math.max(v / top, 0), 1) * H;

  const below = new Map<number, number>();
  const sc: Scale = { kind, H, slot, times, below, x, y };
  const drawn: Drawn[] = shown.map((s, si) => drawSeries(s, si, read, sc));

  const marks = deployMarks(deploys, start, end, x);

  const limitAt = limit ? Math.min(Math.max(limit.value / top, 0), 1) : null;
  const latest = drawn.flatMap((s) => {
    const v = latestOf(s, times);
    return v == null ? [] : [`${s.label} ${formatValue(v, unit)}`];
  });
  return {
    x,
    y,
    times,
    drawn,
    marks,
    empty: drawn.every((s) => [...s.values.values()].every((v) => v == null)),
    grid: `M0 0H${W}M0 ${f1(H / 2)}H${W}`,
    base: `M0 ${H}H${W}`,
    deployD: marks.map((m) => `M${f1(m.at * W)} 0V${H}`).join(""),
    limitD: limitAt == null ? "" : `M0 ${f1(H - limitAt * H)}H${W}`,
    limitTop: limitAt == null ? "0%" : percent(1 - limitAt),
    ticks: [formatAxis(top, unit), formatAxis(top / 2, unit), "0"],
    xs: xLabels(start, end, range, now),
    latest: latest.length ? `Latest: ${latest.join(", ")}.` : "No data."
  };
};

export type Plot = ReturnType<typeof draw>;
