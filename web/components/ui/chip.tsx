import { cx } from "@/lib/cx";
import { dotClass } from "./status";
import type { Tone } from "./tone";

export const chipClass = (interactive = false): string => {
  return cx(
    "inline-flex h-7 max-w-full items-center gap-1.5 rounded-full border border-line bg-canvas px-2.5 text-control whitespace-nowrap text-ink-muted icons:size-3.5",
    interactive &&
      "cursor-pointer hover:bg-surface hover:text-ink aria-pressed:border-accent/40 aria-pressed:bg-accent-soft aria-pressed:text-accent-strong"
  );
};

export const Chip = ({
  tone,
  count,
  pressed,
  onClick,
  children
}: {
  tone?: Tone;
  count?: number;
  pressed?: boolean;
  onClick?: () => void;
  children: React.ReactNode;
}) => {
  const body = (
    <>
      {tone && <span className={dotClass(tone)} aria-hidden="true" />}
      <span className="truncate">{children}</span>
      {count !== undefined && <b className="font-semibold text-ink">{count}</b>}
    </>
  );
  if (onClick) {
    return (
      <button
        type="button"
        className={chipClass(true)}
        aria-pressed={pressed}
        onClick={onClick}
      >
        {body}
      </button>
    );
  }
  return <span className={chipClass()}>{body}</span>;
};
