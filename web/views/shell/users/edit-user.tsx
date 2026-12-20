import { FormActions } from "@/components/api-keys/form-actions";
import { FormProblems } from "@/components/form-errors";
import { Field, Fields } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import type { UpdateUserInput, User } from "@/lib/api/types";
import { updateUser } from "./changes";

export const EditUserModal = ({
  user,
  open,
  onClose
}: {
  user: User;
  open: boolean;
  onClose: () => void;
}) => {
  const save = useAction({
    run: (input: UpdateUserInput) => updateUser(user.id, input),
    done: (changed) => ({ notice: `${changed.email} saved.` })
  });
  const state = problemsOf(save.error);
  const close = () => {
    onClose();
    save.reset();
  };
  return (
    <Modal
      open={open}
      busy={save.isPending}
      onClose={close}
      title={`Edit ${user.display_name || user.email}`}
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={onSubmit((form) => {
          save.mutate(
            {
              email: field(form, "email").trim(),
              display_name: field(form, "display_name").trim()
            },
            { onSuccess: close }
          );
        })}
      >
        <FormProblems error={save.error} fields={["email", "display_name"]} />
        <Fields>
          <Field
            label="Email"
            name="email"
            htmlFor={`email-${user.id}`}
            errors={state.errors}
          >
            <input
              type="email"
              id={`email-${user.id}`}
              name="email"
              required
              defaultValue={user.email}
              autoComplete="off"
              className="max-w-none"
              data-autofocus=""
            />
          </Field>
          <Field
            label="Name"
            name="display_name"
            htmlFor={`name-${user.id}`}
            errors={state.errors}
          >
            <input
              type="text"
              id={`name-${user.id}`}
              name="display_name"
              defaultValue={user.display_name}
              autoComplete="off"
              className="max-w-none"
            />
          </Field>
        </Fields>
        <FormActions busy={save.isPending} submit="Save" onCancel={close} />
      </form>
    </Modal>
  );
};
