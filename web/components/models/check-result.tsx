import { Alert } from "@/components/ui/alert";
import type { Check } from "./check";

export const CheckResult = ({
  check,
  subject,
  onDismiss
}: {
  check: Check;
  subject?: string;
  onDismiss?: () => void;
}) => {
  return (
    <Alert
      tone={check.ok ? "ok" : "bad"}
      title={`${subject ? `${subject}: ` : ""}${
        check.ok
          ? "The provider accepted these credentials."
          : "The provider check failed."
      }`}
      actions={
        onDismiss && (
          <button
            type="button"
            onClick={onDismiss}
            className="cursor-pointer text-xs text-ink-muted underline decoration-ink-subtle underline-offset-2 hover:text-ink"
          >
            Dismiss
          </button>
        )
      }
    >
      <p className="wrap-anywhere">{check.message}</p>
      {check.code && (
        <p className="text-xs text-ink-muted">
          Code <span className="font-mono text-ink">{check.code}</span>
        </p>
      )}
    </Alert>
  );
};
