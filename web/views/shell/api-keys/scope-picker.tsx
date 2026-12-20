import { Check } from "@/components/ui/field";
import { sentenceCase } from "@/lib/text";
import { scopeGroups } from "./scopes";

export const ScopePicker = ({
  scopes,
  onChange
}: {
  scopes: string[];
  onChange: (scopes: string[]) => void;
}) => {
  const toggle = (scope: string, on: boolean) => {
    const rest = scopes.filter((s) => s !== scope);
    onChange(on ? [...rest, scope] : rest);
  };
  return (
    <fieldset className="flex flex-col rounded-md border border-line">
      <legend className="sr-only">Scopes</legend>
      {scopeGroups.map((group) => {
        const all = scopes.includes(`${group.resource}:*`);
        return (
          <div
            key={group.resource}
            className="flex flex-wrap items-center gap-x-4 gap-y-1.5 border-t border-line px-3 py-2 first:border-t-0"
          >
            <span className="w-24 shrink-0 text-xs font-medium text-ink-muted">
              {group.label}
            </span>
            {group.actions.map((action) => {
              const scope = `${group.resource}:${action}`;
              return (
                <Check key={scope} align="center">
                  <input
                    type="checkbox"
                    aria-label={`${group.label}: ${action}`}
                    checked={all || scopes.includes(scope)}
                    disabled={all}
                    onChange={(e) => toggle(scope, e.currentTarget.checked)}
                  />
                  <span className="text-xs">{sentenceCase(action)}</span>
                </Check>
              );
            })}
            {group.actions.length > 1 && (
              <Check align="center">
                <input
                  type="checkbox"
                  aria-label={`${group.label}: everything`}
                  checked={all}
                  onChange={(e) =>
                    toggle(`${group.resource}:*`, e.currentTarget.checked)
                  }
                />
                <span className="text-xs">All</span>
              </Check>
            )}
          </div>
        );
      })}
    </fieldset>
  );
};
