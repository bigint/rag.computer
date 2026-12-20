import { createFileRoute } from "@tanstack/react-router";
import { WebhookView } from "@/views/shell/webhooks/id/view";

export const Route = createFileRoute("/_shell/webhooks/$id")({
  staticData: { title: "Webhook · bigRAG" },
  component: WebhookView
});
