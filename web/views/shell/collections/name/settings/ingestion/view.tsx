import { CHUNK_STRATEGIES } from "@/components/collections/labels";
import { SettingsTab } from "@/components/settings/layout";
import { Check, Field, Hint } from "@/components/ui/field";
import { field } from "@/lib/api/action";
import type { ChunkStrategy } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";
import { useCollection } from "../../frame";
import { SectionForm } from "../section-form";
import { FileTypesForm } from "./file-types";
import { SchemaForm } from "./schema";

export const CollectionIngestionView = () => {
  const collection = useCollection();
  return (
    <SettingsTab title="Ingestion">
      <SectionForm
        id="chunking"
        title="Chunking"
        meta={`${formatNumber(collection.chunk_size)} characters, ${formatNumber(collection.chunk_overlap)} overlap`}
        notice="Chunking saved. It applies to documents added or reprocessed from now on."
        fields={["chunk_strategy"]}
        note="Chunk size and overlap are fixed when the collection is created."
        build={(form) => ({
          ok: true,
          update: {
            chunk_strategy: field(form, "chunk_strategy") as ChunkStrategy
          }
        })}
      >
        {(errors) => (
          <Field
            label="Strategy"
            hint="Documents already chunked keep their chunks until they are reprocessed."
            name="chunk_strategy"
            errors={errors}
          >
            <select
              id="chunk_strategy"
              name="chunk_strategy"
              defaultValue={collection.chunk_strategy}
            >
              {CHUNK_STRATEGIES.map(([id, label, detail]) => (
                <option key={id} value={id}>
                  {label}: {detail}
                </option>
              ))}
            </select>
          </Field>
        )}
      </SectionForm>
      <FileTypesForm />
      <SectionForm
        id="elements"
        title="Document elements"
        notice="Document elements saved."
        fields={["multimodal_enabled", "multimodal_enrichment_enabled"]}
        note="Applies to documents added or reprocessed from now on."
        build={(form) => {
          const enrichment = form.get("multimodal_enrichment_enabled") === "on";
          return {
            ok: true,
            update: {
              multimodal_enabled:
                enrichment || form.get("multimodal_enabled") === "on",
              multimodal_enrichment_enabled: enrichment
            }
          };
        }}
      >
        {() => (
          <>
            <Check>
              <input
                type="checkbox"
                name="multimodal_enabled"
                defaultChecked={collection.multimodal_enabled}
              />
              <span>
                Keep document elements
                <Hint>
                  Stores headings, tables, pictures and page positions next to
                  the chunks, and returns them with search results.
                </Hint>
              </span>
            </Check>
            <Check>
              <input
                type="checkbox"
                name="multimodal_enrichment_enabled"
                defaultChecked={collection.multimodal_enrichment_enabled}
              />
              <span>
                Summarise elements with a chat model
                <Hint>
                  Writes summaries for tables, equations and pictures. Turns on
                  document elements too.
                </Hint>
              </span>
            </Check>
          </>
        )}
      </SectionForm>
      <SchemaForm />
    </SettingsTab>
  );
};
