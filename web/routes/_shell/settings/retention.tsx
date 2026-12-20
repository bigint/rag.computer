import { createFileRoute } from "@tanstack/react-router";
import { RetentionSettingsView } from "@/views/shell/settings/retention/view";

export const Route = createFileRoute("/_shell/settings/retention")({
  staticData: { title: "Retention · Settings · bigRAG" },
  component: RetentionSettingsView
});
