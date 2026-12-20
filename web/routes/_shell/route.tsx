import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Outlet } from "@tanstack/react-router";
import { HoverSyncProvider } from "@/components/charts/hover-sync";
import { CrumbsProvider } from "@/components/crumbs";
import { ErrorPage } from "@/components/route-states";
import { Sidebar } from "@/components/sidebar";
import { SkipLink } from "@/components/skip-link";
import { Topbar } from "@/components/topbar";
import { queries } from "@/lib/api/queries";
import { cx } from "@/lib/cx";

const ShellLayout = () => {
  const me = useQuery(queries.me());
  const ready = !me.isPending;

  return (
    <CrumbsProvider>
      <SkipLink />
      <div
        className={cx("lg:grid lg:min-h-svh", !ready && "invisible")}
        data-shell=""
      >
        <Sidebar />
        <div className="min-w-0">
          <Topbar />
          <main
            id="main"
            tabIndex={-1}
            className="mx-auto flex w-full max-w-310 min-w-0 flex-col gap-5 px-4 py-5 has-data-wide:mx-0 has-data-wide:max-w-none has-data-bleed:p-0 outline-none lg:px-8"
          >
            <HoverSyncProvider>
              <Outlet />
            </HoverSyncProvider>
          </main>
        </div>
      </div>
    </CrumbsProvider>
  );
};

export const Route = createFileRoute("/_shell")({
  component: ShellLayout,
  errorComponent: ErrorPage
});
