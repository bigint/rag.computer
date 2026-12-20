import { createFileRoute } from "@tanstack/react-router";
import { DocumentView } from "@/views/shell/collections/document/view";

export const Route = createFileRoute("/_shell/collections/$name/documents/$id")(
  {
    staticData: { title: "Document · bigRAG" },
    component: DocumentView
  }
);
