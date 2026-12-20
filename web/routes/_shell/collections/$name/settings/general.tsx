import { createFileRoute } from "@tanstack/react-router";
import { CollectionGeneralView } from "@/views/shell/collections/name/settings/general/view";

export const Route = createFileRoute(
  "/_shell/collections/$name/settings/general"
)({
  staticData: { title: "General · Collection settings · bigRAG" },
  component: CollectionGeneralView
});
