import { cx } from "@/lib/cx";
import { type ChartTone, toneBg } from "./format";
import { percent, useVars } from "./vars";

const level = (share: number | null): "warn" | "bad" | null => {
  if (share == null) return null;
  return share >= 0.9 ? "bad" : share >= 0.75 ? "warn" : null;
};

export const Meter = ({
  value,
  max,
  tone = "1",
  className
}: {
  value: number | null;
  max: number;
  tone?: ChartTone | "level";
  className: string;
}) => {
  const share = value != null && max > 0 ? value / max : null;
  const fill = useVars<HTMLSpanElement>({ "--share": percent(share ?? 0) });
  const shown = tone === "level" ? (level(share) ?? "1") : tone;
  return (
    <span
      className={cx(
        "block h-1.5 overflow-hidden rounded-full bg-raised",
        className
      )}
      aria-hidden="true"
    >
      <span
        ref={fill}
        className={cx(
          "block h-full w-(--share,0%) rounded-full motion-safe:transition-all motion-safe:duration-400 motion-safe:ease-out",
          toneBg[shown]
        )}
      ></span>
    </span>
  );
};
