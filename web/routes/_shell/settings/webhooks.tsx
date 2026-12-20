import { createFileRoute } from "@tanstack/react-router";
import { WebhookSettingsView } from "@/views/shell/settings/webhooks/view";

export const Route = createFileRoute("/_shell/settings/webhooks")({
  staticData: { title: "Webhooks · Settings · bigRAG" },
  component: WebhookSettingsView
});
