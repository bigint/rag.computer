import { cx } from "@/lib/cx";

export const Facts = ({
  className,
  ...props
}: {
  className?: string;
} & React.ComponentProps<"dl">) => {
  return (
    <dl
      className={cx(
        "grid grid-cols-facts gap-x-6 gap-y-2 text-sm terms:text-ink-muted defs:min-w-0 defs:wrap-anywhere",
        className
      )}
      {...props}
    />
  );
};
