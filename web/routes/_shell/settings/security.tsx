import { createFileRoute } from "@tanstack/react-router";
import { SecuritySettingsView } from "@/views/shell/settings/security/view";

export const Route = createFileRoute("/_shell/settings/security")({
  staticData: { title: "Security · Settings · bigRAG" },
  component: SecuritySettingsView
});
