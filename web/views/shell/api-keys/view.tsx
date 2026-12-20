import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { useCrumbs } from "@/components/crumbs";
import { Link } from "@/components/link";
import { EmptyState, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { Table, TableWrap } from "@/components/ui/table";
import { AdminsOnly } from "@/components/users/admins-only";
import { queries } from "@/lib/api/queries";
import { keyQueries } from "@/lib/api/queries-keys";
import type { APIKey, CreatedAPIKey } from "@/lib/api/types";
import { formatNumber, pluralize } from "@/lib/text";
import { CreateKeyButton } from "./create-key";
import { CreatedKey } from "./created-key";
import { KeyRow } from "./key-row";

type Shown = { key: CreatedAPIKey; rotated: boolean };

const expired = (key: APIKey): boolean =>
  key.expires_at !== null && new Date(key.expires_at).getTime() <= Date.now();

export const ApiKeysView = () => {
  useCrumbs([{ label: "API keys", href: "/api-keys" }]);
  const me = useQuery(queries.me());
  const admin = me.data?.user.role === "admin";
  const keys = useQuery({ ...keyQueries.list(), enabled: admin });
  const [shown, setShown] = useState<Shown | null>(null);
  if (me.data && !admin) {
    return (
      <AdminsOnly title="API keys" icon="api_keys">
        Only admins can make and revoke API keys.
      </AdminsOnly>
    );
  }
  if (!keys.data) return <Pending queries={[me, keys]} />;
  const list = keys.data.keys;
  const pinned = list.filter((k) => k.collection).length;
  const usable = list.filter((k) => k.active && !expired(k)).length;
  const used = list.filter((k) => k.last_used_at).length;
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["keys"]} />
      <PageHeader
        title="API keys"
        meta={
          <span>
            Keys for the REST API and SDKs, sent as{" "}
            <code>Authorization: Bearer</code>. Keys for MCP clients live on{" "}
            <Link href="/mcp-servers">MCP servers</Link>.
          </span>
        }
      >
        <CreateKeyButton
          onCreated={(key) => setShown({ key, rotated: false })}
        />
      </PageHeader>
      {shown && (
        <CreatedKey
          created={shown.key}
          rotated={shown.rotated}
          onDone={() => setShown(null)}
        />
      )}
      {list.length === 0 ? (
        <EmptyState title="No API keys yet" icon="api_keys">
          Make a key to call bigRAG from a script, an SDK or another service.
          You can pin it to one collection and narrow its scopes.
        </EmptyState>
      ) : (
        <>
          <StatGrid label="API key figures">
            <StatTile label="Keys" value={formatNumber(list.length)} />
            <StatTile label="Usable" value={formatNumber(usable)} />
            <StatTile
              label="Pinned to a collection"
              value={formatNumber(pinned)}
            />
            <StatTile label="Ever used" value={formatNumber(used)} />
          </StatGrid>
          <Card as="section" aria-labelledby="h-keys" className="min-w-0">
            <CardHeader id="h-keys" title="Keys">
              <span className="text-xs font-normal text-ink-muted">
                {pluralize(keys.data.total ?? list.length, "key")}
              </span>
            </CardHeader>
            <TableWrap flush>
              <Table className="w-full">
                <thead>
                  <tr>
                    <th scope="col">Name</th>
                    <th scope="col">Scopes</th>
                    <th scope="col">Collection</th>
                    <th scope="col">Use</th>
                    <th scope="col">
                      <span className="sr-only">Actions</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((key) => (
                    <KeyRow
                      key={key.id}
                      apiKey={key}
                      onRotated={(rotated) =>
                        setShown({ key: rotated, rotated: true })
                      }
                    />
                  ))}
                </tbody>
              </Table>
            </TableWrap>
            <CardFooter>
              A key that is off, expired or revoked answers 401. Rotating keeps
              the name, scopes and pin and turns the key back on.
            </CardFooter>
          </Card>
        </>
      )}
    </div>
  );
};
