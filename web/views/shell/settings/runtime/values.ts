import type { JsonValue, SettingSpec, SettingValue } from "@/lib/api/types";

export type Draft = string | boolean;

const listText = (value: JsonValue, joiner: string): string =>
  Array.isArray(value) ? value.map((item) => String(item)).join(joiner) : "";

export const draftOf = (
  spec: SettingSpec,
  value: SettingValue | undefined
): Draft => {
  const current = value?.value ?? null;
  switch (spec.kind) {
    case "bool":
      return current === true;
    case "secret":
      return "";
    case "string_list":
      return listText(current, "\n");
    case "int_list":
      return listText(current, ", ");
    default:
      return current === null ? "" : String(current);
  }
};

const numberOr = (text: string): JsonValue => {
  const trimmed = text.trim();
  if (trimmed === "") return null;
  const number = Number(trimmed);
  return Number.isFinite(number) ? number : trimmed;
};

export const settingValueOf = (spec: SettingSpec, draft: Draft): JsonValue => {
  if (typeof draft === "boolean") return draft;
  switch (spec.kind) {
    case "int":
    case "float":
      return numberOr(draft);
    case "string_list":
      return draft
        .split(/[\n,]/)
        .map((item) => item.trim())
        .filter(Boolean);
    case "int_list": {
      const items = draft
        .split(/[\s,]+/)
        .map((item) => item.trim())
        .filter(Boolean);
      const numbers = items.map(Number);
      return numbers.every(Number.isFinite) ? numbers : draft;
    }
    default:
      return draft;
  }
};

export const shownDefault = (spec: SettingSpec): string | null => {
  const value = spec.default;
  if (spec.kind === "secret") return null;
  if (value === null || value === undefined) return "none";
  if (typeof value === "boolean") return value ? "on" : "off";
  if (Array.isArray(value)) {
    return value.length === 0 ? "none" : value.map(String).join(", ");
  }
  return String(value);
};

const bound = (n: number): string => n.toLocaleString("en-US");

export const rangeOf = (spec: SettingSpec): string | null => {
  if (spec.min === null || spec.max === null) return null;
  return `${bound(spec.min)} to ${bound(spec.max)}`;
};
