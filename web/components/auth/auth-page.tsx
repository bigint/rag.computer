import { Icon } from "@/components/icon";
import { Card } from "@/components/ui/card";
import { cx } from "@/lib/cx";
import { versionLabel } from "@/lib/text";

export const AuthPage = ({
  title,
  intro,
  wide,
  version,
  children
}: {
  title: string;
  intro: React.ReactNode;
  wide?: boolean;
  version: string;
  children: React.ReactNode;
}) => {
  return (
    <div
      className={cx(
        "flex w-full flex-col gap-5",
        wide ? "max-w-110" : "max-w-100"
      )}
    >
      <div className="flex flex-col items-center gap-3 text-center">
        <span className="inline-flex items-center gap-2.5 font-semibold">
          <Icon name="logo" className="text-accent" size={32} /> bigRAG
        </span>
        <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
        <p className="text-xs text-ink-muted">{intro}</p>
      </div>
      {children}
      <p className="text-center text-xs text-ink-muted">
        bigRAG {versionLabel(version)}
      </p>
    </div>
  );
};

export const AuthCard = ({
  label,
  children
}: {
  label: string;
  children: React.ReactNode;
}) => {
  return (
    <Card as="section" aria-label={label} className="flex flex-col gap-4.5 p-6">
      {children}
    </Card>
  );
};

export const Steps = ({
  steps,
  current
}: {
  steps: readonly string[];
  current: number;
}) => {
  return (
    <ol className="grid grid-cols-3 gap-x-2 gap-y-3" aria-label="Setup steps">
      {steps.map((label, i) => (
        <li
          key={label}
          className="flex min-w-0 flex-col gap-1.5"
          aria-current={i === current ? "step" : undefined}
        >
          <span
            className={cx(
              "block h-1 rounded-full",
              i <= current ? "bg-accent" : "bg-line-strong"
            )}
          />
          <span
            className={cx(
              "inline-flex items-center gap-1.5 text-xs",
              i === current ? "font-semibold" : "font-medium text-ink-muted"
            )}
          >
            <span
              className={cx(
                "inline-flex size-4.5 shrink-0 items-center justify-center rounded-full text-2xs",
                i <= current
                  ? "bg-accent text-accent-ink"
                  : "bg-raised text-ink-muted"
              )}
            >
              {i < current ? <Icon name="check" size={11} /> : i + 1}
            </span>
            {label}
          </span>
        </li>
      ))}
    </ol>
  );
};
