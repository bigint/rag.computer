import { useState } from "react";
import {
  CHUNK_STRATEGIES,
  SEARCH_MODES,
  textareaClass
} from "@/components/collections/labels";
import { FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { onSubmit, problemsOf, useAction } from "@/lib/api/action";
import type { CollectionInput } from "@/lib/api/types";
import { useCan } from "@/lib/role";
import { collectionHref, createCollection } from "../changes";
import { AdvancedFields } from "./advanced";
import { EmbeddingFields } from "./embedding";
import { collectionInputOf } from "./input";

const FIELDS = [
  "name",
  "description",
  "embedding_preset_id",
  "embedding_provider",
  "embedding_model",
  "embedding_api_key",
  "embedding_base_url",
  "dimension",
  "chunk_strategy",
  "chunk_size",
  "chunk_overlap",
  "default_search_mode",
  "default_top_k",
  "default_min_score",
  "reranking_model",
  "reranking_api_key",
  "tenant_field",
  "metadata_schema"
];

const ADVANCED_FIELDS = [
  "reranking_model",
  "reranking_api_key",
  "tenant_field",
  "metadata_schema"
];

export const NewCollectionModal = ({
  open,
  onClose
}: {
  open: boolean;
  onClose: () => void;
}) => {
  const admin = useCan("admin");
  const [local, setLocal] = useState<Record<string, string[]> | undefined>();
  const create = useAction({
    run: (input: CollectionInput) => createCollection(input),
    done: (collection) => ({
      notice: `${collection.name} created. Upload documents to fill it.`,
      to: collectionHref(collection.name)
    })
  });
  const [advanced, setAdvanced] = useState(false);
  const errors = local ?? problemsOf(create.error).errors;
  const advancedOpen =
    advanced || ADVANCED_FIELDS.some((key) => errors?.[key]?.length);
  const close = () => {
    setLocal(undefined);
    setAdvanced(false);
    create.reset();
    onClose();
  };

  return (
    <Modal
      open={open}
      onClose={close}
      title="New collection"
      description="A collection keeps its documents, chunks and vectors under one embedding model, which can't change later."
      busy={create.isPending}
    >
      <form
        onSubmit={onSubmit((fields) => {
          const built = collectionInputOf(fields);
          if (!built.ok) {
            setLocal(built.errors);
            return;
          }
          setLocal(undefined);
          create.mutate(built.input);
        })}
        className="flex flex-col gap-5"
      >
        <FormProblems error={create.error} fields={FIELDS} />
        <Fields>
          <Field
            label="Name"
            hint="Starts with a letter; letters, digits and underscores only."
            name="name"
            errors={errors}
          >
            <input
              type="text"
              id="name"
              name="name"
              required
              maxLength={128}
              pattern="[A-Za-z][A-Za-z0-9_]*"
              placeholder="product_docs"
              spellCheck={false}
              autoComplete="off"
              className="font-mono"
              data-autofocus=""
            />
          </Field>
          <Field label="Description" name="description" errors={errors}>
            <textarea
              id="description"
              name="description"
              rows={2}
              placeholder="Optional"
              className={textareaClass}
            />
          </Field>
        </Fields>
        <EmbeddingFields errors={errors} admin={admin} />
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-3 text-sm font-semibold">Chunking</legend>
          <div className="grid grid-cols-3 gap-3 *:min-w-0">
            <Field label="Strategy" name="chunk_strategy" errors={errors}>
              <select
                id="chunk_strategy"
                name="chunk_strategy"
                className="min-w-0"
                defaultValue="paragraph"
              >
                {CHUNK_STRATEGIES.map(([id, label]) => (
                  <option key={id} value={id}>
                    {label}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Size" name="chunk_size" errors={errors}>
              <input
                type="number"
                id="chunk_size"
                name="chunk_size"
                min={64}
                max={10000}
                defaultValue={512}
                required
              />
            </Field>
            <Field label="Overlap" name="chunk_overlap" errors={errors}>
              <input
                type="number"
                id="chunk_overlap"
                name="chunk_overlap"
                min={0}
                max={5000}
                defaultValue={50}
                required
              />
            </Field>
          </div>
        </fieldset>
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-3 text-sm font-semibold">
            Search defaults
          </legend>
          <div className="grid grid-cols-3 gap-3 *:min-w-0">
            <Field label="Mode" name="default_search_mode" errors={errors}>
              <select
                id="default_search_mode"
                name="default_search_mode"
                className="min-w-0"
                defaultValue="semantic"
              >
                {SEARCH_MODES.map(([id, label]) => (
                  <option key={id} value={id}>
                    {label}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Results" name="default_top_k" errors={errors}>
              <input
                type="number"
                id="default_top_k"
                name="default_top_k"
                min={1}
                max={200}
                defaultValue={10}
                required
              />
            </Field>
            <Field label="Min score" name="default_min_score" errors={errors}>
              <input
                type="number"
                id="default_min_score"
                name="default_min_score"
                min={0}
                max={1}
                step={0.01}
                placeholder="None"
              />
            </Field>
          </div>
        </fieldset>
        <details
          open={advancedOpen}
          onToggle={(event) => setAdvanced(event.currentTarget.open)}
          className="group rounded-card border border-line"
        >
          <summary className="flex cursor-pointer list-none items-center gap-2 px-3.5 py-2.5 text-sm font-medium [&::-webkit-details-marker]:hidden">
            <Icon
              name="chevron"
              className="text-ink-muted transition-transform group-open:rotate-180"
            />
            Advanced
            <span className="ms-auto text-xs font-normal text-ink-muted">
              Reranking, elements, tenants, metadata
            </span>
          </summary>
          <div className="border-t border-line p-3.5">
            <AdvancedFields errors={errors} />
          </div>
        </details>
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            type="button"
            variant="plain"
            size="small"
            onClick={close}
            disabled={create.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            variant="primary"
            size="small"
            disabled={create.isPending || create.isSuccess}
          >
            Create collection
          </Button>
        </div>
      </form>
    </Modal>
  );
};
