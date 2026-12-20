import { createFileRoute } from "@tanstack/react-router";
import { ConnectorsView } from "@/views/shell/connectors/view";

export const Route = createFileRoute("/_shell/connectors/")({
  staticData: { title: "Connectors · bigRAG" },
  component: ConnectorsView
});
