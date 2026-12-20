import { clock, clockUtc, sameDay, shortDate, weekday } from "@/lib/time";

export type Range = "1h" | "6h" | "24h" | "7d" | "30d";
export const RANGES: Range[] = ["1h", "6h", "24h", "7d", "30d"];

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

export const RANGE_MS: Record<Range, number> = {
  "1h": HOUR,
  "6h": 6 * HOUR,
  "24h": DAY,
  "7d": 7 * DAY,
  "30d": 30 * DAY
};

export const RANGE_NOTE: Record<Range, string> = {
  "1h": "Last hour, one point every 30 s",
  "6h": "Last 6 hours, one point every 3 min",
  "24h": "Last 24 hours, one point every 12 min",
  "7d": "Last 7 days, hourly",
  "30d": "Last 30 days, one point every 6 hours"
};

export const RANGE_WORDS: Record<Range, string> = {
  "1h": "last hour",
  "6h": "last 6 hours",
  "24h": "last 24 hours",
  "7d": "last 7 days",
  "30d": "last 30 days"
};

export const isRange = (value: unknown): value is Range => {
  return typeof value === "string" && (RANGES as string[]).includes(value);
};

export type Unit =
  "cores" | "percent" | "bytes" | "bytes/s" | "req/min" | "ms" | "count";

export type ChartTone =
  | "1"
  | "2"
  | "3"
  | "4"
  | "green"
  | "blue"
  | "ok"
  | "warn"
  | "bad"
  | "mute"
  | "line";

export const toneAt = (index: number): ChartTone =>
  (["1", "2", "3", "4"] as const)[index % 4] ?? "1";

export const toneText: Record<ChartTone, string> = {
  "1": "text-chart-1",
  "2": "text-chart-2",
  "3": "text-chart-3",
  "4": "text-chart-4",
  green: "text-chart-green",
  blue: "text-chart-blue",
  ok: "text-ok",
  warn: "text-warn",
  bad: "text-bad",
  mute: "text-mute",
  line: "text-line-strong"
};

export const toneBg: Record<ChartTone, string> = {
  "1": "bg-chart-1",
  "2": "bg-chart-2",
  "3": "bg-chart-3",
  "4": "bg-chart-4",
  green: "bg-chart-green",
  blue: "bg-chart-blue",
  ok: "bg-ok",
  warn: "bg-warn",
  bad: "bg-bad",
  mute: "bg-mute",
  line: "bg-line-strong"
};

const trim = (text: string): string => {
  return text.includes(".") ? text.replace(/\.?0+$/, "") : text;
};

const fixed = (n: number): string => {
  const a = Math.abs(n);
  return trim(n.toFixed(a < 10 ? 2 : a < 100 ? 1 : 0));
};

const SUFFIXES = ["", "k", "M", "B"];

const compact = (v: number): string => {
  let n = v;
  let i = 0;
  while (i < SUFFIXES.length - 1 && Math.abs(n) >= 1000) {
    n /= 1000;
    i++;
  }
  let text =
    i > 0
      ? fixed(n)
      : Math.abs(n) < 10
        ? trim(n.toFixed(1))
        : `${Math.round(n)}`;
  if (Math.abs(Number(text)) >= 1000 && i < SUFFIXES.length - 1) {
    i++;
    text = fixed(n / 1000);
  }
  return `${text}${SUFFIXES[i]}`;
};

const BYTE_UNITS = ["B", "KB", "MB", "GB", "TB", "PB"];

const byteStep = (v: number): number => {
  let step = 0;
  let a = Math.abs(v);
  while (a >= 1024 && step < BYTE_UNITS.length - 1) {
    a /= 1024;
    step++;
  }
  return step;
};

const bytes = (v: number, whole: boolean): string => {
  const step = byteStep(v);
  const n = v / 1024 ** step;
  const text =
    step === 0 || whole || Math.abs(n) >= 100
      ? String(Math.round(n))
      : trim(n.toFixed(1));
  return `${text} ${BYTE_UNITS[step]}`;
};

const percent = (v: number): string => {
  const a = Math.abs(v);
  if (a === 0) return "0%";
  if (a < 1) return `${trim(v.toFixed(2))}%`;
  if (a < 10) return `${trim(v.toFixed(1))}%`;
  if (a >= 99 && a < 100) return `${trim(v.toFixed(2))}%`;
  return `${Math.round(v)}%`;
};

export const formatMs = (v: number): string => {
  const a = Math.abs(v);
  if (a < 1) return `${trim(v.toFixed(1))} ms`;
  if (a < 1000) return `${Math.round(v)} ms`;
  return `${trim((v / 1000).toFixed(2))} s`;
};

