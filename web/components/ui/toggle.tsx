import { cx } from "@/lib/cx";

export const Toggle = ({
  on,
  label,
  disabled,
  onChange
}: {
  on: boolean;
  label: string;
  disabled?: boolean;
  onChange: (on: boolean) => void;
}) => {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!on)}
      className={cx(
        "relative inline-flex h-5 w-9 shrink-0 items-center rounded-full ring-1 ring-inset transition-colors disabled:opacity-50",
        on ? "bg-ok ring-ok" : "bg-raised ring-line-strong"
      )}
    >
      <span
        className={cx(
          "size-4 rounded-full bg-thumb shadow-xs transition-transform",
          on ? "translate-x-4.5" : "translate-x-0.5"
        )}
      />
    </button>
  );
};
