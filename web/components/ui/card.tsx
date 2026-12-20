import { cx } from "@/lib/cx";

export const Card = ({
  as: Root = "div",
  danger = false,
  className,
  ...props
}: {
  as?: "div" | "section";
  danger?: boolean;
  className?: string;
} & React.ComponentProps<"div">) => {
  return (
    <Root
      className={cx(
        "rounded-card border bg-canvas",
        danger ? "border-bad-line" : "border-line",
        className
      )}
      {...props}
    />
  );
};

export const CardHeader = ({
  title,
  as: Heading = "h2",
  id,
  children
}: {
  title?: React.ReactNode;
  as?: "h2" | "h3";
  id?: string;
  children?: React.ReactNode;
}) => {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line px-4 py-2.5 font-medium">
      {title !== undefined && (
        <Heading
          id={id}
          className="inline-flex min-w-0 items-center gap-2 text-sm font-semibold text-ink"
        >
          {title}
        </Heading>
      )}
      {children}
    </div>
  );
};

export const CardBody = ({ children }: { children: React.ReactNode }) => {
  return <div className="flex flex-col gap-4 p-4">{children}</div>;
};

export const CardFooter = ({
  action,
  children
}: {
  action?: React.ReactNode;
  children?: React.ReactNode;
}) => {
  return (
    <div className="flex flex-wrap items-center gap-3 border-t border-line px-4 py-2.5 text-xs text-ink-muted">
      <div className="min-w-0">{children}</div>
      {action && (
        <div className="ms-auto flex items-center gap-2">{action}</div>
      )}
    </div>
  );
};
