import { createFileRoute, Outlet } from "@tanstack/react-router";
import { useCrumbs } from "@/components/crumbs";
import { SettingsFrame } from "@/components/settings/layout";

const Layout = () => {
  useCrumbs([{ label: "Settings", href: "/settings" }]);
  return (
    <div data-wide="">
      <SettingsFrame>
        <Outlet />
      </SettingsFrame>
    </div>
  );
};

export const Route = createFileRoute("/_shell/settings")({
  component: Layout
});
