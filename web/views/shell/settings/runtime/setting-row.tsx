import { FieldErrors } from "@/components/form-errors";
import { Badge } from "@/components/page";
import { Button } from "@/components/ui/button";
import type { SettingSpec, SettingValue } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { controlId, SettingControl } from "./setting-control";
import { type Draft, rangeOf, shownDefault } from "./values";

const SourceBadge = ({ value }: { value: SettingValue | undefined }) => {
  if (value?.source === "database") return <Badge>Changed</Badge>;
  if (value?.source === "bootstrap") return <Badge>From environment</Badge>;
  return null;
};

const hintOf = (spec: SettingSpec): string => {
  const range = rangeOf(spec);
  const fallback = shownDefault(spec);
  return [
    range && `From ${range}.`,
    fallback !== null && `Default ${fallback}.`
  ]
    .filter(Boolean)
    .join(" ");
};

export const SettingRow = ({
  spec,
  value,
  draft,
  dirty,
  errors,
  busy,
  onChange,
  onReset
}: {
  spec: SettingSpec;
  value: SettingValue | undefined;
  draft: Draft;
  dirty: boolean;
  errors?: Record<string, string[]>;
  busy: boolean;
  onChange: (draft: Draft) => void;
  onReset: () => void;
}) => {
  const id = controlId(spec.key);
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const failing = Boolean(errors?.[spec.key]?.length);
  const stored = value?.source === "database";
  const hint = hintOf(spec);
  return (
    <div
      className={cx(
        "grid gap-x-6 gap-y-2 border-t border-line px-4 py-3 first:border-t-0 md:grid-cols-[minmax(0,1fr)_minmax(0,22rem)]",
        dirty && "bg-surface"
      )}
    >
      <div className="flex min-w-0 flex-col gap-0.5">
        <div className="flex flex-wrap items-center gap-2">
          {spec.kind === "bool" ? (
            <span className="font-medium text-ink">{spec.label}</span>
          ) : (
            <label htmlFor={id} className="font-medium text-ink">
              {spec.label}
            </label>
          )}
          <SourceBadge value={value} />
          {spec.kind === "secret" && value?.has_value && (
            <Badge tone="ok">Saved</Badge>
          )}
        </div>
        <p id={hintId} className="text-xs text-ink-muted">
          {spec.description} {hint}
        </p>
        <code className="text-2xs text-ink-faint">{spec.key}</code>
      </div>
      <div className="flex min-w-0 flex-col items-start gap-1.5 md:items-end">
        <div className="flex w-full flex-wrap items-center gap-2 md:justify-end">
          <SettingControl
            spec={spec}
            value={value}
            draft={draft}
            invalid={failing}
            describedBy={failing ? `${hintId} ${errorId}` : hintId}
            onChange={onChange}
          />
          {stored && (
            <Button
              type="button"
              variant="plain"
              size="small"
              disabled={busy}
              onClick={onReset}
              data-tooltip={
                spec.kind === "secret"
                  ? "Remove the saved value"
                  : "Go back to the default"
              }
            >
              {spec.kind === "secret" ? "Clear" : "Reset"}
            </Button>
          )}
        </div>
        <FieldErrors errors={errors} name={spec.key} id={errorId} />
      </div>
    </div>
  );
};
