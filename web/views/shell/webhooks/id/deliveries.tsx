import { useInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";
import { TimeAgo } from "@/components/page";
import { Spinner } from "@/components/pending";
import { badgeClass } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import { NoValue, Truncate } from "@/components/ui/text";
import { statusTone } from "@/components/ui/tone";
import { useAction } from "@/lib/api/action";
import { webhookQueries } from "@/lib/api/queries-webhooks";
import type {
  Webhook,
  WebhookDelivery,
  WebhookTestResult
} from "@/lib/api/types";
import { formatNumber } from "@/lib/text";
import { redeliver } from "../changes";
import { deliveryLooks } from "../events";
import { TestOutcome } from "./test-outcome";

const lookOf = (delivery: WebhookDelivery) => {
  if (delivery.status === "pending" && delivery.attempts === 0) {
    return { tone: "mute" as const, icon: "queued" as const, label: "Queued" };
  }
  return deliveryLooks[delivery.status];
};

export const Deliveries = ({ hook }: { hook: Webhook }) => {
  const pages = useInfiniteQuery(webhookQueries.deliveries(hook.id));
  const [outcome, setOutcome] = useState<WebhookTestResult | null>(null);
  const deliveries = pages.data?.pages.flatMap((p) => p.deliveries) ?? [];
  const total = pages.data?.pages[0]?.total;
  return (
    <>
      {outcome && <TestOutcome result={outcome} what="The redelivery" />}
      <Card as="section" aria-labelledby="h-deliveries" className="min-w-0">
        <CardHeader id="h-deliveries" title="Deliveries">
          {total != null && (
            <span className="text-xs font-normal text-ink-muted">
              {formatNumber(total)} {total === 1 ? "delivery" : "deliveries"}
            </span>
          )}
        </CardHeader>
        {pages.data ? (
          <TableWrap flush>
            <Table className="w-full">
              <thead>
                <tr>
                  <th scope="col">Status</th>
                  <th scope="col">Event</th>
                  <th scope="col">Response</th>
                  <th scope="col" className="text-end">
                    Tries
                  </th>
                  <th scope="col">Queued</th>
                  <th scope="col">
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {deliveries.map((delivery) => (
                  <DeliveryRow
                    key={delivery.id}
                    hook={hook}
                    delivery={delivery}
                    onOutcome={setOutcome}
                  />
                ))}
                {deliveries.length === 0 && (
                  <EmptyRow columns={6}>
                    No deliveries yet. They appear when a chosen event happens.
                  </EmptyRow>
                )}
              </tbody>
            </Table>
          </TableWrap>
        ) : (
          <Spinner />
        )}
        <CardFooter
          action={
            pages.hasNextPage && (
              <Button
                type="button"
                size="small"
                disabled={pages.isFetchingNextPage}
                onClick={() => void pages.fetchNextPage()}
              >
                Show older
              </Button>
            )
          }
        >
          Tests aren't listed. Redelivering sends the same event and body again
          once, with a fresh signature.
        </CardFooter>
      </Card>
    </>
  );
};

const DeliveryRow = ({
  hook,
  delivery,
  onOutcome
}: {
  hook: Webhook;
  delivery: WebhookDelivery;
  onOutcome: (result: WebhookTestResult) => void;
}) => {
  const again = useAction({
    run: () => redeliver(hook.id, delivery.id),
    alert: true
  });
  const code = delivery.last_status_code;
  return (
    <tr>
      <td className="whitespace-nowrap">
        <StatusBadge {...lookOf(delivery)} />
      </td>
      <th
        scope="row"
        className="font-mono text-xs font-normal whitespace-nowrap"
      >
        {delivery.event}
      </th>
      <td className="w-full max-w-0 min-w-32">
        <div className="flex min-w-0 items-center gap-2">
          {code ? (
            <span className={badgeClass(statusTone(code), true)}>{code}</span>
          ) : (
            <NoValue />
          )}
          {delivery.last_error && (
            <Truncate text={delivery.last_error} className="text-xs" />
          )}
        </div>
      </td>
      <td className="text-end tabular-nums">{delivery.attempts}</td>
      <td className="text-xs whitespace-nowrap">
        <div>
          <TimeAgo time={delivery.created_at} />
        </div>
        {delivery.completed_at && (
          <div className="text-ink-faint">
            Done <TimeAgo time={delivery.completed_at} />
          </div>
        )}
      </td>
      <td>
        <div className="flex justify-end">
          <Button
            type="button"
            size="small"
            disabled={again.isPending}
            onClick={() => again.mutate(undefined, { onSuccess: onOutcome })}
          >
            Redeliver
          </Button>
        </div>
      </td>
    </tr>
  );
};
