import { createFileRoute } from "@tanstack/react-router";
import { AboutView } from "@/views/shell/settings/about/view";

export const Route = createFileRoute("/_shell/settings/about")({
  staticData: { title: "About · Settings · bigRAG" },
  component: AboutView
});
