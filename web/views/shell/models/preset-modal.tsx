import { useMutation } from "@tanstack/react-query";
import { useId, useState } from "react";
import { FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { type Check, checkOf } from "@/components/models/check";
import { CheckResult } from "@/components/models/check-result";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import { ApiError } from "@/lib/api/client";
import type {
  EmbeddingModel,
  EmbeddingPreset,
  EmbeddingPresetInput,
  EmbeddingProvider
} from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import {
  createPreset,
  updatePreset,
  verifyCredentials,
  verifySavedPreset
} from "./changes";

export const providerNames: Record<EmbeddingProvider, string> = {
  openai: "OpenAI",
  openai_compatible: "OpenAI-compatible",
  cohere: "Cohere",
  voyage: "Voyage AI"
};

const providers = Object.keys(providerNames) as EmbeddingProvider[];

const fallbackModels: Record<
  EmbeddingProvider,
  { model: string; dimension: number }
> = {
  openai: { model: "text-embedding-3-small", dimension: 1536 },
  openai_compatible: { model: "text-embedding-3-small", dimension: 1536 },
  cohere: { model: "embed-english-v3.0", dimension: 1024 },
  voyage: { model: "voyage-3.5", dimension: 1024 }
};

const presetFields = [
  "name",
  "provider",
  "model",
  "api_key",
  "base_url",
  "dimension"
];

const hasCode = (error: unknown): boolean =>
  error instanceof ApiError &&
  typeof (error.body as { code?: unknown } | undefined)?.code === "string";

export const PresetModal = ({
  open,
  editing,
  usedBy,
  catalog,
  onClose
}: {
  open: boolean;
  editing: EmbeddingPreset | null;
  usedBy: string[];
  catalog: EmbeddingModel[];
  onClose: () => void;
}) => {
  const [opened, setOpened] = useState(0);
  const [wasOpen, setWasOpen] = useState(open);
  if (open !== wasOpen) {
    setWasOpen(open);
    if (open) setOpened(opened + 1);
  }
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={editing ? `Edit ${editing.name}` : "New embedding preset"}
      description={
        editing
          ? "Changing the provider, model, key or base URL checks the credentials again before saving."
          : "A preset bundles a provider, model, dimension and key. bigRAG checks the credentials before saving, and collections pick a preset when they're created."
      }
    >
      <PresetForm
        key={`${editing?.id ?? "new"}:${opened}`}
        editing={editing}
        usedBy={usedBy}
        catalog={catalog}
        onClose={onClose}
      />
    </Modal>
  );
};

