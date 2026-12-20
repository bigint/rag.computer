import { createFileRoute } from "@tanstack/react-router";
import { ModelsView } from "@/views/shell/models/view";

export const Route = createFileRoute("/_shell/models")({
  staticData: { title: "Models · bigRAG" },
  component: ModelsView
});
