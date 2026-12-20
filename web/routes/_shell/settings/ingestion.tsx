import { createFileRoute } from "@tanstack/react-router";
import { IngestionSettingsView } from "@/views/shell/settings/ingestion/view";

export const Route = createFileRoute("/_shell/settings/ingestion")({
  staticData: { title: "Ingestion · Settings · bigRAG" },
  component: IngestionSettingsView
});
