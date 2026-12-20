import { useState } from "react";
import { FormActions } from "@/components/api-keys/form-actions";
import { FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { Field, Fields } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import type { CreateUserInput, Role } from "@/lib/api/types";
import { roleNames, roles } from "@/lib/role";
import { createUser } from "./changes";

const fields = ["email", "display_name", "password", "role"];

export const AddUserButton = () => {
  const [open, setOpen] = useState(false);
  const add = useAction({
    run: (input: CreateUserInput) => createUser(input),
    done: (user) => ({ notice: `${user.email} can sign in now.` })
  });
  const state = problemsOf(add.error);
  const close = () => {
    setOpen(false);
    add.reset();
  };
  return (
    <>
      <Button type="button" variant="primary" onClick={() => setOpen(true)}>
        <Icon name="plus" />
        Add user
      </Button>
      <Modal
        open={open}
        busy={add.isPending}
        onClose={close}
        title="Add user"
        description="They sign in with this email and password. Share the password with them yourself; they can change it in Settings."
      >
        <form
          className="flex flex-col gap-4"
          onSubmit={onSubmit((form, element) => {
            add.mutate(
              {
                email: field(form, "email").trim(),
                display_name: field(form, "display_name").trim() || undefined,
                password: field(form, "password"),
                role: field(form, "role") as Role
              },
              {
                onSuccess: () => {
                  element.reset();
                  setOpen(false);
                }
              }
            );
          })}
        >
          <FormProblems error={add.error} fields={fields} />
          <Fields>
            <Field label="Email" name="email" errors={state.errors}>
              <input
                type="email"
                id="email"
                name="email"
                required
                autoComplete="off"
                className="max-w-none"
                data-autofocus=""
              />
            </Field>
            <Field label="Name" name="display_name" errors={state.errors}>
              <input
                type="text"
                id="display_name"
                name="display_name"
                autoComplete="off"
                className="max-w-none"
              />
            </Field>
            <Field
              label="Password"
              hint="8–256 characters."
              name="password"
              errors={state.errors}
            >
              <input
                type="password"
                id="password"
                name="password"
                required
                minLength={8}
                maxLength={256}
                autoComplete="new-password"
                className="max-w-none"
              />
            </Field>
            <Field label="Role" name="role" errors={state.errors}>
              <select id="role" name="role" defaultValue="member">
                {roles.map((r) => (
                  <option key={r} value={r}>
                    {roleNames[r]}
                  </option>
                ))}
              </select>
            </Field>
          </Fields>
          <FormActions
            busy={add.isPending}
            submit="Add user"
            onCancel={close}
          />
        </form>
      </Modal>
    </>
  );
};
