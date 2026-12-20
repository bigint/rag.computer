import { createFileRoute } from "@tanstack/react-router";
import { CollectionsView } from "@/views/shell/collections/view";

export const Route = createFileRoute("/_shell/collections/")({
  staticData: { title: "Collections · bigRAG" },
  component: CollectionsView
});
