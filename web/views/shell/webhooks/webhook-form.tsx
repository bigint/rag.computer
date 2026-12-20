import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { FormActions } from "@/components/api-keys/form-actions";
import { FieldErrors, FormProblems } from "@/components/form-errors";
import { Check, Field, Fields, Hint } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import { queries } from "@/lib/api/queries";
import type { CreatedWebhook, Webhook } from "@/lib/api/types";
import { createWebhook, updateWebhook } from "./changes";
import { allEvents, eventGroups } from "./events";

const fields = ["url", "events", "collections"];

type Input = { url: string; events: string[]; collections: string[] | null };

const legend = "text-xs font-medium text-ink-muted";

export const WebhookFormModal = ({
  webhook,
  open,
  onClose,
  onCreated
}: {
  webhook?: Webhook;
  open: boolean;
  onClose: () => void;
  onCreated?: (created: CreatedWebhook) => void;
}) => {
  const [events, setEvents] = useState<string[]>(webhook?.events ?? allEvents);
  const [only, setOnly] = useState<string[] | null>(
    webhook?.collections ?? null
  );
  const names = useQuery({
    ...queries.collectionNames("", 1000),
    enabled: open
  });
  const save = useAction({
    run: async (input: Input): Promise<Webhook | CreatedWebhook> => {
      if (webhook)
        return updateWebhook(webhook.id, {
          url: input.url,
          events: input.events,
          collections: input.collections ?? []
        });
      return createWebhook({
        url: input.url,
        events: input.events,
        collections: input.collections ?? undefined
      });
    },
    done: () => ({ notice: webhook ? "Webhook saved." : undefined })
  });
  const state = problemsOf(save.error);
  const close = () => {
    onClose();
    save.reset();
    setEvents(webhook?.events ?? allEvents);
    setOnly(webhook?.collections ?? null);
  };
  const flip = (list: string[], item: string, on: boolean) =>
    on
      ? [...list.filter((x) => x !== item), item]
      : list.filter((x) => x !== item);
  const id = webhook?.id ?? "new";
  const collections = names.data?.collections.map((c) => c.name) ?? [];
  const known = [...new Set([...collections, ...(only ?? [])])];
  return (
    <Modal
      open={open}
      busy={save.isPending}
      onClose={close}
      title={webhook ? "Edit webhook" : "New webhook"}
      description="bigRAG POSTs a signed JSON body to the URL when a chosen event happens, and retries failures up to three times."
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={onSubmit((form) => {
          save.mutate(
            {
              url: field(form, "url").trim(),
              events,
              collections: only && only.length > 0 ? only : null
            },
            {
              onSuccess: (saved) => {
                close();
                if ("secret" in saved) onCreated?.(saved);
              }
            }
          );
        })}
      >
        <FormProblems error={save.error} fields={fields} />
        <Fields>
          <Field
            label="URL"
            hint="HTTPS, on a public address."
            name="url"
            htmlFor={`url-${id}`}
            errors={state.errors}
          >
            <input
              type="url"
              id={`url-${id}`}
              name="url"
              required
              maxLength={2048}
              defaultValue={webhook?.url}
              placeholder="https://example.com/hooks/bigrag"
              autoComplete="off"
              spellCheck={false}
              className="max-w-none font-mono"
              data-autofocus=""
            />
          </Field>
          <fieldset className="flex flex-col gap-2">
            <legend className={legend}>Events</legend>
            {eventGroups.map((group) => (
              <div
                key={group.label}
                className="flex flex-wrap items-center gap-x-4 gap-y-1.5"
              >
                <span className="w-28 shrink-0 text-xs text-ink-muted">
                  {group.label}
                </span>
                {group.events.map(({ event, label }) => (
                  <Check key={event} align="center">
                    <input
                      type="checkbox"
                      aria-label={`${group.label}: ${label}`}
                      checked={events.includes(event)}
                      onChange={(e) =>
                        setEvents(flip(events, event, e.currentTarget.checked))
                      }
                    />
                    <span className="text-xs">{label}</span>
                  </Check>
                ))}
              </div>
            ))}
            <FieldErrors errors={state.errors} name="events" />
          </fieldset>
          <fieldset className="flex flex-col gap-2">
            <legend className={legend}>Collections</legend>
            <Check align="center">
              <input
                type="radio"
                name={`scope-${id}`}
                checked={only === null}
                onChange={() => setOnly(null)}
              />
              All collections, including new ones
            </Check>
            <Check align="center">
              <input
                type="radio"
                name={`scope-${id}`}
                checked={only !== null}
                onChange={() => setOnly(only ?? [])}
              />
              Only these
            </Check>
            {only !== null && (
              <div className="ms-6 flex max-h-40 flex-col gap-1.5 overflow-y-auto">
                {known.length === 0 && <Hint>No collections yet.</Hint>}
                {known.map((name) => (
                  <Check key={name} align="center">
                    <input
                      type="checkbox"
                      checked={only.includes(name)}
                      onChange={(e) =>
                        setOnly(flip(only, name, e.currentTarget.checked))
                      }
                    />
                    <span className="font-mono text-xs">{name}</span>
                  </Check>
                ))}
              </div>
            )}
            <Hint>Connector events count for the source's collection.</Hint>
            <FieldErrors errors={state.errors} name="collections" />
          </fieldset>
        </Fields>
        <FormActions
          busy={save.isPending}
          submit={webhook ? "Save" : "Make webhook"}
          onCancel={close}
        />
      </form>
    </Modal>
  );
};
