import { createFileRoute } from "@tanstack/react-router";
import { Setup } from "@/views/auth/setup";

export const Route = createFileRoute("/_auth/setup")({
  staticData: { title: "Welcome · bigRAG" },
  component: Setup
});
