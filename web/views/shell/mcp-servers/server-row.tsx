import { useState } from "react";
import { ConfirmButton } from "@/components/confirm-button";
import { TimeAgo } from "@/components/page";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/api/action";
import type { MCPServer } from "@/lib/api/types";
import { deleteServer, rotateServer } from "./changes";
import { ServerFormModal } from "./server-form";

export const ServerRow = ({
  server,
  onConnect
}: {
  server: MCPServer;
  onConnect: (
    server: MCPServer,
    secret: string | null,
    rotated: boolean
  ) => void;
}) => {
  const [editing, setEditing] = useState(false);
  const rotate = useAction({
    run: () => rotateServer(server.id),
    alert: true
  });
  const remove = useAction({
    run: () => deleteServer(server.id),
    done: () => ({ notice: `${server.title} removed.` }),
    alert: true
  });
  const busy = rotate.isPending || remove.isPending;
  return (
    <tr>
      <th scope="row" className="whitespace-nowrap">
        <div className="font-medium">{server.title}</div>
        <div className="font-mono text-xs font-normal text-ink-muted">
          {server.server_name}
        </div>
      </th>
      <td className="whitespace-nowrap">
        {server.collection ? (
          <span className="font-mono text-xs">{server.collection}</span>
        ) : (
          <span className="text-ink-muted">Any</span>
        )}
      </td>
      <td className="text-xs whitespace-nowrap">
        <div className="font-mono">{server.key_prefix}…</div>
        <div className="text-ink-muted">
          Used <TimeAgo time={server.last_used_at} />
        </div>
      </td>
      <td>
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            size="small"
            onClick={() => onConnect(server, null, false)}
          >
            Connect
          </Button>
          <Button type="button" size="small" onClick={() => setEditing(true)}>
            Edit
          </Button>
          <ConfirmButton
            size="small"
            message={`Rotate the key for ${server.title}?`}
            detail="The current key stops working at once. Paste the new config into the client."
            disabled={busy}
            onConfirm={() =>
              rotate.mutate(undefined, {
                onSuccess: (rotated) => onConnect(server, rotated.api_key, true)
              })
            }
          >
            Rotate
          </ConfirmButton>
          <ConfirmButton
            variant="danger"
            size="small"
            message={`Remove ${server.title}?`}
            detail="Its key stops working at once, and the client loses its bigRAG tools."
            disabled={busy}
            onConfirm={() => remove.mutate()}
          >
            Remove
          </ConfirmButton>
        </div>
        <ServerFormModal
          server={server}
          open={editing}
          onClose={() => setEditing(false)}
        />
      </td>
    </tr>
  );
};
