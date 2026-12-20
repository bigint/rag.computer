import { createFileRoute } from "@tanstack/react-router";
import { SourceView } from "@/views/shell/connectors/id/view";

export const Route = createFileRoute("/_shell/connectors/$id")({
  staticData: { title: "S3 source · bigRAG" },
  component: SourceView
});
