import { createFileRoute } from "@tanstack/react-router";
import { SearchSettingsView } from "@/views/shell/settings/search/view";

export const Route = createFileRoute("/_shell/settings/search")({
  staticData: { title: "Search · Settings · bigRAG" },
  component: SearchSettingsView
});
