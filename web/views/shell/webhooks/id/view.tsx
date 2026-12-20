import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { PageHeader, TimeAgo } from "@/components/page";
import { Pending } from "@/components/pending";
import { DangerCard } from "@/components/settings/danger-card";
import { Button } from "@/components/ui/button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Facts } from "@/components/ui/facts";
import { StatusBadge } from "@/components/ui/status";
import { useAction } from "@/lib/api/action";
import { webhookQueries } from "@/lib/api/queries-webhooks";
import type { Webhook, WebhookTestResult } from "@/lib/api/types";
import { useIdParam } from "@/lib/navigation";
import { deleteWebhook, testWebhook, updateWebhook } from "../changes";
import { activeLook, eventGroups } from "../events";
import { WebhookFormModal } from "../webhook-form";
import { Deliveries } from "./deliveries";
import { TestOutcome } from "./test-outcome";

const hostOf = (url: string): string => {
  try {
    return new URL(url).host;
  } catch {
    return url;
  }
};

export const WebhookView = () => {
  const id = useIdParam();
  const hook = useQuery(webhookQueries.one(id));
  useCrumbs([
    { label: "Webhooks", href: "/webhooks" },
    { label: hook.data ? hostOf(hook.data.url) : "Webhook" }
  ]);
  if (!hook.data) return <Pending queries={[hook]} />;
  return <WebhookPage hook={hook.data} />;
};

const eventLabel = (event: string): string => {
  for (const group of eventGroups) {
    const found = group.events.find((e) => e.event === event);
    if (found) return `${group.label}: ${found.label.toLowerCase()}`;
  }
  return event;
};

const WebhookPage = ({ hook }: { hook: Webhook }) => {
  const [editing, setEditing] = useState(false);
  const [tested, setTested] = useState<WebhookTestResult | null>(null);
  const test = useAction({
    run: () => testWebhook(hook.id),
    alert: true
  });
  const toggle = useAction({
    run: () => updateWebhook(hook.id, { active: !hook.active }),
    done: (saved) => ({
      notice: saved.active ? "Webhook turned on." : "Webhook paused."
    }),
    alert: true
  });
  const remove = useAction({
    run: () => deleteWebhook(hook.id),
    done: () => ({ notice: "Webhook deleted.", to: "/webhooks" }),
    alert: true
  });
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["webhooks"]} />
      <PageHeader
        title={hook.url}
        icon="webhooks"
        mono
        badge={<StatusBadge {...activeLook(hook.active)} />}
        meta={
          <>
            <span>
              {hook.collections
                ? `For ${hook.collections.join(", ")}`
                : "For every collection"}
            </span>
            <span>
              Made <TimeAgo time={hook.created_at} />
            </span>
          </>
        }
      >
        <Button
          type="button"
          disabled={test.isPending}
          onClick={() => test.mutate(undefined, { onSuccess: setTested })}
        >
          <Icon
            name={test.isPending ? "spinner" : "send"}
            className={test.isPending ? "motion-safe:animate-spin" : undefined}
          />
          Send test
        </Button>
        <Button type="button" onClick={() => setEditing(true)}>
          <Icon name="pencil" />
          Edit
        </Button>
        <Button
          type="button"
          disabled={toggle.isPending}
          onClick={() => toggle.mutate()}
        >
          <Icon name={hook.active ? "pause" : "play"} />
          {hook.active ? "Pause" : "Turn on"}
        </Button>
      </PageHeader>
      <WebhookFormModal
        key={hook.updated_at}
        webhook={hook}
        open={editing}
        onClose={() => setEditing(false)}
      />
      {tested && <TestOutcome result={tested} what="The test event" />}
      <Card as="section" aria-labelledby="h-setup" className="min-w-0">
        <CardHeader id="h-setup" title="Setup" />
        <CardBody>
          <Facts>
            <dt>URL</dt>
            <dd className="font-mono text-xs">{hook.url}</dd>
            <dt>Events</dt>
            <dd>{hook.events.map(eventLabel).join(", ")}</dd>
            <dt>Collections</dt>
            <dd>
              {hook.collections ? (
                <span className="font-mono text-xs">
                  {hook.collections.join(", ")}
                </span>
              ) : (
                "All, including new ones"
              )}
            </dd>
            <dt>Signing</dt>
            <dd>
              <code>X-BigRAG-Signature</code> over the timestamp and body, with
              the secret shown when the webhook was made. The secret can't be
              shown again or changed; make a new webhook to get a new one.
            </dd>
            <dt>Retries</dt>
            <dd>
              Up to four tries, about 10 s, 30 s and 90 s apart, when the
              endpoint fails or doesn't answer 2xx.
            </dd>
          </Facts>
        </CardBody>
      </Card>
      <Deliveries hook={hook} />
      <DangerCard
        id="danger"
        title="Delete"
        what="Delete this webhook"
        detail="Calls stop at once and its delivery history is removed."
        confirm="Delete this webhook?"
        confirmDetail={`bigRAG stops calling ${hook.url}. This can't be undone.`}
        button="Delete webhook"
        pending={remove.isPending}
        onConfirm={() => remove.mutate()}
      />
    </div>
  );
};
