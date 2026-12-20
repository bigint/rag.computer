import { useMutation } from "@tanstack/react-query";
import { AuthCard } from "@/components/auth/auth-page";
import { ErrorSummary } from "@/components/form-errors";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { clear, onSubmit, problemsOf } from "@/lib/api/action";
import { isStatus } from "@/lib/api/client";
import { startOver } from "@/lib/api/query-client";
import { setUp } from "./changes";

const labels: Record<string, string> = {
  setup_code: "Setup code",
  display_name: "Name",
  email: "Email",
  password: "Password"
};

export const AccountStep = ({ onDone }: { onDone: () => void }) => {
  const create = useMutation({
    mutationFn: setUp,
    meta: { signingIn: true },
    onSuccess: onDone,
    onError: (error) => {
      if (isStatus(error, 409)) startOver("/sign-in");
    }
  });
  const { error, errors } = problemsOf(create.error);
  return (
    <>
      {error && (
        <Alert tone="bad">
          <p>{error}</p>
        </Alert>
      )}
      <AuthCard label="Create account">
        <form
          onSubmit={onSubmit((fields, form) =>
            create.mutate(fields, {
              onError: () => clear(form, "setup_code", "password")
            })
          )}
        >
          <Fields>
            <ErrorSummary errors={errors} labels={labels} />
            <Field
              label="Setup code"
              hint={
                <>
                  Printed in the server log, or run{" "}
                  <code>bigrag setup-code</code>.
                </>
              }
              name="setup_code"
              errors={errors}
            >
              <input
                type="text"
                name="setup_code"
                id="setup_code"
                required
                autoComplete="off"
                spellCheck={false}
                className="font-mono"
              />
            </Field>
            <Field label="Name" name="display_name" errors={errors}>
              <input
                type="text"
                name="display_name"
                id="display_name"
                required
                maxLength={120}
                autoComplete="name"
              />
            </Field>
            <Field label="Email" name="email" errors={errors}>
              <input
                type="email"
                name="email"
                id="email"
                required
                autoComplete="username"
              />
            </Field>
            <Field
              label="Password"
              hint="8–256 characters. A passphrase works well."
              name="password"
              errors={errors}
            >
              <input
                type="password"
                name="password"
                id="password"
                required
                autoComplete="new-password"
                minLength={8}
                maxLength={256}
              />
            </Field>
            <Button
              type="submit"
              variant="primary"
              block
              disabled={create.isPending || create.isSuccess}
            >
              Create account
            </Button>
          </Fields>
        </form>
      </AuthCard>
    </>
  );
};