const PresetForm = ({
  editing,
  usedBy,
  catalog,
  onClose
}: {
  editing: EmbeddingPreset | null;
  usedBy: string[];
  catalog: EmbeddingModel[];
  onClose: () => void;
}) => {
  const listId = useId();
  const [provider, setProvider] = useState<EmbeddingProvider>(
    editing?.provider ?? "openai"
  );
  const [model, setModel] = useState(
    editing?.model ?? fallbackModels.openai.model
  );
  const [dimension, setDimension] = useState(
    String(editing?.dimension ?? fallbackModels.openai.dimension)
  );
  const [check, setCheck] = useState<Check | null>(null);
  const known = catalog.filter((item) => item.provider === provider);

  const chooseModel = (next: string, from: EmbeddingProvider = provider) => {
    setModel(next);
    const match = catalog.find(
      (item) => item.provider === from && item.model === next
    );
    if (match) setDimension(String(match.dimension));
  };

  const save = useAction({
    run: (input: EmbeddingPresetInput) =>
      editing ? updatePreset(editing.id, input) : createPreset(input),
    done: (preset) => ({
      notice: editing ? `${preset.name} saved.` : `${preset.name} created.`
    })
  });

  const verify = useMutation({
    mutationFn: (form: HTMLFormElement) => {
      const fields = new FormData(form);
      const key = field(fields, "api_key").trim();
      const baseUrl = field(fields, "base_url").trim();
      const unchanged =
        editing &&
        editing.provider === provider &&
        editing.model === model.trim() &&
        (editing.base_url ?? "") === baseUrl;
      if (editing && key === "" && unchanged)
        return verifySavedPreset(editing.id);
      return verifyCredentials({
        provider,
        model: model.trim(),
        api_key: key,
        base_url: baseUrl || null
      });
    },
    onSuccess: (status) => setCheck(checkOf(status, false)),
    onError: (error) => setCheck(checkOf(error, true))
  });

  const state = problemsOf(save.error);
  const inUse = editing !== null && usedBy.length > 0;
  const busy = save.isPending;

  return (
    <form
      className="flex flex-col gap-4"
      noValidate
      onSubmit={onSubmit((fields) => {
        setCheck(null);
        const key = field(fields, "api_key").trim();
        const input: EmbeddingPresetInput = {
          name: field(fields, "name").trim(),
          provider,
          model: model.trim(),
          base_url: field(fields, "base_url").trim(),
          dimension: Number(dimension)
        };
        if (key !== "" || !editing) input.api_key = key;
        save.mutate(input, { onSuccess: onClose });
      })}
    >
      {hasCode(save.error) ? (
        <CheckResult check={checkOf(save.error, true)} />
      ) : (
        <FormProblems error={save.error} fields={presetFields} />
      )}
      <Fields>
        <Field label="Name" name="name" errors={state.errors}>
          <input
            id="name"
            name="name"
            type="text"
            required
            maxLength={80}
            autoComplete="off"
            className="max-w-none"
            defaultValue={editing?.name ?? ""}
            placeholder="OpenAI small"
            data-autofocus=""
          />
        </Field>
        <Field label="Provider" name="provider" errors={state.errors}>
          <select
            id="provider"
            name="provider"
            className="max-w-none"
            value={provider}
            onChange={(e) => {
              const next = e.currentTarget.value as EmbeddingProvider;
              setProvider(next);
              const first =
                catalog.find((item) => item.provider === next)?.model ??
                fallbackModels[next].model;
              chooseModel(first, next);
              if (!catalog.some((item) => item.provider === next))
                setDimension(String(fallbackModels[next].dimension));
            }}
          >
            {providers.map((value) => (
              <option key={value} value={value}>
                {providerNames[value]}
              </option>
            ))}
          </select>
        </Field>
        <Field
          label="Model"
          name="model"
          errors={state.errors}
          hint={
            known.length > 0
              ? "Pick a known model or type the name your provider uses."
              : "Type the model name your provider uses."
          }
        >
          <input
            id="model"
            name="model"
            type="text"
            required
            maxLength={120}
            autoComplete="off"
            spellCheck={false}
            className="max-w-none font-mono"
            list={listId}
            value={model}
            onChange={(e) => chooseModel(e.currentTarget.value)}
          />
        </Field>
        <datalist id={listId}>
          {known.map((item) => (
            <option key={item.model} value={item.model}>
              {`${item.dimension} dimensions`}
            </option>
          ))}
        </datalist>
        <Field
          label="Base URL"
          name="base_url"
          errors={state.errors}
          hint={
            provider === "openai_compatible"
              ? "The provider's OpenAI-compatible base URL, ending in /v1."
              : "Leave blank to use the provider's own API."
          }
        >
          <input
            id="base_url"
            name="base_url"
            type="url"
            maxLength={500}
            autoComplete="off"
            spellCheck={false}
            className="max-w-none font-mono"
            defaultValue={editing?.base_url ?? ""}
            placeholder="https://api.example.com/v1"
            required={provider === "openai_compatible"}
          />
        </Field>
        <Field
          label="API key"
          name="api_key"
          errors={state.errors}
          hint={
            editing
              ? editing.has_api_key
                ? "Leave blank to keep the saved key."
                : "No key is saved for this preset yet."
              : "Kept encrypted on the server and never shown again."
          }
        >
          <input
            id="api_key"
            name="api_key"
            type="password"
            autoComplete="off"
            className="max-w-none font-mono"
            placeholder={editing?.has_api_key ? "Saved" : ""}
            required={!editing}
          />
        </Field>
        <Field
          label="Dimension"
          name="dimension"
          errors={state.errors}
          hint={
            inUse
              ? `Fixed while ${pluralize(usedBy.length, "collection")} ${usedBy.length === 1 ? "uses" : "use"} this preset.`
              : "The length of the model's vectors, 64 to 4096."
          }
        >
          <input
            id="dimension"
            name="dimension"
            type="number"
            min={64}
            max={4096}
            required
            className="max-w-40 font-mono"
            value={dimension}
            readOnly={inUse}
            onChange={(e) => setDimension(e.currentTarget.value)}
          />
        </Field>
      </Fields>
      {check && <CheckResult check={check} onDismiss={() => setCheck(null)} />}
      <div className="flex flex-wrap items-center justify-end gap-2">
        <Button
          type="button"
          size="small"
          className="me-auto"
          disabled={verify.isPending || busy}
          onClick={(e) => {
            const form = e.currentTarget.form;
            if (form) verify.mutate(form);
          }}
        >
          {verify.isPending ? (
            <Icon name="spinner" className="motion-safe:animate-spin" />
          ) : (
            <Icon name="security" />
          )}
          Verify
        </Button>
        <Button
          type="button"
          variant="plain"
          size="small"
          disabled={busy}
          onClick={onClose}
        >
          Cancel
        </Button>
        <Button type="submit" variant="primary" size="small" disabled={busy}>
          {busy && <Icon name="spinner" className="motion-safe:animate-spin" />}
          {editing ? "Save preset" : "Create preset"}
        </Button>
      </div>
    </form>
  );
};
