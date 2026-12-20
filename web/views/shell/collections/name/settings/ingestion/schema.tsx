import { textareaClass } from "@/components/collections/labels";
import { ConfirmButton } from "@/components/confirm-button";
import { Field } from "@/components/ui/field";
import { field, useAction } from "@/lib/api/action";
import { updateCollection } from "../../../changes";
import { schemaOf } from "../../../new/input";
import { useCollection } from "../../frame";
import { SectionForm } from "../section-form";

export const SchemaForm = () => {
  const collection = useCollection();
  const remove = useAction({
    run: () => updateCollection(collection.name, { metadata_schema: {} }),
    done: () => ({ notice: "Metadata schema removed." }),
    alert: true
  });
  return (
    <SectionForm
      id="metadata-schema"
      title="Metadata schema"
      meta={
        collection.has_metadata_schema ? "A schema is enforced" : "No schema"
      }
      notice="Metadata schema saved. New uploads must match it."
      fields={["metadata_schema"]}
      note={
        collection.has_metadata_schema ? (
          <span className="inline-flex flex-wrap items-center gap-3">
            The saved schema can't be shown here; a new one replaces it.
            <ConfirmButton
              message="Remove the metadata schema?"
              detail="Uploads are no longer checked against it."
              variant="plain-danger"
              size="small"
              disabled={remove.isPending}
              onConfirm={() => remove.mutate()}
            >
              Remove schema
            </ConfirmButton>
          </span>
        ) : (
          "Uploads already in the collection are not checked again."
        )
      }
      build={(form) => {
        const parsed = schemaOf(field(form, "metadata_schema"));
        if (!parsed.ok || !parsed.value) {
          return {
            ok: false,
            errors: { metadata_schema: ["must be a JSON object"] }
          };
        }
        return { ok: true, update: { metadata_schema: parsed.value } };
      }}
    >
      {(errors) => (
        <Field
          label="JSON Schema"
          hint="Every upload's metadata must match it, or the upload is refused."
          name="metadata_schema"
          errors={errors}
        >
          <textarea
            id="metadata_schema"
            name="metadata_schema"
            rows={6}
            spellCheck={false}
            required
            placeholder={'{\n  "type": "object",\n  "required": ["source"]\n}'}
            className={`${textareaClass} font-mono text-xs`}
          />
        </Field>
      )}
    </SectionForm>
  );
};
