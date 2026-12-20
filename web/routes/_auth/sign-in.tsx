import { createFileRoute } from "@tanstack/react-router";
import { SignIn } from "@/views/auth/sign-in";

export const Route = createFileRoute("/_auth/sign-in")({
  staticData: { title: "Sign in · bigRAG" },
  component: SignIn
});
