import { useRef } from "react";
import { FormProblems } from "@/components/form-errors";
import { Button } from "@/components/ui/button";
import { Card, CardBody, CardFooter, CardHeader } from "@/components/ui/card";
import { Field } from "@/components/ui/field";
import { onSubmit, problemsOf, useAction } from "@/lib/api/action";
import { startOver } from "@/lib/api/query-client";
import { changePassword } from "../changes";

export const PasswordCard = () => {
  const current = useRef<HTMLInputElement>(null);
  const next = useRef<HTMLInputElement>(null);
  const save = useAction({
    run: async () => {
      const now = current.current;
      const fresh = next.current;
      try {
        await changePassword({
          current_password: now?.value ?? "",
          new_password: fresh?.value ?? ""
        });
      } finally {
        if (now) now.value = "";
        if (fresh) fresh.value = "";
      }
    },
    done: () => {
      startOver("/sign-in");
      return { notice: "Password changed. Sign in again." };
    }
  });
  const state = problemsOf(save.error);
  return (
    <Card as="section" aria-labelledby="h-password" className="min-w-0">
      <CardHeader id="h-password" title="Password" />
      <form method="post" onSubmit={onSubmit(() => save.mutate())}>
        <CardBody>
          <FormProblems
            error={save.error}
            fields={["current_password", "new_password"]}
          />
          <Field
            label="Current password"
            name="current_password"
            errors={state.errors}
          >
            <input
              ref={current}
              type="password"
              name="current_password"
              id="current_password"
              required
              autoComplete="current-password"
            />
          </Field>
          <Field
            label="New password"
            hint="8–256 characters. Changing it signs you out everywhere."
            name="new_password"
            errors={state.errors}
          >
            <input
              ref={next}
              type="password"
              name="new_password"
              id="new_password"
              required
              autoComplete="new-password"
              minLength={8}
              maxLength={256}
            />
          </Field>
        </CardBody>
        <CardFooter
          action={
            <Button
              type="submit"
              variant="primary"
              size="small"
              disabled={save.isPending}
            >
              Change password
            </Button>
          }
        />
      </form>
    </Card>
  );
};
