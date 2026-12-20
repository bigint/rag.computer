import { useState } from "react";
import { ConfirmButton } from "@/components/confirm-button";
import { type Check, checkOf } from "@/components/models/check";
import { CheckResult } from "@/components/models/check-result";
import { Badge, EmptyState, TimeAgo } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { Table, TableWrap } from "@/components/ui/table";
import { useAction } from "@/lib/api/action";
import type { EmbeddingPreset } from "@/lib/api/types";
import { pluralize, toSentence } from "@/lib/text";
import { deletePreset, verifySavedPreset } from "./changes";
import { providerNames } from "./preset-modal";

type Result = { preset: string; check: Check };

export const PresetsCard = ({
  presets,
  usage,
  onNew,
  onEdit
}: {
  presets: EmbeddingPreset[];
  usage: Map<string, string[]>;
  onNew: () => void;
  onEdit: (preset: EmbeddingPreset) => void;
}) => {
  const [result, setResult] = useState<Result | null>(null);
  return (
    <Card as="section" aria-labelledby="h-presets" className="min-w-0">
      <CardHeader id="h-presets" title="Embedding presets">
        <span className="text-xs font-normal text-ink-muted">
          {pluralize(presets.length, "preset")}
        </span>
      </CardHeader>
      {result && (
        <div className="border-b border-line p-3">
          <CheckResult
            check={result.check}
            subject={result.preset}
            onDismiss={() => setResult(null)}
          />
        </div>
      )}
      {presets.length === 0 ? (
        <div className="p-4">
          <EmptyState
            title="No embedding presets yet"
            icon="models"
            action={
              <Button
                type="button"
                variant="primary"
                size="small"
                onClick={onNew}
              >
                New preset
              </Button>
            }
          >
            Save a provider, model and key once, then reuse it for every
            collection.
          </EmptyState>
        </div>
      ) : (
        <TableWrap flush>
          <Table className="w-full">
            <thead>
              <tr>
                <th className="text-start">Name</th>
                <th className="text-start">Model</th>
                <th className="text-end">Dimension</th>
                <th className="text-start">Key</th>
                <th className="text-start">Used by</th>
                <th className="text-start max-xl:hidden">Updated</th>
                <th>
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {presets.map((preset) => (
                <PresetRow
                  key={preset.id}
                  preset={preset}
                  users={usage.get(preset.id) ?? []}
                  onEdit={() => onEdit(preset)}
                  onResult={setResult}
                />
              ))}
            </tbody>
          </Table>
        </TableWrap>
      )}
      <CardFooter>
        A preset in use can't be deleted, and its dimension can't change.
      </CardFooter>
    </Card>
  );
};

const PresetRow = ({
  preset,
  users,
  onEdit,
  onResult
}: {
  preset: EmbeddingPreset;
  users: string[];
  onEdit: () => void;
  onResult: (result: Result) => void;
}) => {
  const verify = useAction({ run: () => verifySavedPreset(preset.id) });
  const remove = useAction({
    run: () => deletePreset(preset.id),
    done: () => ({ notice: `${preset.name} deleted.` }),
    alert: true
  });
  const inUse = users.length > 0;
  return (
    <tr>
      <th scope="row" className="min-w-24 text-start">
        {preset.name}
      </th>
      <td className="min-w-36">
        <span className="block font-mono text-xs break-all">
          {preset.model}
        </span>
        <span className="block text-xs text-ink-muted">
          {providerNames[preset.provider]}
        </span>
        {preset.base_url && (
          <span className="block font-mono text-xs break-all text-ink-faint">
            {preset.base_url}
          </span>
        )}
      </td>
      <td className="text-end font-mono text-xs">{preset.dimension}</td>
      <td>
        {preset.has_api_key ? (
          <Badge tone="ok">Saved</Badge>
        ) : (
          <Badge tone="warn">Missing</Badge>
        )}
      </td>
      <td className="whitespace-nowrap">
        {inUse ? (
          <span
            data-tooltip={toSentence(users)}
            // biome-ignore lint/a11y/noNoninteractiveTabindex: focus is how a keyboard reads the collection names
            tabIndex={0}
          >
            {pluralize(users.length, "collection")}
          </span>
        ) : (
          <span className="text-ink-faint">None</span>
        )}
      </td>
      <td className="whitespace-nowrap max-xl:hidden">
        <TimeAgo time={preset.updated_at} />
      </td>
      <td>
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            size="small"
            disabled={verify.isPending}
            onClick={() =>
              verify.mutate(undefined, {
                onSuccess: (status) =>
                  onResult({
                    preset: preset.name,
                    check: checkOf(status, false)
                  }),
                onError: (error) =>
                  onResult({ preset: preset.name, check: checkOf(error, true) })
              })
            }
          >
            {verify.isPending ? "Checking…" : "Verify"}
          </Button>
          <Button type="button" size="small" onClick={onEdit}>
            Edit
          </Button>
          <span
            data-tooltip={
              inUse ? "In use; switch its collections first." : undefined
            }
          >
            <ConfirmButton
              variant="danger"
              size="small"
              message={`Delete ${preset.name}?`}
              detail="New collections can no longer pick it. This can't be undone."
              disabled={inUse || remove.isPending}
              onConfirm={() => remove.mutate()}
            >
              Delete
            </ConfirmButton>
          </span>
        </div>
      </td>
    </tr>
  );
};
