import { useMutation, useQuery } from "@tanstack/react-query";
import { Navigate } from "@tanstack/react-router";
import { AuthCard, AuthPage } from "@/components/auth/auth-page";
import { Pending } from "@/components/pending";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { clear, onSubmit, problemsOf } from "@/lib/api/action";
import { queries } from "@/lib/api/queries";
import { startOver } from "@/lib/api/query-client";
import { useSearchParams } from "@/lib/navigation";
import { safeReturnTo } from "@/lib/return-to";
import { signIn } from "./changes";

export const SignIn = () => {
  const status = useQuery(queries.setupStatus());
  const returnTo = safeReturnTo(useSearchParams().get("return_to"));
  if (status.data?.needs_setup) return <Navigate to="/setup" replace />;
  if (!status.data) return <Pending queries={[status]} />;
  return (
    <AuthPage
      version={status.data.version}
      title="Sign in to bigRAG"
      intro="Collections, documents and retrieval for this instance."
    >
      <SignInForm returnTo={returnTo} />
    </AuthPage>
  );
};

const SignInForm = ({ returnTo }: { returnTo: string }) => {
  const session = useMutation({
    mutationFn: signIn,
    meta: { signingIn: true },
    onSuccess: () => startOver(returnTo)
  });
  const { error, errors } = problemsOf(session.error);
  const why = error ?? (errors ? "Check the email and password." : undefined);
  return (
    <>
      {why && (
        <div id="sign-in-error">
          <Alert tone="bad">
            <p>{why}</p>
          </Alert>
        </div>
      )}
      <AuthCard label="Sign in">
        <form
          onSubmit={onSubmit((fields, form) =>
            session.mutate(fields, {
              onError: () => {
                clear(form, "password");
                const password = form.elements.namedItem("password");
                if (password instanceof HTMLInputElement) password.focus();
              }
            })
          )}
        >
          <Fields>
            <Field label="Email" name="email">
              <input
                type="email"
                name="email"
                id="email"
                required
                autoComplete="username"
              />
            </Field>
            <Field label="Password" name="password">
              <input
                type="password"
                name="password"
                id="password"
                required
                autoComplete="current-password"
                aria-invalid={why ? true : undefined}
                aria-describedby={why ? "sign-in-error" : undefined}
                maxLength={256}
              />
            </Field>
            <Button
              type="submit"
              variant="primary"
              block
              disabled={session.isPending || session.isSuccess}
            >
              Sign in
            </Button>
          </Fields>
        </form>
      </AuthCard>
    </>
  );
};
