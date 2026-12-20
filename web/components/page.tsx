import { Icon, type IconName } from "@/components/icon";
import { badgeClass } from "@/components/ui/badge";
import type { Tone } from "@/components/ui/tone";
import { cx } from "@/lib/cx";
import { longTime, timeAgoInWords } from "@/lib/time";

export const PageHeader = ({
  title,
  icon,
  mono = false,
  badge,
  meta,
  children
}: {
  title: string;
  icon?: IconName;
  mono?: boolean;
  badge?: React.ReactNode;
  meta?: React.ReactNode;
  children?: React.ReactNode;
}) => {
  return (
    <header className="flex flex-wrap items-start gap-x-4 gap-y-3">
      <div className="flex min-w-0 flex-1 basis-80 flex-col gap-1.5">
        <div className="flex flex-wrap items-center gap-2.5">
          {icon && (
            <span
              className="grid size-9 shrink-0 place-items-center rounded-lg bg-raised text-ink-muted"
              aria-hidden="true"
            >
              <Icon name={icon} size={18} />
            </span>
          )}
          <PageTitle mono={mono}>{title}</PageTitle>
          {badge}
        </div>
        {meta && (
          <div className="flex flex-wrap items-center gap-x-3.5 gap-y-1 text-ink-muted [&_a]:text-accent [&_a]:underline [&_a]:decoration-ink-subtle [&_a]:underline-offset-2 [&_a:hover]:decoration-current">
            {meta}
          </div>
        )}
      </div>
      {children && (
        <div className="flex flex-wrap items-center gap-2">{children}</div>
      )}
    </header>
  );
};

export const PageTitle = ({
  mono = false,
  children
}: {
  mono?: boolean;
  children: React.ReactNode;
}) => {
  return (
    <h1
      className={cx(
        "text-lg/7 font-semibold tracking-tight",
        mono && "font-mono wrap-anywhere"
      )}
    >
      {children}
    </h1>
  );
};

export const Section = (
  props: Omit<React.ComponentProps<"section">, "className">
) => {
  return <section {...props} className="flex flex-col gap-2.5" />;
};

export const SectionHeader = ({ children }: { children: React.ReactNode }) => {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      {children}
    </div>
  );
};

export const SectionTitle = ({
  id,
  children
}: {
  id: string;
  children: React.ReactNode;
}) => {
  return (
    <h2 id={id} className="text-sm font-semibold">
      {children}
    </h2>
  );
};

export const Badge = ({
  tone,
  mono,
  children
}: {
  tone?: Tone;
  mono?: boolean;
  children: React.ReactNode;
}) => {
  return <span className={badgeClass(tone, mono)}>{children}</span>;
};

export const EmptyState = ({
  title,
  icon,
  action,
  children
}: {
  title: string;
  icon: IconName;
  action?: React.ReactNode;
  children?: React.ReactNode;
}) => {
  return (
    <div className="rounded-card border border-dashed border-line px-6 py-10">
      <Empty title={title} icon={icon} action={action}>
        {children}
      </Empty>
    </div>
  );
};

export const EmptyPage = ({
  title,
  icon,
  action,
  children
}: {
  title: string;
  icon: IconName;
  action: React.ReactNode;
  children?: React.ReactNode;
}) => {
  return (
    <div className="pt-16">
      <Empty title={title} icon={icon} action={action} heading>
        {children}
      </Empty>
    </div>
  );
};

export const Empty = ({
  title,
  icon,
  action,
  heading = false,
  children
}: {
  title: string;
  icon: IconName;
  action?: React.ReactNode;
  heading?: boolean;
  children?: React.ReactNode;
}) => {
  const Title = heading ? "h1" : "p";
  return (
    <div className="mx-auto flex max-w-md flex-col items-center gap-4 text-center">
      <span className="grid size-12 place-items-center rounded-lg border border-line text-ink-muted">
        <Icon name={icon} size={22} />
      </span>
      <div className="flex flex-col gap-1">
        <Title className="text-lg font-semibold text-ink">{title}</Title>
        {children && <div className="text-ink-muted">{children}</div>}
      </div>
      {action}
    </div>
  );
};

export const TimeAgo = ({ time }: { time: string | null | undefined }) => {
  const date = time ? new Date(time) : null;
  if (!date || Number.isNaN(date.getTime())) {
    return <span className="text-ink-muted">never</span>;
  }
  const ago = `${timeAgoInWords(date, new Date())} ago`;
  const full = longTime(date);
  return (
    <time
      dateTime={date.toISOString().replace(/\.\d{3}Z$/, "Z")}
      data-tooltip={full}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: focus is how a keyboard reads the full time
      tabIndex={0}
    >
      {ago}
    </time>
  );
};
