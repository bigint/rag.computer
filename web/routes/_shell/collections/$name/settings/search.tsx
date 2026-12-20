import { createFileRoute } from "@tanstack/react-router";
import { CollectionSearchSettingsView } from "@/views/shell/collections/name/settings/search/view";

export const Route = createFileRoute(
  "/_shell/collections/$name/settings/search"
)({
  staticData: { title: "Search · Collection settings · bigRAG" },
  component: CollectionSearchSettingsView
});
