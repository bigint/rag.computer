import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { EmptyState, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { Table, TableWrap } from "@/components/ui/table";
import { AdminsOnly } from "@/components/users/admins-only";
import { queries } from "@/lib/api/queries";
import { mcpQueries } from "@/lib/api/queries-mcp";
import type { CreatedMCPServer, MCPServer } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { ConnectPanel } from "./connect-panel";
import { ServerFormModal } from "./server-form";
import { ServerRow } from "./server-row";

type Connecting = { id: string; secret: string | null; rotated: boolean };

export const McpServersView = () => {
  useCrumbs([{ label: "MCP servers", href: "/mcp-servers" }]);
  const me = useQuery(queries.me());
  const admin = me.data?.user.role === "admin";
  const servers = useQuery({ ...mcpQueries.list(), enabled: admin });
  const [creating, setCreating] = useState(false);
  const [connecting, setConnecting] = useState<Connecting | null>(null);
  if (me.data && !admin) {
    return (
      <AdminsOnly title="MCP servers" icon="mcp">
        Only admins can make MCP servers.
      </AdminsOnly>
    );
  }
  if (!servers.data) return <Pending queries={[me, servers]} />;
  const list = servers.data.servers;
  const connected = list.find((s) => s.id === connecting?.id);
  const created = (server: CreatedMCPServer) =>
    setConnecting({ id: server.id, secret: server.api_key, rotated: false });
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["keys"]} />
      <PageHeader
        title="MCP servers"
        meta={
          <span>
            Each one is a read-only key for an MCP client such as Cursor or
            Claude, served at <code>/mcp</code>. For scripts and SDKs, use{" "}
            <Link href="/api-keys">API keys</Link>.
          </span>
        }
      >
        <Button
          type="button"
          variant="primary"
          onClick={() => setCreating(true)}
        >
          <Icon name="plus" />
          New MCP server
        </Button>
      </PageHeader>
      <ServerFormModal
        open={creating}
        onClose={() => setCreating(false)}
        onCreated={created}
      />
      {connecting && connected && (
        <ConnectPanel
          key={`${connected.id}-${connecting.secret ?? ""}`}
          server={connected}
          secret={connecting.secret}
          rotated={connecting.rotated}
          onDone={() => setConnecting(null)}
        />
      )}
      {list.length === 0 ? (
        <EmptyState
          title="No MCP servers yet"
          icon="mcp"
          action={
            <Button
              type="button"
              variant="primary"
              onClick={() => setCreating(true)}
            >
              <Icon name="plus" />
              New MCP server
            </Button>
          }
        >
          Make one for each client you connect, so you can rotate or remove it
          on its own.
        </EmptyState>
      ) : (
        <ServersCard
          servers={list}
          onConnect={(server, secret, rotated) =>
            setConnecting({ id: server.id, secret, rotated })
          }
        />
      )}
    </div>
  );
};

const ServersCard = ({
  servers,
  onConnect
}: {
  servers: MCPServer[];
  onConnect: (
    server: MCPServer,
    secret: string | null,
    rotated: boolean
  ) => void;
}) => {
  return (
    <Card as="section" aria-labelledby="h-servers" className="min-w-0">
      <CardHeader id="h-servers" title="Servers">
        <span className="text-xs font-normal text-ink-muted">
          {pluralize(servers.length, "server")}
        </span>
      </CardHeader>
      <TableWrap flush>
        <Table className="w-full">
          <thead>
            <tr>
              <th scope="col">Server</th>
              <th scope="col">Collection</th>
              <th scope="col">Key</th>
              <th scope="col">
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {servers.map((server) => (
              <ServerRow
                key={server.id}
                server={server}
                onConnect={onConnect}
              />
            ))}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>
        Servers are yours: other admins see their own. Removing a user removes
        their servers.
      </CardFooter>
    </Card>
  );
};
