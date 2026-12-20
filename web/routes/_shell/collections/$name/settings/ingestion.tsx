import { createFileRoute } from "@tanstack/react-router";
import { CollectionIngestionView } from "@/views/shell/collections/name/settings/ingestion/view";

export const Route = createFileRoute(
  "/_shell/collections/$name/settings/ingestion"
)({
  staticData: { title: "Ingestion · Collection settings · bigRAG" },
  component: CollectionIngestionView
});
