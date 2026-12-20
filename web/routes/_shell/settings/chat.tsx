import { createFileRoute } from "@tanstack/react-router";
import { ChatSettingsView } from "@/views/shell/settings/chat/view";

export const Route = createFileRoute("/_shell/settings/chat")({
  staticData: { title: "Chat · Settings · bigRAG" },
  component: ChatSettingsView
});
