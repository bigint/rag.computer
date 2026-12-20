import type { Point } from "@/components/charts/draw";
import type { Range } from "@/components/charts/format";

const HOUR = 3_600_000;
const DAY = 24 * HOUR;

export type Span = {
  from: number;
  to: number;
  step: number;
  range: Range;
};

export const spanOf = (
  days: number,
  hourly = false,
  now = Date.now()
): Span => {
  const step = hourly ? HOUR : DAY;
  const to = Math.floor(now / step) * step;
  const count = hourly ? days * 24 : Math.max(days, 1);
  return {
    from: (to - (count - 1) * step) / 1000,
    to: to / 1000,
    step,
    range: hourly ? "24h" : days <= 7 ? "7d" : "30d"
  };
};

export const bucketPoints = <T>(
  rows: readonly T[],
  span: Span,
  dateOf: (row: T) => string,
  readValue: (row: T) => number | null,
  fill: number | null = 0
): Point[] => {
  const byBucket = new Map<number, number | null>();
  for (const row of rows) {
    const t = new Date(dateOf(row)).getTime();
    byBucket.set(Math.floor(t / span.step) * span.step, readValue(row));
  }
  const points: Point[] = [];
  for (let t = span.from * 1000; t <= span.to * 1000; t += span.step) {
    points.push([t / 1000, byBucket.has(t) ? (byBucket.get(t) ?? null) : fill]);
  }
  return points;
};
