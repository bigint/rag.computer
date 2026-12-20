import { useState } from "react";
import { FormProblems } from "@/components/form-errors";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { UnsavedGuard } from "@/components/unsaved-guard";
import { onSubmit, problemsOf, useAction } from "@/lib/api/action";
import type { CollectionUpdate } from "@/lib/api/types";
import { updateCollection } from "../../changes";
import { useCollection } from "../frame";

export type Errors = Record<string, string[]> | undefined;

export type Built =
  | { ok: true; update: CollectionUpdate }
  | { ok: false; errors: Record<string, string[]> };

const edited = (form: HTMLFormElement): boolean => {
  return [...form.elements].some((el) =>
    el instanceof HTMLInputElement
      ? el.type === "checkbox" || el.type === "radio"
        ? el.checked !== el.defaultChecked
        : el.value !== el.defaultValue
      : el instanceof HTMLTextAreaElement
        ? el.value !== el.defaultValue
        : el instanceof HTMLSelectElement &&
          [...el.options].some((o) => o.selected !== o.defaultSelected)
  );
};

export const SectionForm = ({
  id,
  title,
  meta,
  notice,
  fields,
  build,
  note,
  children
}: {
  id: string;
  title: string;
  meta?: React.ReactNode;
  notice: string;
  fields: string[];
  build: (form: FormData) => Built;
  note?: React.ReactNode;
  children: (errors: Errors) => React.ReactNode;
}) => {
  const collection = useCollection();
  const [local, setLocal] = useState<Record<string, string[]> | undefined>();
  const save = useAction({
    run: (update: CollectionUpdate) =>
      updateCollection(collection.name, update),
    done: () => ({ notice })
  });
  const errors = local ?? problemsOf(save.error).errors;
  const [dirty, setDirty] = useState(false);
  const fresh = collection.updated_at;
  const [dirtyFor, setDirtyFor] = useState(fresh);
  if (dirtyFor !== fresh) {
    setDirtyFor(fresh);
    setDirty(false);
  }
  return (
    <Card as="section" id={id} aria-labelledby={`h-${id}`} className="min-w-0">
      <CardHeader id={`h-${id}`} title={title}>
        {meta && (
          <span className="text-xs font-normal text-ink-muted">{meta}</span>
        )}
      </CardHeader>
      <UnsavedGuard
        dirty={dirty}
        message={`Leave without saving the changes to ${title.toLowerCase()}?`}
      />
      <form
        key={fresh}
        onSubmit={onSubmit((form) => {
          const built = build(form);
          if (!built.ok) {
            setLocal(built.errors);
            return;
          }
          setLocal(undefined);
          save.mutate(built.update);
        })}
        onChange={(event) => setDirty(edited(event.currentTarget))}
        className="flex flex-col"
      >
        <div className="flex flex-col gap-4 p-4">
          <FormProblems error={save.error} fields={fields} />
          {children(errors)}
        </div>
        <CardFooter
          action={
            <Button
              type="submit"
              variant="primary"
              size="small"
              disabled={save.isPending}
            >
              Save
            </Button>
          }
        >
          {note}
        </CardFooter>
      </form>
    </Card>
  );
};
