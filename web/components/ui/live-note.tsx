import { cx } from "@/lib/cx";

export type LiveTone = "stopped" | "quiet";

export const LiveNote = ({
  tone,
  children
}: {
  tone: LiveTone;
  children: React.ReactNode;
}) => {
  return (
    <span
      className={cx(
        "text-xs",
        tone === "stopped" ? "text-warn" : "text-ink-muted"
      )}
      role="status"
    >
      {children}
    </span>
  );
};
