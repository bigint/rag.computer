import { cx } from "@/lib/cx";

export const TableWrap = ({
  flush = false,
  children
}: {
  flush?: boolean;
  children: React.ReactNode;
}) => {
  return (
    <div
      className={cx(
        "relative overflow-x-auto",
        flush
          ? "first:rounded-t-[calc(var(--radius-card)-1px)] last:rounded-b-[calc(var(--radius-card)-1px)]"
          : "rounded-card border border-line"
      )}
    >
      {children}
    </div>
  );
};

export const Table = ({
  className,
  ...props
}: {
  className?: string;
} & React.ComponentProps<"table">) => {
  return (
    <table
      className={cx(
        "text-sm cells:border-t cells:border-line cells:px-3 cells:py-2 cells:align-middle body-cells:text-ink-muted head-cells:border-t-0 head-cells:bg-surface head-cells:text-xs head-cells:font-medium head-cells:whitespace-nowrap head-cells:text-ink-muted row-heads:font-medium row-heads:text-ink body-rows:hover:bg-surface",
        className
      )}
      {...props}
    />
  );
};

export const EmptyRow = ({
  columns,
  children
}: {
  columns: number;
  children: React.ReactNode;
}) => {
  return (
    <tr>
      <td colSpan={columns}>
        <div className="py-4 text-center text-ink-muted">{children}</div>
      </td>
    </tr>
  );
};