export const formatValue = (
  v: number | null | undefined,
  unit: Unit
): string => {
  if (v == null || !Number.isFinite(v)) return "—";
  switch (unit) {
    case "cores":
      return `${fixed(v)} ${v === 1 ? "core" : "cores"}`;
    case "percent":
      return percent(v);
    case "bytes":
      return bytes(v, false);
    case "bytes/s":
      return `${bytes(v, false)}/s`;
    case "req/min":
      return `${compact(v)}/min`;
    case "ms":
      return formatMs(v);
    case "count":
      return compact(v);
  }
};

const tickNumber = (v: number): string => {
  return Math.abs(v) >= 100
    ? String(Math.round(v))
    : String(Number(v.toPrecision(3)));
};

export const formatAxis = (v: number, unit: Unit): string => {
  if (v === 0) return "0";
  switch (unit) {
    case "cores":
      return tickNumber(v);
    case "percent":
      return `${tickNumber(v)}%`;
    case "bytes":
      return bytes(v, true);
    case "bytes/s":
      return `${bytes(v, true)}/s`;
    case "ms":
      return formatMs(v);
    case "req/min":
    case "count":
      return Math.abs(v) < 1000 ? tickNumber(v) : compact(v);
  }
};

const NICE = [1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10];

const FLOOR: Partial<Record<Unit, number>> = {
  bytes: 1024,
  "bytes/s": 1024,
  ms: 10
};

export const niceMax = (raw: number, unit: Unit): number => {
  if (!Number.isFinite(raw)) return unit === "percent" ? 100 : 1;
  const peak = Math.max(raw, FLOOR[unit] ?? 0);
  if (!(peak > 0)) return unit === "percent" ? 100 : 1;
  if (unit === "percent" && peak <= 100 && peak > 50) return 100;
  const base =
    unit === "bytes" || unit === "bytes/s" ? 1024 ** byteStep(peak) : 1;
  const v = peak / base;
  const pow = 10 ** Math.floor(Math.log10(v));
  const step = NICE.find((m) => m * pow >= v) ?? 10;
  return step * pow * base;
};

const long = (range: Range) => range === "7d" || range === "30d";

export const xLabels = (
  from: number,
  to: number,
  range: Range,
  now: number
): string[] => {
  const span = to - from;
  const times = [0, 0.25, 0.5, 0.75, 1].map((f) => new Date(from + f * span));
  const live = Math.abs(now - to) <= Math.max(span * 0.05, MINUTE);
  return times.map((d, i) => {
    if (i === 4 && live) return long(range) ? "today" : "now";
    if (long(range)) return shortDate(d);
    if (range !== "24h") return clock(d);
    const previous = times[i - 1];
    return i === 0 || (previous && !sameDay(previous, d))
      ? `${weekday(d)} ${clock(d)}`
      : clock(d);
  });
};

export const readoutTime = (t: number, range: Range): string => {
  const d = new Date(t);
  return long(range)
    ? `${shortDate(d)} ${clockUtc(d)}`
    : `${weekday(d)} ${clockUtc(d)}`;
};

export type Better = "up" | "down" | "none";
export type DeltaTone = "good" | "bad" | "flat";
export type Delta = {
  text: string;
  tone: DeltaTone;
};

export const deltaOf = (
  value: number | null | undefined,
  previous: number | null | undefined,
  {
    unit,
    better = "none",
    relative = false
  }: { unit: Unit; better?: Better; relative?: boolean }
): Delta | undefined => {
  if (value == null || previous == null) return undefined;
  if (!Number.isFinite(value) || !Number.isFinite(previous)) return undefined;
  const diff = value - previous;
  const sign = diff < 0 ? "−" : "+";
  let size: string;
  if (relative) {
    if (previous === 0) return undefined;
    const share = Math.round((Math.abs(diff) / Math.abs(previous)) * 100);
    size = share === 0 ? "" : `${share}%`;
  } else if (unit === "percent") {
    const points = trim(Math.abs(diff).toFixed(Math.abs(diff) < 10 ? 1 : 0));
    size = Number(points) === 0 ? "" : `${points} pt`;
  } else {
    const shown = formatValue(Math.abs(diff), unit);
    size = shown === formatValue(0, unit) ? "" : shown;
  }
  if (!size) return { text: "flat", tone: "flat" };
  const tone: DeltaTone =
    better === "none"
      ? "flat"
      : diff > 0 === (better === "up")
        ? "good"
        : "bad";
  return { text: `${sign}${size}`, tone };
};
