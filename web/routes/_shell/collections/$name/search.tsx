import { createFileRoute } from "@tanstack/react-router";
import { CollectionSearchView } from "@/views/shell/collections/search/view";

export const Route = createFileRoute("/_shell/collections/$name/search")({
  staticData: { title: "Search · bigRAG" },
  component: CollectionSearchView
});
