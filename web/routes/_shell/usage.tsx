import { createFileRoute } from "@tanstack/react-router";
import { UsageView } from "@/views/shell/usage/view";

export const Route = createFileRoute("/_shell/usage")({
  staticData: { title: "Usage · bigRAG" },
  component: UsageView
});
