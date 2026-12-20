import { SEARCH_MODES } from "@/components/collections/labels";
import { SettingsTab } from "@/components/settings/layout";
import { Check, Field, Fields, Hint } from "@/components/ui/field";
import { field } from "@/lib/api/action";
import type { CollectionUpdate, SearchMode } from "@/lib/api/types";
import { useCollection } from "../../frame";
import { SectionForm } from "../section-form";

export const CollectionSearchSettingsView = () => {
  const collection = useCollection();
  return (
    <SettingsTab title="Search">
      <SectionForm
        id="defaults"
        title="Search defaults"
        meta="Used when a query leaves them out."
        notice="Search defaults saved."
        fields={["default_search_mode", "default_top_k", "default_min_score"]}
        note="A blank minimum score keeps the one saved."
        build={(form) => {
          const update: CollectionUpdate = {
            default_search_mode: field(
              form,
              "default_search_mode"
            ) as SearchMode,
            default_top_k: Number(field(form, "default_top_k"))
          };
          const minScore = field(form, "default_min_score").trim();
          if (minScore !== "") update.default_min_score = Number(minScore);
          return { ok: true, update };
        }}
      >
        {(errors) => (
          <Fields layout="columns">
            <Field label="Mode" name="default_search_mode" errors={errors}>
              <select
                id="default_search_mode"
                name="default_search_mode"
                defaultValue={collection.default_search_mode}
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
                required
                defaultValue={collection.default_top_k}
              />
            </Field>
            <Field
              label="Minimum score"
              name="default_min_score"
              errors={errors}
            >
              <input
                type="number"
                id="default_min_score"
                name="default_min_score"
                min={0}
                max={1}
                step={0.01}
                placeholder="None"
                defaultValue={collection.default_min_score ?? ""}
              />
            </Field>
          </Fields>
        )}
      </SectionForm>
      <SectionForm
        id="reranking"
        title="Reranking"
        meta="Reorders the top matches with a Cohere rerank model."
        notice="Reranking saved."
        fields={["reranking_enabled", "reranking_model", "reranking_api_key"]}
        note={
          collection.has_reranking_api_key
            ? "A Cohere key is saved for this collection."
            : "Without a key here, a Cohere embedding key is used when the collection has one."
        }
        build={(form) => {
          const update: CollectionUpdate = {
            reranking_enabled: form.get("reranking_enabled") === "on",
            reranking_model: field(form, "reranking_model").trim()
          };
          const key = field(form, "reranking_api_key").trim();
          if (key) update.reranking_api_key = key;
          else if (form.get("forget_reranking_key") === "on")
            update.reranking_api_key = null;
          return { ok: true, update };
        }}
      >
        {(errors) => (
          <>
            <Check>
              <input
                type="checkbox"
                name="reranking_enabled"
                defaultChecked={collection.reranking_enabled}
              />
              <span>
                Rerank results by default
                <Hint>A query can still turn it on or off.</Hint>
              </span>
            </Check>
            <Fields layout="columns">
              <Field label="Model" name="reranking_model" errors={errors}>
                <input
                  type="text"
                  id="reranking_model"
                  name="reranking_model"
                  spellCheck={false}
                  className="font-mono"
                  defaultValue={collection.reranking_model}
                />
              </Field>
              <Field
                label="Cohere key"
                name="reranking_api_key"
                errors={errors}
              >
                <input
                  type="password"
                  id="reranking_api_key"
                  name="reranking_api_key"
                  autoComplete="off"
                  placeholder={
                    collection.has_reranking_api_key ? "Saved" : "Optional"
                  }
                />
              </Field>
            </Fields>
            {collection.has_reranking_api_key && (
              <Check>
                <input type="checkbox" name="forget_reranking_key" />
                <span>Forget the saved key</span>
              </Check>
            )}
          </>
        )}
      </SectionForm>
    </SettingsTab>
  );
};
