import { useState } from "react";
import { textareaClass } from "@/components/collections/labels";
import { Check, Field, Fields, Hint } from "@/components/ui/field";

type Errors = Record<string, string[]> | undefined;

const SCHEMA_EXAMPLE = '{ "type": "object", "required": ["source"] }';

export const AdvancedFields = ({ errors }: { errors: Errors }) => {
  const [reranking, setReranking] = useState(false);
  const [elements, setElements] = useState(false);
  const [enrichment, setEnrichment] = useState(false);
  return (
    <Fields>
      <div className="flex flex-col gap-2">
        <Check>
          <input
            type="checkbox"
            name="reranking_enabled"
            checked={reranking}
            onChange={(e) => setReranking(e.currentTarget.checked)}
          />
          <span>
            Rerank results
            <Hint>Reorders the top matches with a Cohere rerank model.</Hint>
          </span>
        </Check>
        {reranking && (
          <Fields layout="columns">
            <Field label="Rerank model" name="reranking_model" errors={errors}>
              <input
                type="text"
                id="reranking_model"
                name="reranking_model"
                defaultValue="rerank-v3.5"
                spellCheck={false}
                className="font-mono"
              />
            </Field>
            <Field label="Cohere key" name="reranking_api_key" errors={errors}>
              <input
                type="password"
                id="reranking_api_key"
                name="reranking_api_key"
                autoComplete="off"
                placeholder="Optional"
              />
            </Field>
          </Fields>
        )}
      </div>
      <Check>
        <input
          type="checkbox"
          name="multimodal_enabled"
          checked={elements}
          onChange={(e) => {
            setElements(e.currentTarget.checked);
            if (!e.currentTarget.checked) setEnrichment(false);
          }}
        />
        <span>
          Keep document elements
          <Hint>
            Stores headings, tables, pictures and page positions next to the
            chunks.
          </Hint>
        </span>
      </Check>
      <Check>
        <input
          type="checkbox"
          name="multimodal_enrichment_enabled"
          checked={enrichment}
          onChange={(e) => {
            setEnrichment(e.currentTarget.checked);
            if (e.currentTarget.checked) setElements(true);
          }}
        />
        <span>
          Summarise elements with a chat model
          <Hint>Writes summaries for tables, equations and pictures.</Hint>
        </span>
      </Check>
      <Field
        label="Tenant field"
        hint="A metadata key every upload and search must carry, such as tenant_id. It keeps each customer's documents apart. It can't be changed later."
        name="tenant_field"
        errors={errors}
      >
        <input
          type="text"
          id="tenant_field"
          name="tenant_field"
          maxLength={64}
          spellCheck={false}
          className="font-mono"
          placeholder="None"
        />
      </Field>
      <Field
        label="Metadata schema"
        hint="A JSON Schema that every upload's metadata must match. Leave it blank to accept any metadata."
        name="metadata_schema"
        errors={errors}
      >
        <textarea
          id="metadata_schema"
          name="metadata_schema"
          rows={4}
          spellCheck={false}
          placeholder={SCHEMA_EXAMPLE}
          className={`${textareaClass} font-mono text-xs`}
        />
      </Field>
    </Fields>
  );
};
