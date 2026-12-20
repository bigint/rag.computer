import { createFileRoute } from "@tanstack/react-router";
import { OverviewView } from "@/views/shell/overview/view";

export const Route = createFileRoute("/_shell/")({
  staticData: { title: "Overview · bigRAG" },
  component: OverviewView
});
