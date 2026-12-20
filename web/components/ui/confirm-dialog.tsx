import { useId, useState } from "react";
import { Button } from "./button";
import { Field } from "./field";
import { Modal } from "./modal";

export const ConfirmDialog = ({
  open,
  onCancel,
  title,
  detail,
  confirmLabel,
  cancelLabel = "Cancel",
  danger = true,
  typeToConfirm,
  onConfirm
}: {
  open: boolean;
  onCancel: () => void;
  title: React.ReactNode;
  detail?: React.ReactNode;
  confirmLabel: string;
  cancelLabel?: string;
  danger?: boolean;
  typeToConfirm?: string;
  onConfirm: () => void;
}) => {
  return (
    <Modal open={open} onClose={onCancel} title={title} description={detail}>
      <Answer
        confirmLabel={confirmLabel}
        cancelLabel={cancelLabel}
        danger={danger}
        typeToConfirm={typeToConfirm}
        onCancel={onCancel}
        onConfirm={() => {
          onConfirm();
          onCancel();
        }}
      />
    </Modal>
  );
};

const Answer = ({
  confirmLabel,
  cancelLabel,
  danger,
  typeToConfirm,
  onCancel,
  onConfirm
}: {
  confirmLabel: string;
  cancelLabel: string;
  danger: boolean;
  typeToConfirm?: string;
  onCancel: () => void;
  onConfirm: () => void;
}) => {
  const [typed, setTyped] = useState("");
  const id = useId();
  const ready = !typeToConfirm || typed.trim() === typeToConfirm;
  return (
    <div className="flex flex-col gap-4">
      {typeToConfirm && (
        <Field
          label={
            <>
              Type <span className="font-mono text-ink">{typeToConfirm}</span>{" "}
              to confirm
            </>
          }
          name="confirm"
          htmlFor={id}
        >
          <input
            type="text"
            id={id}
            name="confirm"
            className="max-w-none font-mono"
            autoComplete="off"
            spellCheck={false}
            value={typed}
            onChange={(e) => setTyped(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key !== "Enter" || e.nativeEvent.isComposing) return;
              e.preventDefault();
              if (ready) onConfirm();
            }}
            data-autofocus=""
          />
        </Field>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <Button
          type="button"
          variant="plain"
          size="small"
          onClick={onCancel}
          data-autofocus={typeToConfirm ? undefined : ""}
        >
          {cancelLabel}
        </Button>
        <Button
          type="button"
          variant={danger ? "danger" : "primary"}
          size="small"
          disabled={!ready}
          onClick={onConfirm}
        >
          {confirmLabel}
        </Button>
      </div>
    </div>
  );
};
