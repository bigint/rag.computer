import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Check } from "@/components/ui/field";
import type { Collection } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { useCollection } from "../../frame";
import { SectionForm } from "../section-form";

const CATEGORIES: [string, string[]][] = [
  ["Documents", ["pdf", "docx", "pptx", "xlsx"]],
  ["Text", ["md", "txt", "html", "htm", "csv", "tsv", "xml", "json"]],
  ["Images", ["png", "jpg", "jpeg", "tiff", "bmp", "gif"]]
];

const ALL = CATEGORIES.flatMap(([, types]) => types);

const allowedOf = (collection: Collection): string[] => {
  const raw = collection.metadata.allowed_file_types;
  if (!Array.isArray(raw)) return [];
  return raw.filter((t): t is string => typeof t === "string");
};

export const FileTypesForm = () => {
  const collection = useCollection();
  const saved = allowedOf(collection);
  const [chosen, setChosen] = useState<Set<string>>(
    () => new Set(saved.length > 0 ? saved : ALL)
  );
  const [seen, setSeen] = useState(collection.updated_at);
  if (seen !== collection.updated_at) {
    setSeen(collection.updated_at);
    setChosen(new Set(saved.length > 0 ? saved : ALL));
  }
  const toggle = (types: string[], on: boolean) => {
    const next = new Set(chosen);
    for (const t of types) {
      if (on) next.add(t);
      else next.delete(t);
    }
    setChosen(next);
  };
  return (
    <SectionForm
      id="file-types"
      title="Allowed file types"
      meta={
        saved.length > 0
          ? `${pluralize(saved.length, "type")} allowed`
          : "Every supported type"
      }
      notice="Allowed file types saved."
      fields={["metadata"]}
      note="The upload panel offers only these types. Files from connectors are not filtered."
      build={() => {
        if (chosen.size === 0) {
          return {
            ok: false,
            errors: { base: ["Pick at least one file type."] }
          };
        }
        const all = chosen.size === ALL.length;
        return {
          ok: true,
          update: {
            metadata: {
              ...collection.metadata,
              allowed_file_types: all ? [] : ALL.filter((t) => chosen.has(t))
            }
          }
        };
      }}
    >
      {(errors) => (
        <>
          {errors?.base && (
            <p role="alert" className="text-xs text-bad">
              {errors.base.join(" ")}
            </p>
          )}
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              size="small"
              disabled={chosen.size === ALL.length}
              onClick={() => toggle(ALL, true)}
            >
              Allow all
            </Button>
            <Button
              type="button"
              size="small"
              variant="plain"
              disabled={chosen.size === 0}
              onClick={() => toggle(ALL, false)}
            >
              Clear
            </Button>
          </div>
          <div className="grid grid-cols-auto-sm gap-4">
            {CATEGORIES.map(([category, types]) => (
              <fieldset key={category} className="flex flex-col gap-2">
                <legend className="mb-2">
                  <Check align="center">
                    <input
                      type="checkbox"
                      checked={types.every((t) => chosen.has(t))}
                      onChange={(e) => toggle(types, e.currentTarget.checked)}
                    />
                    <span className="font-medium">{category}</span>
                  </Check>
                </legend>
                <div className="grid grid-cols-2 gap-2 ps-6">
                  {types.map((t) => (
                    <Check key={t} align="center">
                      <input
                        type="checkbox"
                        name="type"
                        value={t}
                        checked={chosen.has(t)}
                        onChange={(e) => toggle([t], e.currentTarget.checked)}
                      />
                      <span className="font-mono text-xs">.{t}</span>
                    </Check>
                  ))}
                </div>
              </fieldset>
            ))}
          </div>
        </>
      )}
    </SectionForm>
  );
};
