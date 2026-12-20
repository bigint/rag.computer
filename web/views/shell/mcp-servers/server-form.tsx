import { useQuery } from "@tanstack/react-query";
import { FormActions } from "@/components/api-keys/form-actions";
import { FormProblems } from "@/components/form-errors";
import { Field, Fields } from "@/components/ui/field";
import { Modal } from "@/components/ui/modal";
import { field, onSubmit, problemsOf, useAction } from "@/lib/api/action";
import { queries } from "@/lib/api/queries";
import type { CreatedMCPServer, MCPServer } from "@/lib/api/types";
import { createServer, updateServer } from "./changes";

const fields = ["title", "server_name", "collection"];

type Input = { title: string; server_name: string; collection: string };

export const ServerFormModal = ({
  server,
  open,
  onClose,
  onCreated
}: {
  server?: MCPServer;
  open: boolean;
  onClose: () => void;
  onCreated?: (created: CreatedMCPServer) => void;
}) => {
  const names = useQuery({
    ...queries.collectionNames("", 1000),
    enabled: open
  });
  const save = useAction({
    run: async (input: Input): Promise<CreatedMCPServer | MCPServer> => {
      if (server) return updateServer(server.id, input);
      return createServer({
        ...input,
        collection: input.collection || undefined
      });
    },
    done: (saved) => ({
      notice: server ? `${saved.title} saved.` : undefined
    })
  });
  const state = problemsOf(save.error);
  const close = () => {
    onClose();
    save.reset();
  };
  const id = server?.id ?? "new";
  return (
    <Modal
      open={open}
      busy={save.isPending}
      onClose={close}
      title={server ? `Edit ${server.title}` : "New MCP server"}
      description={
        server
          ? "The key stays the same. Clients pick up a new pin on their next call."
          : "Makes a read-only key for one MCP client, and the config to paste into it."
      }
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={onSubmit((form, element) => {
          save.mutate(
            {
              title: field(form, "title").trim(),
              server_name: field(form, "server_name").trim(),
              collection: field(form, "collection")
            },
            {
              onSuccess: (saved) => {
                element.reset();
                close();
                if ("api_key" in saved) onCreated?.(saved);
              }
            }
          );
        })}
      >
        <FormProblems error={save.error} fields={fields} />
        <Fields>
          <Field
            label="Title"
            name="title"
            htmlFor={`title-${id}`}
            errors={state.errors}
          >
            <input
              type="text"
              id={`title-${id}`}
              name="title"
              required
              maxLength={80}
              defaultValue={server?.title}
              placeholder="Cursor on my laptop"
              autoComplete="off"
              className="max-w-none"
              data-autofocus=""
            />
          </Field>
          <Field
            label="Server name"
            hint="What the client calls it: lowercase letters, digits and dashes."
            name="server_name"
            htmlFor={`server-name-${id}`}
            errors={state.errors}
          >
            <input
              type="text"
              id={`server-name-${id}`}
              name="server_name"
              required
              maxLength={60}
              pattern="[a-z0-9][a-z0-9\-]*"
              defaultValue={server?.server_name ?? "bigrag"}
              autoComplete="off"
              spellCheck={false}
              className="font-mono"
            />
          </Field>
          <Field
            label="Collection"
            hint="Pinned, the client gets tools for this collection alone."
            name="collection"
            htmlFor={`collection-${id}`}
            errors={state.errors}
          >
            <select
              id={`collection-${id}`}
              name="collection"
              defaultValue={server?.collection ?? ""}
            >
              <option value="">Any collection</option>
              {names.data?.collections.map((c) => (
                <option key={c.name} value={c.name}>
                  {c.name}
                </option>
              ))}
            </select>
          </Field>
        </Fields>
        <FormActions
          busy={save.isPending}
          submit={server ? "Save" : "Make server"}
          onCancel={close}
        />
      </form>
    </Modal>
  );
};
