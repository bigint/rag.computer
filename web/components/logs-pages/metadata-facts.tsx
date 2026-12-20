import { Facts } from "@/components/ui/facts";
import type { JsonValue } from "@/lib/api/types";
import { textOf } from "./audit-words";

export type Fact = [string, string | null | undefined];

export const MetadataFacts = ({
  facts,
  metadata
}: {
  facts: Fact[];
  metadata: Record<string, JsonValue>;
}) => {
  const shown = facts.filter(([, value]) => value);
  const terms = new Set(facts.map(([term]) => term));
  const extra = Object.entries(metadata).filter(
    ([key, value]) =>
      !terms.has(key) &&
      value !== null &&
      value !== "" &&
      !(Array.isArray(value) && value.length === 0)
  );
  return (
    <Facts className="border-s-2 border-line-strong bg-surface px-3 py-2 text-xs">
      {shown.map(([term, value]) => (
        <div key={term} className="contents">
          <dt>{term}</dt>
          <dd className="font-mono">{value}</dd>
        </div>
      ))}
      {extra.map(([key, value]) => (
        <div key={key} className="contents">
          <dt className="font-mono">{key}</dt>
          <dd className="font-mono">
            {typeof value === "object" && !Array.isArray(value)
              ? JSON.stringify(value)
              : textOf(value) || String(value)}
          </dd>
        </div>
      ))}
    </Facts>
  );
};
