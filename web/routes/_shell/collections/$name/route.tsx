import { createFileRoute, Outlet } from "@tanstack/react-router";
import { CollectionFrame } from "@/views/shell/collections/name/frame";

const Layout = () => {
  return (
    <CollectionFrame>
      <Outlet />
    </CollectionFrame>
  );
};

export const Route = createFileRoute("/_shell/collections/$name")({
  component: Layout
});
