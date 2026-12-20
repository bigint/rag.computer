import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { PROVIDERS } from "@/components/collections/labels";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { Segmented, segment } from "@/components/ui/segmented";
import { problemsOf } from "@/lib/api/action";
import { collectionQueries } from "@/lib/api/queries-collections";
import type { EmbeddingPreset, EmbeddingProvider } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";
import { verifyEmbedding } from "../changes";
import { credentialsOf } from "./input";

type Errors = Record<string, string[]> | undefined;

const isProvider = (value: string): value is EmbeddingProvider =>
  PROVIDERS.some(([id]) => id === value);

export const EmbeddingFields = ({
  errors,
  admin
}: {
  errors: Errors;
  admin: boolean;
}) => {
  const presets = useQuery(collectionQueries.presets());
  const list = presets.data?.presets ?? [];
  const [source, setSource] = useState<"preset" | "custom" | null>(null);
  const chosen = source ?? (list.length > 0 ? "preset" : "custom");

  return (
    <fieldset className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <legend className="text-sm font-semibold">Embedding model</legend>
        {list.length > 0 && (
          <Segmented>
            <button
              type="button"
              className={segment}
              aria-pressed={chosen === "preset"}
              onClick={() => setSource("preset")}
            >
              Preset
            </button>
            <button
              type="button"
              className={segment}
              aria-pressed={chosen === "custom"}
              onClick={() => setSource("custom")}
            >
              Own key
            </button>
          </Segmented>
        )}
      </div>
      {chosen === "preset" ? (
        <PresetField presets={list} errors={errors} />
      ) : (
        <CustomFields errors={errors} admin={admin} />
      )}
    </fieldset>
  );
};

const PresetField = ({
  presets,
  errors
}: {
  presets: EmbeddingPreset[];
  errors: Errors;
}) => {
  return (
    <Field
      label="Preset"
      name="embedding_preset_id"
      errors={errors}
      hint={
        <>
          The provider, model, key and dimension come from the preset. Presets
          live on the <Link href="/models">Models</Link> page.
        </>
      }
    >
      <select id="embedding_preset_id" name="embedding_preset_id" required>
        {presets.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name} · {p.model} · {formatNumber(p.dimension)}d
          </option>
        ))}
      </select>
    </Field>
  );
};

const CustomFields = ({
  errors,
  admin
}: {
  errors: Errors;
  admin: boolean;
}) => {
  const models = useQuery(collectionQueries.models());
  const [provider, setProvider] = useState<EmbeddingProvider>("openai");
  const known = (models.data?.models ?? []).filter(
    (m) => m.provider === provider
  );
  const first = known[0];
  const [model, setModel] = useState(first?.model ?? "");
  const [dimension, setDimension] = useState(
    first ? String(first.dimension) : ""
  );
  const [touched, setTouched] = useState(false);
  if (!touched && first && model === "" && dimension === "") {
    setModel(first.model);
    setDimension(String(first.dimension));
  }

  const pickProvider = (next: EmbeddingProvider) => {
    setProvider(next);
    const suggestion = (models.data?.models ?? []).find(
      (m) => m.provider === next
    );
    setModel(suggestion?.model ?? "");
    setDimension(suggestion ? String(suggestion.dimension) : "");
  };
  const pickModel = (next: string) => {
    setTouched(true);
    setModel(next);
    const match = known.find((m) => m.model === next);
    if (match) setDimension(String(match.dimension));
  };

  return (
    <Fields>
      <Field label="Provider" name="embedding_provider" errors={errors}>
        <select
          id="embedding_provider"
          name="embedding_provider"
          value={provider}
          onChange={(e) => {
            const next = e.currentTarget.value;
            if (isProvider(next)) pickProvider(next);
          }}
        >
          {PROVIDERS.map(([id, label]) => (
            <option key={id} value={id}>
              {label}
            </option>
          ))}
        </select>
      </Field>
      <Field label="Model" name="embedding_model" errors={errors}>
        <input
          type="text"
          id="embedding_model"
          name="embedding_model"
          required
          spellCheck={false}
          className="font-mono"
          list="embedding-models"
          value={model}
          onChange={(e) => pickModel(e.currentTarget.value)}
        />
      </Field>
      <datalist id="embedding-models">
        {known.map((m) => (
          <option key={m.model} value={m.model}>
            {m.description}
          </option>
        ))}
      </datalist>
      {provider === "openai_compatible" && (
        <Field
          label="Base URL"
          hint="The server's OpenAI-compatible root, such as http://tei:8080/v1."
          name="embedding_base_url"
          errors={errors}
        >
          <input
            type="url"
            id="embedding_base_url"
            name="embedding_base_url"
            required
            spellCheck={false}
            className="font-mono"
          />
        </Field>
      )}
      <Field
        label="API key"
        hint="Kept encrypted on the server and never shown again."
        name="embedding_api_key"
        errors={errors}
      >
        <input
          type="password"
          id="embedding_api_key"
          name="embedding_api_key"
          autoComplete="off"
          spellCheck={false}
          required={provider !== "openai_compatible"}
        />
      </Field>
      <Field
        label="Dimension"
        hint="The length of the model's vectors, up to 4096. Above 4000 the collection searches without an HNSW index."
        name="dimension"
        errors={errors}
      >
        <input
          type="number"
          id="dimension"
          name="dimension"
          min={1}
          max={4096}
          required
          value={dimension}
          onChange={(e) => {
            setTouched(true);
            setDimension(e.currentTarget.value);
          }}
        />
      </Field>
      {admin && <VerifyButton />}
    </Fields>
  );
};

const VerifyButton = () => {
  const verify = useMutation({ mutationFn: verifyEmbedding });
  const { error, errors } = problemsOf(verify.error);
  const why = error ?? Object.values(errors ?? {}).flat()[0];
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Button
        type="button"
        size="small"
        disabled={verify.isPending}
        onClick={(e) => {
          const form = e.currentTarget.form;
          if (form) verify.mutate(credentialsOf(new FormData(form)));
        }}
      >
        {verify.isPending && (
          <Icon name="spinner" className="motion-safe:animate-spin" />
        )}
        Verify
      </Button>
      <span role="status" className="text-xs">
        {verify.isSuccess && (
          <span className="inline-flex items-center gap-1 text-ok">
            <Icon name="check" size={14} />
            The provider answered with this key and model.
          </span>
        )}
        {verify.isError && <span className="text-bad">{why}</span>}
      </span>
    </div>
  );
};
