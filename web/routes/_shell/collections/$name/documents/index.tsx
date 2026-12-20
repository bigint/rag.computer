import { createFileRoute } from "@tanstack/react-router";
import { DocumentsView } from "@/views/shell/collections/documents/view";

export const Route = createFileRoute("/_shell/collections/$name/documents/")({
  staticData: { title: "Documents · bigRAG" },
  component: DocumentsView
});
