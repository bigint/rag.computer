import { createFileRoute } from "@tanstack/react-router";
import { AccessLogView } from "@/views/shell/access-log/view";

export const Route = createFileRoute("/_shell/access-log")({
  staticData: { title: "Access log · bigRAG" },
  component: AccessLogView
});
