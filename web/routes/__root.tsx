import { createRootRoute, Outlet } from "@tanstack/react-router";
import { Announcer } from "@/components/announcer";
import { ErrorPage } from "@/components/route-states";
import { RouteTitle } from "@/components/route-title";
import { Toaster } from "@/components/toaster";
import { Tooltips } from "@/components/tooltips";

const Root = () => {
  return (
    <>
      <Outlet />
      <RouteTitle />
      <Announcer />
      <Tooltips />
      <Toaster />
    </>
  );
};

export const Route = createRootRoute({
  component: Root,
  errorComponent: ErrorPage
});
