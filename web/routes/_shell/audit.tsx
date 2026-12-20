import { createFileRoute } from "@tanstack/react-router";
import { AuditView } from "@/views/shell/audit/view";

export const Route = createFileRoute("/_shell/audit")({
  staticData: { title: "Audit log · bigRAG" },
  component: AuditView
});
