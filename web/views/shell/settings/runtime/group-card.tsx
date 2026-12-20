import { useQueryClient } from "@tanstack/react-query";
import { ConfirmButton } from "@/components/confirm-button";
import { FormProblems } from "@/components/form-errors";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { problemsOf, useAction } from "@/lib/api/action";
import { settingsQueries } from "@/lib/api/queries-settings";
import type { JsonValue, SettingSpec, SettingValue } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { resetSettings, saveSettings } from "../changes";
import { SettingRow } from "./setting-row";
import { type Draft, draftOf, settingValueOf } from "./values";

export type Drafts = Record<string, Draft>;

export const changedKeys = (
  specs: SettingSpec[],
  values: Record<string, SettingValue>,
  drafts: Drafts
): string[] =>
  specs
    .filter((spec) => {
      const draft = drafts[spec.key];
      return draft !== undefined && draft !== draftOf(spec, values[spec.key]);
    })
    .map((spec) => spec.key);

export const GroupCard = ({
  id,
  title,
  note,
  specs,
  values,
  drafts,
  setDrafts
}: {
  id: string;
  title: string;
  note: string;
  specs: SettingSpec[];
  values: Record<string, SettingValue>;
  drafts: Drafts;
  setDrafts: (edit: (drafts: Drafts) => Drafts) => void;
}) => {
  const client = useQueryClient();
  const changed = changedKeys(specs, values, drafts);
  const forget = (keys: string[]) =>
    setDrafts((all) => {
      const next = { ...all };
      for (const key of keys) delete next[key];
      return next;
    });
  const save = useAction({
    run: (keys: string[]) => {
      const body: Record<string, JsonValue> = {};
      for (const spec of specs) {
        const draft = drafts[spec.key];
        if (keys.includes(spec.key) && draft !== undefined) {
          body[spec.key] = settingValueOf(spec, draft);
        }
      }
      return saveSettings(body);
    },
    done: (list, keys) => {
      client.setQueryData(settingsQueries.settings().queryKey, list);
      forget(keys);
      return { notice: `${title} saved.` };
    }
  });
  const reset = useAction({
    run: resetSettings,
    done: (_, keys) => {
      forget(keys);
      return {
        notice:
          keys.length === 1
            ? "Setting reset to its default."
            : `${title} reset to defaults.`
      };
    },
    alert: true
  });
  const stored = specs
    .filter((spec) => values[spec.key]?.source === "database")
    .map((spec) => spec.key);
  const busy = save.isPending || reset.isPending;
  const state = problemsOf(save.error);
  return (
    <Card as="section" aria-labelledby={`h-${id}`} className="min-w-0">
      <CardHeader id={`h-${id}`} title={title}>
        {stored.length > 0 && (
          <ConfirmButton
            message={`Reset ${title.toLowerCase()} to defaults?`}
            detail={`${pluralize(stored.length, "changed setting")} go back to the default. Saved keys are removed.`}
            variant="plain"
            size="small"
            disabled={busy}
            onConfirm={() => reset.mutate(stored)}
          >
            Reset to defaults
          </ConfirmButton>
        )}
      </CardHeader>
      <form
        onSubmit={(event) => {
          event.preventDefault();
          if (changed.length > 0) save.mutate(changed);
        }}
      >
        {save.error != null && (
          <div className="px-4 pt-3">
            <FormProblems
              title="Not saved."
              error={save.error}
              fields={specs.map((spec) => spec.key)}
            />
          </div>
        )}
        <div>
          {specs.map((spec) => (
            <SettingRow
              key={spec.key}
              spec={spec}
              value={values[spec.key]}
              draft={drafts[spec.key] ?? draftOf(spec, values[spec.key])}
              dirty={changed.includes(spec.key)}
              errors={state.errors}
              busy={busy}
              onChange={(draft) =>
                setDrafts((all) => ({ ...all, [spec.key]: draft }))
              }
              onReset={() => reset.mutate([spec.key])}
            />
          ))}
        </div>
        <CardFooter
          action={
            <>
              {changed.length > 0 && (
                <Button
                  type="button"
                  variant="plain"
                  size="small"
                  disabled={busy}
                  onClick={() => {
                    forget(changed);
                    save.reset();
                  }}
                >
                  Discard
                </Button>
              )}
              <Button
                type="submit"
                variant="primary"
                size="small"
                disabled={busy || changed.length === 0}
              >
                Save
              </Button>
            </>
          }
        >
          {changed.length > 0
            ? `${pluralize(changed.length, "unsaved change")}.`
            : note}
        </CardFooter>
      </form>
    </Card>
  );
};
