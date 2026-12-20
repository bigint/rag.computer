import { textareaClass } from "@/components/collections/labels";
import { SettingsTab } from "@/components/settings/layout";
import { Field } from "@/components/ui/field";
import { field } from "@/lib/api/action";
import { useCollection } from "../../frame";
import { SectionForm } from "../section-form";

export const CollectionGeneralView = () => {
  const collection = useCollection();
  const keyNote = collection.embedding_preset_id
    ? "The key comes from the collection's preset. A key saved here replaces it for this collection only; the model stays the same."
    : collection.has_api_key
      ? "The collection has its own key. A key saved here replaces it; the model stays the same."
      : "The collection has no key, so uploads and searches can't embed text.";
  return (
    <SettingsTab title="General">
      <SectionForm
        id="description"
        title="Description"
        meta="Shown in the collection list and to MCP clients."
        notice="Description saved."
        fields={["description"]}
        build={(form) => ({
          ok: true,
          update: { description: field(form, "description").trim() }
        })}
      >
        {(errors) => (
          <Field label="Description" name="description" errors={errors}>
            <textarea
              id="description"
              name="description"
              rows={3}
              maxLength={2000}
              defaultValue={collection.description}
              className={textareaClass}
            />
          </Field>
        )}
      </SectionForm>
      <SectionForm
        id="embedding-key"
        title="Embedding key"
        notice="Embedding key saved."
        fields={["embedding_api_key"]}
        note={keyNote}
        build={(form) => {
          const key = field(form, "embedding_api_key").trim();
          if (!key) {
            return {
              ok: false,
              errors: { embedding_api_key: ["can't be blank"] }
            };
          }
          return { ok: true, update: { embedding_api_key: key } };
        }}
      >
        {(errors) => (
          <Field
            label="New API key"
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
              placeholder={collection.has_api_key ? "Saved" : ""}
            />
          </Field>
        )}
      </SectionForm>
    </SettingsTab>
  );
};
