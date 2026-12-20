import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { AuthCard } from "@/components/auth/auth-page";
import { ErrorSummary } from "@/components/form-errors";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { clear, onSubmit, problemsOf } from "@/lib/api/action";
import { createPreset, PROVIDERS, type Provider } from "./changes";

const labels: Record<string, string> = {
  name: "Name",
  provider: "Provider",
  model: "Model",
  api_key: "API key",
  base_url: "Base URL",
  dimension: "Dimension"
};

const MODELS: Record<Provider, { model: string; dimension: number }> = {
  openai: { model: "text-embedding-3-small", dimension: 1536 },
  openai_compatible: { model: "BAAI/bge-small-en-v1.5", dimension: 384 },
  cohere: { model: "embed-v4.0", dimension: 1536 },
  voyage: { model: "voyage-3.5", dimension: 1024 }
};

const isProvider = (value: string): value is Provider =>
  PROVIDERS.some(([id]) => id === value);

export const EmbeddingStep = ({ onDone }: { onDone: () => void }) => {
  const [provider, setProvider] = useState<Provider>("openai");
  const save = useMutation({ mutationFn: createPreset, onSuccess: onDone });
  const { error, errors } = problemsOf(save.error);
  const suggested = MODELS[provider];
  return (
    <>
      {error && (
        <Alert tone="bad">
          <p>{error}</p>
        </Alert>
      )}
      <AuthCard label="Embedding model">
        <form
          onSubmit={onSubmit((fields, form) =>
            save.mutate(fields, { onError: () => clear(form, "api_key") })
          )}
        >
          <Fields>
            <ErrorSummary errors={errors} labels={labels} />
            <Field label="Name" name="name" errors={errors}>
              <input
                type="text"
                name="name"
                id="name"
                required
                defaultValue="default"
                maxLength={120}
              />
            </Field>
            <Field label="Provider" name="provider" errors={errors}>
              <select
                name="provider"
                id="provider"
                value={provider}
                onChange={(event) => {
                  const next = event.target.value;
                  if (isProvider(next)) setProvider(next);
                }}
              >
                {PROVIDERS.map(([id, label]) => (
                  <option key={id} value={id}>
                    {label}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Model" name="model" errors={errors}>
              <input
                key={provider}
                type="text"
                name="model"
                id="model"
                required
                defaultValue={suggested.model}
                spellCheck={false}
                className="font-mono"
              />
            </Field>
            <Field
              label="API key"
              hint="Kept encrypted on the server and never shown again."
              name="api_key"
              errors={errors}
            >
              <input
                type="password"
                name="api_key"
                id="api_key"
                required
                autoComplete="off"
                spellCheck={false}
              />
            </Field>
            {provider === "openai_compatible" && (
              <Field
                label="Base URL"
                hint="The server's OpenAI-compatible root, such as http://tei:8080/v1."
                name="base_url"
                errors={errors}
              >
                <input
                  type="url"
                  name="base_url"
                  id="base_url"
                  required
                  spellCheck={false}
                  className="font-mono"
                />
              </Field>
            )}
            <Field
              label="Dimension"
              hint="The length of the model's vectors, 64–4096."
              name="dimension"
              errors={errors}
            >
              <input
                key={provider}
                type="number"
                name="dimension"
                id="dimension"
                required
                min={64}
                max={4096}
                defaultValue={suggested.dimension}
              />
            </Field>
            <Button
              type="submit"
              variant="primary"
              block
              disabled={save.isPending || save.isSuccess}
            >
              Save model
            </Button>
            <Button type="button" variant="plain" block onClick={onDone}>
              Skip for now
            </Button>
          </Fields>
        </form>
      </AuthCard>
    </>
  );
};
