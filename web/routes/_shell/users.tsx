import { createFileRoute } from "@tanstack/react-router";
import { UsersView } from "@/views/shell/users/view";

export const Route = createFileRoute("/_shell/users")({
  staticData: { title: "Users · bigRAG" },
  component: UsersView
});
