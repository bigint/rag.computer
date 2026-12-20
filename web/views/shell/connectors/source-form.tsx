import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { FormActions } from "@/components/api-keys/form-actions";
import { FormProblems } from "@/components/form-errors";
import { Check, Field, Fields, Hint } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import { connectorQueries } from "@/lib/api/queries-connectors";
import type {
  ConnectorSource,
  ConnectorSourceInput,
  JsonValue
} from "@/lib/api/types";
import { createSource, updateSource } from "./changes";
import { intervals } from "./looks";

const fields = [
  "collection_name",
  "bucket",
  "prefix",
  "region",
  "endpoint_url",
  "access_key_id",
  "secret_access_key",
  "session_token",
  "sync_interval_hours"
];

const optional = (text: string): string | undefined => text.trim() || undefined;

export const SourceFormModal = ({
  source,
  collection: preset = "",
  open,
  onClose,
  onSaved
}: {
  source?: ConnectorSource;
  collection?: string;
  open: boolean;
  onClose: () => void;
  onSaved?: (source: ConnectorSource) => void;
}) => {
  const collections = useQuery({
    ...connectorQueries.collections(),
    enabled: open
  });
  const [collection, setCollection] = useState(
    source?.collection_name ?? preset
  );
  const [scheduled, setScheduled] = useState(source?.schedule_enabled ?? true);
  const tenantField = collections.data?.collections.find(
    (c) => c.name === collection
  )?.tenant_field;
  const save = useAction({
    run: async (form: FormData): Promise<ConnectorSource> => {
      const tenant = field(form, "tenant").trim();
      const metadata: Record<string, JsonValue> = { ...source?.metadata };
      if (tenantField) {
        if (tenant) metadata[tenantField] = tenant;
        else delete metadata[tenantField];
      }
      const common = {
        bucket: field(form, "bucket").trim(),
        prefix: field(form, "prefix").trim(),
        region: optional(field(form, "region")) ?? null,
        endpoint_url: optional(field(form, "endpoint_url")) ?? null,
        force_path_style: form.get("force_path_style") === "on",
        schedule_enabled: scheduled,
        sync_interval_hours: Number(field(form, "sync_interval_hours") || 24),
        metadata
      };
      if (source) {
        return updateSource(source.id, {
          ...common,
          access_key_id: optional(field(form, "access_key_id")),
          secret_access_key: optional(field(form, "secret_access_key")),
          session_token: optional(field(form, "session_token"))
        });
      }
      return createSource({
        ...common,
        collection_name: collection,
        access_key_id: field(form, "access_key_id").trim(),
        secret_access_key: field(form, "secret_access_key").trim(),
        session_token: optional(field(form, "session_token")) ?? null
      } satisfies ConnectorSourceInput);
    },
    done: (saved) => ({
      notice: source
        ? `${saved.root_name} saved.`
        : `${saved.root_name} added. The first sync has started.`
    })
  });
  const state = problemsOf(save.error);
  const close = () => {
    onClose();
    save.reset();
  };
  const id = source?.id ?? "new";
  const interval = source?.sync_interval_hours ?? 24;
  const choices = intervals.some((i) => i.hours === interval)
    ? intervals
    : [...intervals, { hours: interval, label: `Every ${interval} hours` }];
  return (
    <Modal
      open={open}
      busy={save.isPending}
      onClose={close}
      title={source ? `Edit ${source.root_name}` : "Add S3 source"}
      description={
        source
          ? "Leave the keys blank to keep the ones saved. bigRAG checks the bucket before saving."
          : "Mirrors a bucket prefix into a collection: new and changed files are ingested, removed ones deleted. bigRAG checks the bucket before saving."
      }
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={onSubmit((form) =>
          save.mutate(form, {
            onSuccess: (saved) => {
              close();
              onSaved?.(saved);
            }
          })
        )}
      >
        <FormProblems error={save.error} fields={fields} />
        <Fields>
          {source ? (
            <p className="text-xs text-ink-muted">
              Collection{" "}
              <span className="font-mono text-ink">
                {source.collection_name}
              </span>
              . To mirror into another one, add a new source.
            </p>
          ) : (
            <Field
              label="Collection"
              name="collection_name"
              htmlFor={`collection-${id}`}
              errors={state.errors}
            >
              <select
                id={`collection-${id}`}
                name="collection_name"
                required
                value={collection}
                onChange={(e) => setCollection(e.currentTarget.value)}
                data-autofocus=""
              >
                <option value="" disabled>
                  Choose a collection
                </option>
                {collections.data?.collections.map((c) => (
                  <option key={c.name} value={c.name}>
                    {c.name}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <div className="grid grid-cols-2 gap-3">
            <Field
              label="Bucket"
              name="bucket"
              htmlFor={`bucket-${id}`}
              errors={state.errors}
            >
              <input
                type="text"
                id={`bucket-${id}`}
                name="bucket"
                required
                maxLength={255}
                defaultValue={source?.bucket}
                autoComplete="off"
                spellCheck={false}
                className="font-mono"
              />
            </Field>
            <Field
              label="Prefix"
              name="prefix"
              htmlFor={`prefix-${id}`}
              errors={state.errors}
            >
              <input
                type="text"
                id={`prefix-${id}`}
                name="prefix"
                maxLength={1024}
                defaultValue={source?.prefix}
                placeholder="docs/"
                autoComplete="off"
                spellCheck={false}
                className="font-mono"
              />
            </Field>
          </div>
          <Field
            label="Endpoint URL"
            hint="Leave blank for AWS. For R2, MinIO and other S3-compatible stores, their endpoint."
            name="endpoint_url"
            htmlFor={`endpoint-${id}`}
            errors={state.errors}
          >
            <input
              type="url"
              id={`endpoint-${id}`}
              name="endpoint_url"
              maxLength={500}
              defaultValue={source?.endpoint_url ?? ""}
              placeholder="https://<account>.r2.cloudflarestorage.com"
              autoComplete="off"
              spellCheck={false}
              className="max-w-none font-mono"
            />
          </Field>
          <div className="grid grid-cols-2 items-end gap-3">
            <Field
              label="Region"
              name="region"
              htmlFor={`region-${id}`}
              errors={state.errors}
            >
              <input
                type="text"
                id={`region-${id}`}
                name="region"
                maxLength={100}
                defaultValue={source?.region ?? "us-east-1"}
                autoComplete="off"
                spellCheck={false}
                className="font-mono"
              />
            </Field>
            <div className="pb-1.5">
              <Check align="center">
                <input
                  type="checkbox"
                  name="force_path_style"
                  defaultChecked={source?.force_path_style ?? false}
                />
                Path-style URLs
              </Check>
            </div>
          </div>
          <Field
            label="Access key ID"
            name="access_key_id"
            htmlFor={`access-${id}`}
            errors={state.errors}
          >
            <input
              type="text"
              id={`access-${id}`}
              name="access_key_id"
              required={!source}
              maxLength={500}
              placeholder={source ? "Saved; leave blank to keep" : undefined}
              autoComplete="off"
              spellCheck={false}
              className="max-w-none font-mono"
            />
          </Field>
          <Field
            label="Secret access key"
            name="secret_access_key"
            htmlFor={`secret-${id}`}
            errors={state.errors}
          >
            <input
              type="password"
              id={`secret-${id}`}
              name="secret_access_key"
              required={!source}
              maxLength={5000}
              placeholder={source ? "Saved; leave blank to keep" : undefined}
              autoComplete="new-password"
              className="max-w-none font-mono"
            />
          </Field>
          <Field
            label="Session token"
            hint="Only for temporary credentials."
            name="session_token"
            htmlFor={`token-${id}`}
            errors={state.errors}
          >
            <input
              type="password"
              id={`token-${id}`}
              name="session_token"
              maxLength={5000}
              autoComplete="new-password"
              className="max-w-none font-mono"
            />
          </Field>
          <div className="flex flex-col gap-1.5">
            <Check align="center">
              <input
                type="checkbox"
                checked={scheduled}
                onChange={(e) => setScheduled(e.currentTarget.checked)}
              />
              Sync on a schedule
            </Check>
            <select
              name="sync_interval_hours"
              aria-label="How often"
              defaultValue={String(interval)}
              className="w-auto"
            >
              {choices.map((i) => (
                <option key={i.hours} value={i.hours}>
                  {i.label}
                </option>
              ))}
            </select>
            <Hint>“Sync now” works either way.</Hint>
          </div>
          {tenantField && (
            <Field
              label="Tenant"
              hint={`Set as ${tenantField} on every document from this source.`}
              name="tenant"
              htmlFor={`tenant-${id}`}
              errors={state.errors}
            >
              <input
                type="text"
                id={`tenant-${id}`}
                name="tenant"
                defaultValue={
                  typeof source?.metadata[tenantField] === "string"
                    ? (source.metadata[tenantField] as string)
                    : ""
                }
                autoComplete="off"
                className="font-mono"
              />
            </Field>
          )}
        </Fields>
        <FormActions
          busy={save.isPending}
          submit={source ? "Check and save" : "Check and add"}
          onCancel={close}
        />
      </form>
    </Modal>
  );
};
