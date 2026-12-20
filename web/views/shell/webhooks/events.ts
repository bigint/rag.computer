import type { WebhookDeliveryStatus, WebhookEvent } from "@/lib/api/types";
import type { Look } from "@/lib/states";

export const eventGroups: {
  label: string;
  events: { event: WebhookEvent; label: string }[];
}[] = [
  {
    label: "Collections",
    events: [
      { event: "collection.created", label: "Created" },
      { event: "collection.updated", label: "Updated" },
      { event: "collection.truncated", label: "Emptied" },
      { event: "collection.deleted", label: "Deleted" }
    ]
  },
  {
    label: "Connector syncs",
    events: [
      { event: "connector.sync.started", label: "Started" },
      { event: "connector.sync.completed", label: "Completed" },
      { event: "connector.sync.failed", label: "Failed" }
    ]
  }
];

export const allEvents: string[] = eventGroups.flatMap((g) =>
  g.events.map((e) => e.event)
);

export const deliveryLooks: Record<WebhookDeliveryStatus, Look> = {
  pending: { tone: "info", icon: "queued", label: "Retrying" },
  delivered: { tone: "ok", icon: "check", label: "Delivered" },
  failed: { tone: "bad", icon: "bad", label: "Failed" }
};

export const activeLook = (active: boolean): Look =>
  active
    ? { tone: "ok", icon: "check", label: "On" }
    : { tone: "mute", icon: "pause", label: "Paused" };
