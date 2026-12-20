import { createFileRoute } from "@tanstack/react-router";
import { AccountView } from "@/views/shell/settings/account/view";

export const Route = createFileRoute("/_shell/settings/account")({
  staticData: { title: "Account · Settings · bigRAG" },
  component: AccountView
});
