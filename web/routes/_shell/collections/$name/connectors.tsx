import { createFileRoute } from "@tanstack/react-router";
import { CollectionConnectorsView } from "@/views/shell/collections/name/connectors/view";

export const Route = createFileRoute("/_shell/collections/$name/connectors")({
  staticData: { title: "Connectors · bigRAG" },
  component: CollectionConnectorsView
});
