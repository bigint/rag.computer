import { createFileRoute } from "@tanstack/react-router";
import { ShellNotFound } from "@/components/route-states";

export const Route = createFileRoute("/_shell/$")({
  staticData: { title: "Not found · bigRAG" },
  component: ShellNotFound
});
