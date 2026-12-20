import { createFileRoute } from "@tanstack/react-router";
import { EvaluationsView } from "@/views/shell/evaluations/view";

export const Route = createFileRoute("/_shell/evaluations")({
  staticData: { title: "Evaluations · bigRAG" },
  component: EvaluationsView
});
