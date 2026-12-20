import type { JsonValue } from "@/lib/api/types";
import { cx } from "@/lib/cx";

export type JsonObject = { [key in string]: JsonValue };

export type ParsedJson =
  { ok: true; value: JsonObject | undefined } | { ok: false; problem: string };

export const parseJsonObject = (text: string): ParsedJson => {
  if (text.trim() === "") return { ok: true, value: undefined };
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch {
    return { ok: false, problem: "This isn't valid JSON." };
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    return { ok: false, problem: "This must be a JSON object." };
  }
  return { ok: true, value: parsed as JsonObject };
};

export const JsonField = ({
  id,
  label,
  hint,
  value,
  placeholder,
  rows = 4,
  onChange
}: {
  id: string;
  label: string;
  hint?: React.ReactNode;
  value: string;
  placeholder?: string;
  rows?: number;
  onChange: (text: string) => void;
}) => {
  const parsed = parseJsonObject(value);
  const problem = parsed.ok ? null : parsed.problem;
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-xs font-medium text-ink-muted">
        {label}
      </label>
      <textarea
        id={id}
        rows={rows}
        spellCheck={false}
        value={value}
        placeholder={placeholder}
        aria-invalid={problem ? true : undefined}
        aria-describedby={
          cx(hint ? hintId : null, problem ? errorId : null) || undefined
        }
        onChange={(e) => onChange(e.currentTarget.value)}
        className={cx(
          "block w-full resize-y rounded-md border bg-canvas px-2.5 py-1.5 font-mono text-xs text-ink placeholder:text-ink-faint focus:border-accent focus:ring-4 focus:ring-accent-soft focus:outline-1 focus:outline-accent",
          problem ? "border-bad-line" : "border-field-line"
        )}
      />
      {hint && (
        <p id={hintId} className="text-xs text-ink-muted">
          {hint}
        </p>
      )}
      {problem && (
        <p id={errorId} role="alert" className="text-xs text-bad">
          {problem}
        </p>
      )}
    </div>
  );
};
