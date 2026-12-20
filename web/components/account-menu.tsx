import { useQuery } from "@tanstack/react-query";
import { useRef } from "react";
import { post } from "@/lib/api/client";
import { queries } from "@/lib/api/queries";
import { startOver } from "@/lib/api/query-client";
import { versionLabel } from "@/lib/text";
import { usePopover } from "@/lib/use-popover";
import { Avatar } from "./avatar";
import { Icon } from "./icon";
import { ThemeSwitch } from "./theme-switch";

const GUTTER = 8;
const GAP = 6;

const signOut = async () => {
  await post("/v1/auth/logout").catch(() => undefined);
  startOver("/sign-in");
};

export const AccountMenu = () => {
  const { data: me } = useQuery(queries.me());
  const { data: status } = useQuery(queries.setupStatus());
  const opener = useRef<HTMLButtonElement>(null);
  const menu = usePopover<HTMLDivElement>("menu", opener);

  const place = () => {
    const el = menu.ref.current;
    const at = opener.current?.getBoundingClientRect();
    if (!el || !at) return;
    const width = el.offsetWidth || 272;
    const left = Math.min(
      Math.max(at.left, GUTTER),
      window.innerWidth - GUTTER - width
    );
    el.style.setProperty("left", `${Math.round(left)}px`);
    el.style.setProperty(
      "bottom",
      `${Math.round(window.innerHeight - at.top + GAP)}px`
    );
  };

  if (!me) return null;
  const { user } = me;
  return (
    <div>
      <button
        ref={opener}
        type="button"
        aria-expanded={menu.open}
        aria-controls="account-menu"
        aria-label={`Account: ${user.display_name}`}
        onClick={() => {
          place();
          menu.toggle();
        }}
        className="flex w-full cursor-pointer items-center gap-2.5 rounded-lg border-0 bg-transparent px-1.5 py-1.5 text-start text-ink-muted hover:bg-raised hover:text-ink aria-expanded:bg-raised aria-expanded:text-ink"
      >
        <Avatar name={user.display_name} email={user.email} small />
        <span className="min-w-0 flex-1 truncate text-sm text-ink">
          {user.display_name}
        </span>
        <Icon name="switch" className="size-3.5 shrink-0 text-ink-subtle" />
      </button>
      <div
        ref={menu.ref}
        id="account-menu"
        popover="manual"
        className="fixed inset-auto m-0 w-68 origin-bottom-left overflow-hidden rounded-lg border border-line bg-canvas shadow-lg"
      >
        <div className="flex items-center gap-2 border-line p-3 not-first:border-t">
          <Avatar name={user.display_name} email={user.email} />
          <div className="min-w-0">
            <p className="truncate font-semibold">{user.display_name}</p>
            <p className="truncate text-xs text-ink-muted">{user.email}</p>
          </div>
        </div>
        <div className="border-line p-3 not-first:border-t">
          <p
            className="mb-2 text-xs font-medium text-ink-muted"
            aria-hidden="true"
          >
            Theme
          </p>
          <ThemeSwitch />
        </div>
        <div className="border-line p-1 not-first:border-t">
          <button
            type="button"
            onClick={signOut}
            className="flex w-full cursor-pointer items-center gap-2 rounded-md border-0 bg-transparent px-2 py-1.5 text-start text-sm text-ink hover:bg-raised icons:size-4 icons:text-ink-muted"
          >
            <Icon name="sign_out" />
            Sign out
          </button>
        </div>
        <p className="border-line p-3 text-xs text-ink-muted not-first:border-t">
          bigRAG{status ? ` ${versionLabel(status.version)}` : ""}
        </p>
      </div>
    </div>
  );
};
