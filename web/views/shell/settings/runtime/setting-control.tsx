import { Toggle } from "@/components/ui/toggle";
import type { SettingSpec, SettingValue } from "@/lib/api/types";
import type { Draft } from "./values";

export const controlId = (key: string): string => `setting-${key}`;

export const SettingControl = ({
  spec,
  value,
  draft,
  invalid,
  describedBy,
  onChange
}: {
  spec: SettingSpec;
  value: SettingValue | undefined;
  draft: Draft;
  invalid: boolean;
  describedBy: string;
  onChange: (draft: Draft) => void;
}) => {
  const id = controlId(spec.key);
  const shared = {
    id,
    name: spec.key,
    "aria-invalid": invalid || undefined,
    "aria-describedby": describedBy
  };
  const text = typeof draft === "string" ? draft : "";
  switch (spec.kind) {
    case "bool":
      return (
        <Toggle
          on={draft === true}
          label={spec.label}
          onChange={(on) => onChange(on)}
        />
      );
    case "int":
    case "float":
      return (
        <input
          {...shared}
          type="number"
          inputMode={spec.kind === "int" ? "numeric" : "decimal"}
          className="max-w-40 font-mono"
          min={spec.min ?? undefined}
          max={spec.max ?? undefined}
          step={spec.kind === "int" ? 1 : "any"}
          value={text}
          onChange={(event) => onChange(event.target.value)}
        />
      );
    case "select":
      return (
        <select
          {...shared}
          className="max-w-60"
          value={text}
          onChange={(event) => onChange(event.target.value)}
        >
          {spec.options.map((option) => (
            <option key={option} value={option}>
              {option}
            </option>
          ))}
        </select>
      );
    case "string_list":
      return (
        <textarea
          {...shared}
          rows={Math.min(Math.max(text.split("\n").length, 2), 8)}
          className="block w-full max-w-112 rounded-md border border-field-line bg-canvas px-2.5 py-1.5 font-mono text-xs placeholder:text-ink-faint focus:border-accent focus:outline-1 focus:outline-offset-0 focus:outline-accent focus:ring-4 focus:ring-accent-soft"
          placeholder="One per line"
          value={text}
          onChange={(event) => onChange(event.target.value)}
        />
      );
    case "int_list":
      return (
        <input
          {...shared}
          type="text"
          className="max-w-60 font-mono"
          placeholder="10, 30, 90"
          value={text}
          onChange={(event) => onChange(event.target.value)}
        />
      );
    case "secret":
      return (
        <input
          {...shared}
          type="password"
          autoComplete="off"
          className="font-mono"
          placeholder={
            value?.has_value ? "Saved. Type to replace it." : "Not set"
          }
          value={text}
          onChange={(event) => onChange(event.target.value)}
        />
      );
    default:
      return (
        <input
          {...shared}
          type="text"
          className="font-mono"
          value={text}
          onChange={(event) => onChange(event.target.value)}
        />
      );
  }
};
