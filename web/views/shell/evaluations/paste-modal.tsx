import { useId, useState } from "react";
import { textareaClass } from "@/components/evaluations/textarea";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { pluralize } from "@/lib/text";
import { type CaseRow, parseCases } from "./cases";

const example = `[
  { "query": "How long do refunds take?", "relevant_ids": ["01a2…"] }
]

query,relevant_ids
How long do refunds take?,01a2…;01a3…`;

export const PasteModal = ({
  open,
  onClose,
  onCases
}: {
  open: boolean;
  onClose: () => void;
  onCases: (rows: CaseRow[]) => void;
}) => {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Paste cases"
      description="A JSON array of { query, relevant_ids }, or CSV with the query first and its relevant ids after it, split by commas, semicolons or bars. The pasted cases replace the ones in the editor."
    >
      {open && <PasteForm onClose={onClose} onCases={onCases} />}
    </Modal>
  );
};

const PasteForm = ({
  onClose,
  onCases
}: {
  onClose: () => void;
  onCases: (rows: CaseRow[]) => void;
}) => {
  const id = useId();
  const [text, setText] = useState("");
  const [problem, setProblem] = useState<string | null>(null);
  const [preview, setPreview] = useState<number | null>(null);
  const read = (value: string) => {
    setText(value);
    setProblem(null);
    try {
      setPreview(value.trim() === "" ? null : parseCases(value).length);
    } catch {
      setPreview(null);
    }
  };
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        try {
          onCases(parseCases(text));
          onClose();
        } catch (error) {
          setProblem(
            error instanceof Error
              ? error.message
              : "Those cases couldn't be read."
          );
        }
      }}
    >
      {problem && <Alert tone="bad">{problem}</Alert>}
      <Field
        label="Cases"
        name="cases"
        htmlFor={id}
        hint={
          preview === null
            ? "Nothing readable yet."
            : `${pluralize(preview, "case")} ready to load.`
        }
      >
        <textarea
          id={id}
          name="cases"
          rows={10}
          spellCheck={false}
          className={textareaClass}
          placeholder={example}
          value={text}
          onChange={(e) => read(e.currentTarget.value)}
          data-autofocus=""
        />
      </Field>
      <div className="flex flex-wrap justify-end gap-2">
        <Button type="button" variant="plain" size="small" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" variant="primary" size="small">
          Load cases
        </Button>
      </div>
    </form>
  );
};
