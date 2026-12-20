import { createFileRoute } from "@tanstack/react-router";
import { CollectionOverviewView } from "@/views/shell/collections/name/overview/view";

export const Route = createFileRoute("/_shell/collections/$name/")({
  staticData: { title: "Collection · bigRAG" },
  component: CollectionOverviewView
});
