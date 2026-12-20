import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { AccountMenu } from "@/components/account-menu";
import { Link } from "@/components/link";
import { queries } from "@/lib/api/queries";
import { cx } from "@/lib/cx";
import { usePathname } from "@/lib/navigation";
import { useCan } from "@/lib/role";
import { versionLabel } from "@/lib/text";
import { usePopover } from "@/lib/use-popover";
import { Icon } from "./icon";
import { isCurrent, PLACES, type Place } from "./places";

const item =
  "items-center gap-3 rounded-lg px-2.5 py-2 text-sm text-ink-muted icons:size-4.5 hover:bg-raised hover:text-ink";

const PlaceLink = ({ place, pathname }: { place: Place; pathname: string }) => {
  return (
    <Link
      href={place.href}
      className={cx(
        item,
        "relative flex aria-[current=page]:bg-accent-soft aria-[current=page]:font-medium aria-[current=page]:text-accent"
      )}
      aria-current={isCurrent(place.href, pathname) ? "page" : undefined}
    >
      <Icon name={place.icon} />
      <span className="min-w-0 flex-1 truncate">{place.label}</span>
    </Link>
  );
};

export const Sidebar = () => {
  const pathname = usePathname();
  const { data: status } = useQuery(queries.setupStatus());
  const admin = useCan("admin");
  const drawer = usePopover<HTMLElement>("drawer");

  // biome-ignore lint/correctness/useExhaustiveDependencies: a new pathname is what closes the drawer
  useEffect(() => {
    drawer.close();
  }, [pathname]);

  return (
    <aside
      ref={drawer.ref}
      id="sidebar"
      className="fixed inset-y-0 start-0 z-40 h-svh w-64 overflow-y-auto border-e border-line bg-surface lg:sticky lg:top-0 lg:z-auto lg:block lg:w-auto lg:max-w-none"
      popover="manual"
      aria-label="Navigation"
    >
      <div className="flex h-full flex-col gap-1 p-3">
        <Link
          href="/"
          className="mb-3 flex items-center gap-2.25 px-1.75 text-sm font-semibold"
        >
          <Icon name="logo" className="text-accent" size={24} />
          <span>bigRAG</span>
          {status && (
            <span className="ms-auto rounded border border-line px-1.5 font-mono text-xs font-normal text-ink-muted">
              {versionLabel(status.version)}
            </span>
          )}
        </Link>

        <nav className="flex flex-col gap-1" aria-label="Main">
          {PLACES.filter((place) => admin || !place.admin).map((place) => (
            <PlaceLink key={place.href} place={place} pathname={pathname} />
          ))}
        </nav>

        <div className="mt-auto border-t border-line pt-3">
          <AccountMenu />
        </div>
      </div>
    </aside>
  );
};
