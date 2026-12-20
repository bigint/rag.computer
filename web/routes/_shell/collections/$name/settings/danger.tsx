import { createFileRoute } from "@tanstack/react-router";
import { CollectionDangerView } from "@/views/shell/collections/name/settings/danger/view";

export const Route = createFileRoute(
  "/_shell/collections/$name/settings/danger"
)({
  staticData: { title: "Danger zone · Collection settings · bigRAG" },
  component: CollectionDangerView
});
