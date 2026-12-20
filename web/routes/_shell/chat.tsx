import { createFileRoute } from "@tanstack/react-router";
import { ChatView } from "@/views/shell/chat/view";

export const Route = createFileRoute("/_shell/chat")({
  staticData: { title: "Chat · bigRAG" },
  component: ChatView
});
