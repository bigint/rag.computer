import { createFileRoute } from "@tanstack/react-router";
import { ApiKeysView } from "@/views/shell/api-keys/view";

export const Route = createFileRoute("/_shell/api-keys")({
  staticData: { title: "API keys · bigRAG" },
  component: ApiKeysView
});
