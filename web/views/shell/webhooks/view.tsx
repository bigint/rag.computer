import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { OneTimeSecret } from "@/components/api-keys/one-time-secret";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { EmptyState, PageHeader, TimeAgo } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { Table, TableWrap } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import { AdminsOnly } from "@/components/users/admins-only";
import { queries } from "@/lib/api/queries";
import { webhookQueries } from "@/lib/api/queries-webhooks";
import type { CreatedWebhook, Webhook } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { activeLook, allEvents } from "./events";
import { WebhookFormModal } from "./webhook-form";

export const WebhooksView = () => {
  useCrumbs([{ label: "Webhooks", href: "/webhooks" }]);
  const me = useQuery(queries.me());
  const admin = me.data?.user.role === "admin";
  const hooks = useQuery({ ...webhookQueries.list(), enabled: admin });
  const [creating, setCreating] = useState(false);
  const [created, setCreated] = useState<CreatedWebhook | null>(null);
  if (me.data && !admin) {
    return (
      <AdminsOnly title="Webhooks" icon="webhooks">
        Only admins can manage webhooks.
      </AdminsOnly>
    );
  }
  if (!hooks.data) return <Pending queries={[me, hooks]} />;
  const list = hooks.data.webhooks;
  const newButton = (
    <Button type="button" variant="primary" onClick={() => setCreating(true)}>
      <Icon name="plus" />
      New webhook
    </Button>
  );
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["webhooks"]} />
      <PageHeader
        title="Webhooks"
        meta={
          <span>
            Signed HTTP calls to your services when collections change or
            connector syncs run.
          </span>
        }
      >
        {newButton}
      </PageHeader>
      <WebhookFormModal
        open={creating}
        onClose={() => setCreating(false)}
        onCreated={setCreated}
      />
      {created && (
        <OneTimeSecret
          title={`Webhook to ${created.url} made.`}
          secret={created.secret}
          label="Copy secret"
          onDone={() => setCreated(null)}
        >
          <p className="text-xs text-ink-muted">
            Check each call with it: <code>X-BigRAG-Signature</code> is{" "}
            <code>sha256=</code> and the hex HMAC-SHA256 of{" "}
            <code>{"{timestamp}.{body}"}</code>, with the timestamp from{" "}
            <code>X-BigRAG-Timestamp</code>.{" "}
            <Link href={`/webhooks/${created.id}`}>Open the webhook</Link> to
            send a test.
          </p>
        </OneTimeSecret>
      )}
      {list.length === 0 ? (
        <EmptyState title="No webhooks yet" icon="webhooks" action={newButton}>
          Tell another service when a collection changes or a connector sync
          finishes.
        </EmptyState>
      ) : (
        <WebhooksCard webhooks={list} total={hooks.data.total ?? list.length} />
      )}
    </div>
  );
};

const eventsText = (events: string[]): string => {
  if (allEvents.every((e) => events.includes(e))) return "All events";
  return pluralize(events.length, "event");
};

const WebhooksCard = ({
  webhooks,
  total
}: {
  webhooks: Webhook[];
  total: number;
}) => {
  return (
    <Card as="section" aria-labelledby="h-webhooks" className="min-w-0">
      <CardHeader id="h-webhooks" title="Endpoints">
        <span className="text-xs font-normal text-ink-muted">
          {pluralize(total, "webhook")}
        </span>
      </CardHeader>
      <TableWrap flush>
        <Table className="w-full">
          <thead>
            <tr>
              <th scope="col">Status</th>
              <th scope="col">URL</th>
              <th scope="col">Events</th>
              <th scope="col">Collections</th>
              <th scope="col">Made</th>
            </tr>
          </thead>
          <tbody>
            {webhooks.map((hook) => (
              <tr key={hook.id}>
                <td className="whitespace-nowrap">
                  <StatusBadge {...activeLook(hook.active)} />
                </td>
                <th scope="row" className="w-full max-w-0 min-w-56">
                  <Link
                    href={`/webhooks/${hook.id}`}
                    className="block min-w-0 hover:underline"
                  >
                    <Truncate text={hook.url} mono className="text-xs" />
                  </Link>
                </th>
                <td
                  className="whitespace-nowrap"
                  title={hook.events.join(", ")}
                >
                  {eventsText(hook.events)}
                </td>
                <td className="whitespace-nowrap">
                  {hook.collections ? (
                    <span className="font-mono text-xs">
                      {hook.collections.join(", ")}
                    </span>
                  ) : (
                    "All"
                  )}
                </td>
                <td className="text-xs whitespace-nowrap">
                  <TimeAgo time={hook.created_at} />
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>
        Open a webhook to send a test, see its deliveries and redeliver one.
      </CardFooter>
    </Card>
  );
};
