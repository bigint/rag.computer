import { FormActions } from "@/components/api-keys/form-actions";
import { FormProblems } from "@/components/form-errors";
import { Field } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import {
  clear,
  field,
  onSubmit,
  problemsOf,
  useAction
} from "@/lib/api/action";
import type { User } from "@/lib/api/types";
import { updateUser } from "./changes";

export const PasswordModal = ({
  user,
  open,
  onClose
}: {
  user: User;
  open: boolean;
  onClose: () => void;
}) => {
  const save = useAction({
    run: (password: string) => updateUser(user.id, { password }),
    done: (changed) => ({
      notice: `Password set for ${changed.email}. They were signed out.`
    })
  });
  const state = problemsOf(save.error);
  const close = () => {
    onClose();
    save.reset();
  };
  const id = `password-${user.id}`;
  return (
    <Modal
      open={open}
      busy={save.isPending}
      onClose={close}
      title={`Set a password for ${user.display_name || user.email}`}
      description="Their sessions end now. Share the new password with them yourself."
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={onSubmit((form, element) => {
          const password = field(form, "password");
          clear(element, "password");
          save.mutate(password, { onSuccess: close });
        })}
      >
        <FormProblems error={save.error} fields={["password"]} />
        <Field
          label="New password"
          hint="8–256 characters."
          name="password"
          htmlFor={id}
          errors={state.errors}
        >
          <input
            type="password"
            id={id}
            name="password"
            required
            minLength={8}
            maxLength={256}
            autoComplete="new-password"
            className="max-w-none"
            data-autofocus=""
          />
        </Field>
        <FormActions
          busy={save.isPending}
          submit="Set password"
          onCancel={close}
        />
      </form>
    </Modal>
  );
};
