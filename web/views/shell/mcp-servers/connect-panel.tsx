import { useState } from "react";
import { CodeBlock } from "@/components/code-block";
import { CopyButton } from "@/components/copy-button";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Segmented, segment } from "@/components/ui/segmented";
import type { MCPServer } from "@/lib/api/types";
import {
  type Client,
  clientNames,
  scopedTools,
  snippetFor,
  unscopedTools
} from "./snippets";

const placeholder = "YOUR_MCP_KEY";

export const ConnectPanel = ({
  server,
  secret,
  rotated,
  onDone
}: {
  server: MCPServer;
  secret: string | null;
  rotated: boolean;
  onDone: () => void;
}) => {
  const [client, setClient] = useState<Client>("cursor");
  const origin = window.location.origin;
  const snippet = snippetFor(
    client,
    server.server_name,
    origin,
    secret ?? placeholder
  );
  const tools = server.collection ? scopedTools : unscopedTools;
  return (
    <Card as="section" aria-labelledby="h-connect" className="min-w-0">
      <CardHeader id="h-connect" title={`Connect ${server.title}`}>
        <Button type="button" size="small" variant="plain" onClick={onDone}>
          Done
        </Button>
      </CardHeader>
      <CardBody>
        {secret ? (
          <Alert
            tone="ok"
            title={
              rotated
                ? "New key made. The old one stopped working."
                : "MCP server made."
            }
            actions={<CopyButton text={secret} label="Copy key" />}
          >
            <p>
              Copy the key now, or paste a config below: it isn't shown again.
            </p>
            <code className="block rounded-md border border-ok-line bg-canvas px-2.5 py-1.5 break-all text-ink">
              {secret}
            </code>
          </Alert>
        ) : (
          <Alert tone="info" title="The key isn't shown again.">
            <p>
              Replace <code>{placeholder}</code> with the key you saved when
              this server was made ({server.key_prefix}…), or rotate it to get a
              new one.
            </p>
          </Alert>
        )}
        <div className="flex flex-col gap-2">
          <Segmented aria-label="Client" role="group" className="self-start">
            {(Object.keys(clientNames) as Client[]).map((value) => (
              <button
                key={value}
                type="button"
                className={segment}
                aria-pressed={client === value}
                onClick={() => setClient(value)}
              >
                {clientNames[value]}
              </button>
            ))}
          </Segmented>
          <p className="text-xs text-ink-muted">{snippet.note}</p>
          <CodeBlock label={snippet.label} code={snippet.code} />
        </div>
        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-semibold">
            {server.collection
              ? `Tools, pinned to ${server.collection}`
              : "Tools"}
          </h3>
          <ul className="flex flex-col divide-y divide-line rounded-md border border-line">
            {tools.map(([name, what]) => (
              <li
                key={name}
                className="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 px-3 py-2"
              >
                <code className="w-48 shrink-0 text-ink">{name}</code>
                <span className="text-ink-muted">{what}</span>
              </li>
            ))}
          </ul>
          <p className="text-xs text-ink-muted">
            The key can read collections and documents and search; it can't
            change anything.
          </p>
        </div>
      </CardBody>
    </Card>
  );
};
