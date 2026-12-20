import { cx } from "@/lib/cx";

export const Truncate = ({
  text,
  lines = 1,
  mono = false,
  className
}: {
  text: string;
  lines?: 1 | 2;
  mono?: boolean;
  className?: string;
}) => {
  return (
    <span
      className={cx(
        "block min-w-0",
        lines === 1 ? "truncate" : "line-clamp-2",
        mono && "font-mono",
        className
      )}
      data-tooltip={text}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: focus is how a keyboard reads the cut-off text
      tabIndex={0}
    >
      {text}
    </span>
  );
};

export const NoValue = ({ label = "None" }: { label?: string }) => {
  return (
    <span className="text-ink-muted">
      <span aria-hidden="true">—</span>
      <span className="sr-only">{label}</span>
    </span>
  );
};
