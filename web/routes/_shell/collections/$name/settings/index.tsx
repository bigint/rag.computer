import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/collections/$name/settings/")({
  beforeLoad: ({ params }) => {
    throw redirect({ to: "/collections/$name/settings/general", params });
  }
});
