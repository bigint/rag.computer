import { Icon, type IconName } from "@/components/icon";
import { cx } from "@/lib/cx";

export const IconButton = ({
  icon,
  label,
  dense = false,
  danger = false,
  className,
  ...props
}: {
  icon: IconName;
  label: string;
  dense?: boolean;
  danger?: boolean;
  className?: string;
} & Omit<React.ComponentProps<"button">, "children" | "aria-label">) => {
  return (
    <button
      type="button"
      {...props}
      aria-label={label}
      data-tooltip={label}
      className={cx(
        "inline-flex shrink-0 cursor-pointer items-center justify-center rounded-md border-0 bg-transparent transition-colors duration-100 disabled:pointer-events-none disabled:opacity-50 icons:size-4",
        danger
          ? "text-bad hover:bg-bad-soft"
          : "text-ink-muted hover:bg-raised hover:text-ink",
        dense ? "size-7" : "size-8",
        className
      )}
    >
      <Icon name={icon} />
    </button>
  );
};
