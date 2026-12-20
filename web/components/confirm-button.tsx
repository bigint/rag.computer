import { useState } from "react";
import { Button, type ButtonProps } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";

const wordsOf = (children: React.ReactNode): string | null => {
  const parts = Array.isArray(children) ? children : [children];
  if (!parts.every((p) => typeof p === "string" || typeof p === "number"))
    return null;
  return parts.join("").trim() || null;
};

export const ConfirmButton = ({
  message,
  detail,
  confirmLabel,
  cancelLabel,
  typeToConfirm,
  onConfirm,
  children,
  ...props
}: {
  message: string;
  detail: React.ReactNode;
  confirmLabel?: string;
  cancelLabel?: string;
  typeToConfirm?: string;
  onConfirm: () => void;
} & Omit<ButtonProps, "type" | "onClick">) => {
  const [asking, setAsking] = useState(false);
  const danger = props.variant === "danger" || props.variant === "plain-danger";
  return (
    <>
      <Button
        type="button"
        aria-haspopup="dialog"
        onClick={() => setAsking(true)}
        {...props}
      >
        {children}
      </Button>
      <ConfirmDialog
        open={asking}
        onCancel={() => setAsking(false)}
        title={message}
        detail={detail}
        confirmLabel={confirmLabel ?? wordsOf(children) ?? "Confirm"}
        cancelLabel={cancelLabel}
        danger={danger}
        typeToConfirm={typeToConfirm}
        onConfirm={onConfirm}
      />
    </>
  );
};
