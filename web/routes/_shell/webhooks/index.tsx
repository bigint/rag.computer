import { createFileRoute } from "@tanstack/react-router";
import { WebhooksView } from "@/views/shell/webhooks/view";

export const Route = createFileRoute("/_shell/webhooks/")({
  staticData: { title: "Webhooks · bigRAG" },
  component: WebhooksView
});
