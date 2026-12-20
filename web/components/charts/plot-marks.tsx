import { cx } from "@/lib/cx";
import { percent, useVars } from "./vars";

export const Cursor = ({ at }: { at: number }) => {
  const ref = useVars<HTMLSpanElement>({ "--x": percent(at) });
  return (
    <span
      ref={ref}
      className="pointer-events-none absolute inset-y-0 left-(--x) border-l border-ink-subtle"
      aria-hidden="true"
    />
  );
};

export const Dot = ({ x, y, tone }: { x: number; y: number; tone: string }) => {
  const ref = useVars<HTMLSpanElement>({
    "--x": percent(x),
    "--y": percent(y)
  });
  return (
    <span
      ref={ref}
      className={cx(
        "pointer-events-none absolute top-(--y) left-(--x) size-2 -translate-1/2 rounded-full border-[1.5px] border-canvas bg-current",
        tone
      )}
      aria-hidden="true"
    />
  );
};

export const LimitLabel = ({ top, label }: { top: string; label: string }) => {
  const ref = useVars<HTMLSpanElement>({ "--limit": top });
  return (
    <span
      ref={ref}
      className="pointer-events-none absolute top-(--limit) left-1 -translate-y-full text-2xs text-ink-muted"
    >
      {label}
    </span>
  );
};
