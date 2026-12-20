import { useEffect, useRef } from "react";
import { Link } from "@/components/link";
import { Button } from "@/components/ui/button";
import { usePathname } from "@/lib/navigation";
import { CrumbSwitch } from "./crumb-switch";
import { type Crumb, useCurrentCrumbs } from "./crumbs";
import { Icon } from "./icon";
import { placeFor } from "./places";
import { Search } from "./search";

const CrumbItem = ({ crumb, last }: { crumb: Crumb; last: boolean }) => {
  const anchor = useRef<HTMLSpanElement>(null);
  return (
    <li
      className={
        last ? "flex min-w-0 items-center" : "flex items-center gap-1.5"
      }
    >
      <span
        ref={anchor}
        className={
          last
            ? "flex min-w-0 items-center gap-0.5"
            : "flex items-center gap-0.5"
        }
      >
        {crumb.href && !last ? (
          <Link href={crumb.href} className="whitespace-nowrap hover:text-ink">
            {crumb.label}
          </Link>
        ) : (
          <span
            className={last ? "truncate font-medium text-ink" : undefined}
            aria-current={last ? "page" : undefined}
          >
            {crumb.label}
          </span>
        )}
        {crumb.switch && <CrumbSwitch of={crumb.switch} anchor={anchor} />}
      </span>
      {!last && (
        <span aria-hidden="true" className="text-ink-subtle">
          /
        </span>
      )}
    </li>
  );
};

const Crumbs = () => {
  const pathname = usePathname();
  const set = useCurrentCrumbs();
  const place = placeFor(pathname);
  const seen = new Map<string, number>();
  const crumbs = (set ?? (place ? [{ label: place.label }] : [])).map(
    (crumb: Crumb) => {
      const id = `${crumb.href ?? ""}|${crumb.label}`;
      const n = seen.get(id) ?? 0;
      seen.set(id, n + 1);
      return { ...crumb, key: `${id}|${n}` };
    }
  );
  if (crumbs.length === 0) return null;
  return (
    <nav aria-label="Breadcrumb" className="min-w-0 max-md:hidden">
      <ol className="flex items-center gap-1.5 text-sm text-ink-muted">
        {crumbs.map((crumb, i) => (
          <CrumbItem
            key={crumb.key}
            crumb={crumb}
            last={i === crumbs.length - 1}
          />
        ))}
      </ol>
    </nav>
  );
};

const useSearchShortcut = () => {
  useEffect(() => {
    const down = (event: KeyboardEvent) => {
      if (event.key?.toLowerCase() !== "k" || !(event.metaKey || event.ctrlKey))
        return;
      const box = document.getElementById("jump-q");
      if (!box || document.querySelector("dialog[open]")) return;
      const target = event.target;
      if (
        target instanceof HTMLElement &&
        target !== box &&
        target.closest("input, textarea, select, [contenteditable]")
      )
        return;
      event.preventDefault();
      box.focus();
    };
    document.addEventListener("keydown", down);
    return () => document.removeEventListener("keydown", down);
  }, []);
};

const APPLE = /mac|iphone|ipad|ipod/i.test(navigator.platform);

const ShortcutHint = () => {
  return (
    <span
      className="pointer-events-none absolute end-2 top-1/2 -translate-y-1/2 rounded border border-line bg-surface px-1.5 font-mono text-2xs text-ink-faint max-md:hidden group-has-[:focus]/search:hidden group-has-[:not(:placeholder-shown)]/search:hidden"
      aria-hidden="true"
    >
      {APPLE ? "⌘K" : "Ctrl K"}
    </span>
  );
};

export const Topbar = () => {
  useSearchShortcut();
  return (
    <header
      id="topbar"
      className="sticky top-0 z-30 flex h-12 items-center gap-3 border-b border-line bg-canvas/95 px-4 backdrop-blur-sm lg:px-8"
    >
      <Button
        type="button"
        popoverTarget="sidebar"
        variant="plain"
        size="icon"
        className="lg:hidden"
        aria-label="Menu"
        data-tooltip="Menu"
      >
        <Icon name="menu" />
      </Button>

      <Crumbs />
      <div
        id="topbar-tabs"
        className="flex self-stretch empty:hidden max-md:hidden"
      />

      <div className="group/search relative ms-auto flex min-w-0 shrink-100 justify-end">
        <Search />
        <ShortcutHint />
      </div>

      <div
        id="topbar-actions"
        className="flex items-center gap-2 empty:hidden"
      />
    </header>
  );
};
