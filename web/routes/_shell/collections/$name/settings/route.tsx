import { createFileRoute, Outlet } from "@tanstack/react-router";
import { CollectionSettingsFrame } from "@/views/shell/collections/name/settings/layout";

const Layout = () => {
  return (
    <CollectionSettingsFrame>
      <Outlet />
    </CollectionSettingsFrame>
  );
};

export const Route = createFileRoute("/_shell/collections/$name/settings")({
  component: Layout
});
