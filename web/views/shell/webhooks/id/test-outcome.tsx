import { Alert } from "@/components/ui/alert";
import type { WebhookTestResult } from "@/lib/api/types";

export const TestOutcome = ({
  result,
  what
}: {
  result: WebhookTestResult;
  what: string;
}) => {
  if (result.status === "delivered") {
    return (
      <Alert tone="ok" title={`${what} delivered.`}>
        <p>The endpoint answered {result.status_code}.</p>
      </Alert>
    );
  }
  return (
    <Alert tone="bad" title={`${what} failed.`}>
      <p>
        {result.status_code
          ? `The endpoint answered ${result.status_code}.`
          : "The endpoint didn't answer."}
        {result.error ? ` ${result.error}` : ""}
      </p>
    </Alert>
  );
};
