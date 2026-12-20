import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { FormActions } from "@/components/api-keys/form-actions";
import { FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";
import { Field, Fields, Hint } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { Segmented, segment } from "@/components/ui/segmented";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import { queries } from "@/lib/api/queries";
import type { CreateAPIKeyInput, CreatedAPIKey } from "@/lib/api/types";
import { createKey } from "./changes";
import { ScopePicker } from "./scope-picker";
import { type Access, accessHints, accessNames, accessScopes } from "./scopes";

const fields = ["name", "scopes", "collection", "tenant", "expires_at"];

const expiries = [
  { value: "", label: "Never" },
  { value: "7", label: "In 7 days" },
  { value: "30", label: "In 30 days" },
  { value: "90", label: "In 90 days" },
  { value: "365", label: "In a year" },
  { value: "date", label: "On a date" }
];

const expiryOf = (choice: string, date: string): string | undefined => {
  if (choice === "") return undefined;
  if (choice === "date") {
    return date ? new Date(`${date}T23:59:59Z`).toISOString() : undefined;
  }
  return new Date(Date.now() + Number(choice) * 86_400_000).toISOString();
};

const tomorrow = (): string => {
  return new Date(Date.now() + 86_400_000).toISOString().slice(0, 10);
};

export const CreateKeyButton = ({
  onCreated
}: {
  onCreated: (key: CreatedAPIKey) => void;
}) => {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button type="button" variant="primary" onClick={() => setOpen(true)}>
        <Icon name="plus" />
        New API key
      </Button>
      <CreateKeyModal
        open={open}
        onClose={() => setOpen(false)}
        onCreated={onCreated}
      />
    </>
  );
};

const CreateKeyModal = ({
  open,
  onClose,
  onCreated
}: {
  open: boolean;
  onClose: () => void;
  onCreated: (key: CreatedAPIKey) => void;
}) => {
  const [access, setAccess] = useState<Access>("full");
  const [custom, setCustom] = useState<string[]>([]);
  const [expiry, setExpiry] = useState("");
  const names = useQuery({
    ...queries.collectionNames("", 1000),
    enabled: open
  });
  const create = useAction({
    run: (input: CreateAPIKeyInput) => createKey(input),
    done: (key) => ({ notice: `${key.name} made.` })
  });
  const state = problemsOf(create.error);
  const close = () => {
    onClose();
    create.reset();
    setAccess("full");
    setCustom([]);
    setExpiry("");
  };
  const scopes = access === "custom" ? custom : accessScopes[access];
  return (
    <Modal
      open={open}
      busy={create.isPending}
      onClose={close}
      title="New API key"
      description="For scripts, SDKs and other services. It acts with your account's access, narrowed by the scopes you pick."
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={onSubmit((form, element) => {
          create.mutate(
            {
              name: field(form, "name").trim(),
              scopes,
              collection: field(form, "collection") || undefined,
              tenant: field(form, "tenant").trim() || undefined,
              expires_at: expiryOf(expiry, field(form, "expires_on"))
            },
            {
              onSuccess: (key) => {
                element.reset();
                close();
                onCreated(key);
              }
            }
          );
        })}
      >
        <FormProblems error={create.error} fields={fields} />
        <Fields>
          <Field label="Name" name="name" errors={state.errors}>
            <input
              type="text"
              id="name"
              name="name"
              required
              maxLength={80}
              placeholder="Support bot"
              autoComplete="off"
              className="max-w-none"
              data-autofocus=""
            />
          </Field>
          <div className="flex flex-col gap-1.5">
            <span
              id="access-label"
              className="text-xs font-medium text-ink-muted"
            >
              Access
            </span>
            <Segmented
              aria-labelledby="access-label"
              role="group"
              className="self-start"
            >
              {(Object.keys(accessNames) as Access[]).map((value) => (
                <button
                  key={value}
                  type="button"
                  className={segment}
                  aria-pressed={access === value}
                  onClick={() => setAccess(value)}
                >
                  {accessNames[value]}
                </button>
              ))}
            </Segmented>
            <Hint>{accessHints[access]}</Hint>
            {access === "custom" && (
              <ScopePicker scopes={custom} onChange={setCustom} />
            )}
            {state.errors?.scopes && (
              <p role="alert" className="text-xs text-bad">
                Scopes {state.errors.scopes.join(", ")}.
              </p>
            )}
          </div>
          <Field
            label="Collection"
            hint="A pinned key sees only this collection; every other one answers 404."
            name="collection"
            htmlFor="key-collection"
            errors={state.errors}
          >
            <select id="key-collection" name="collection" defaultValue="">
              <option value="">Any collection</option>
              {names.data?.collections.map((c) => (
                <option key={c.name} value={c.name}>
                  {c.name}
                </option>
              ))}
            </select>
          </Field>
          <Field
            label="Tenant"
            hint="Optional. Searches with this key only see documents whose tenant field has this value."
            name="tenant"
            htmlFor="key-tenant"
            errors={state.errors}
          >
            <input
              type="text"
              id="key-tenant"
              name="tenant"
              maxLength={200}
              autoComplete="off"
              className="font-mono"
            />
          </Field>
          <Field
            label="Expires"
            name="expires_at"
            htmlFor="key-expiry"
            errors={state.errors}
          >
            <div className="flex flex-wrap gap-2">
              <select
                id="key-expiry"
                value={expiry}
                onChange={(e) => setExpiry(e.currentTarget.value)}
                className="w-auto"
              >
                {expiries.map((e) => (
                  <option key={e.value} value={e.value}>
                    {e.label}
                  </option>
                ))}
              </select>
              {expiry === "date" && (
                <input
                  type="date"
                  name="expires_on"
                  aria-label="Expiry date"
                  required
                  min={tomorrow()}
                  className="w-auto"
                />
              )}
            </div>
          </Field>
        </Fields>
        <FormActions
          busy={create.isPending}
          submit="Make key"
          onCancel={close}
        />
      </form>
    </Modal>
  );
};
