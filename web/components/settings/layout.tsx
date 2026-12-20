import { Icon, type IconName } from "@/components/icon";
import { Link } from "@/components/link";
import { usePathname } from "@/lib/navigation";
import { can, useRole } from "@/lib/role";

export type SettingsSection = [string, string, IconName];

const everyone: SettingsSection[] = [["account", "Account", "user"]];

const admins: SettingsSection[] = [
  ["search", "Search", "search"],
  ["chat", "Chat", "chat"],
  ["ingestion", "Ingestion", "upload"],
  ["security", "Security", "security"],
  ["retention", "Retention", "database"],
  ["webhooks", "Webhooks", "webhooks"]
];

const about: SettingsSection[] = [["about", "About", "info"]];

const linkLook =
  "flex items-center gap-3 rounded-lg px-2.5 py-2 text-sm text-ink-muted icons:size-4.5 hover:bg-raised hover:text-ink aria-[current=page]:bg-accent-soft aria-[current=page]:font-medium aria-[current=page]:text-accent";

const SettingsNav = ({
  base,
  sections,
  label
}: {
  base: string;
  sections: SettingsSection[];
  label: string;
}) => {
  const pathname = usePathname();
  return (
    <nav
      aria-label={label}
      className="top-17 max-w-50 flex-[1_1_160px] xl:sticky"
    >
      <div className="flex flex-col gap-1">
        {sections.map(([id, label, icon]) => {
          const href = `${base}/${id}`;
          const here = pathname === href || pathname.startsWith(`${href}/`);
          return (
            <Link
              key={id}
              href={href}
              aria-current={here ? "page" : undefined}
              className={linkLook}
            >
              <Icon name={icon} />
              {label}
            </Link>
          );
        })}
      </div>
    </nav>
  );
};

export const SettingsFrame = ({
  base = "/settings",
  sections: own,
  label = "Settings sections",
  children
}: {
  base?: string;
  sections?: SettingsSection[];
  label?: string;
  children: React.ReactNode;
}) => {
  const role = useRole();
  const shown = own ?? [
    ...everyone,
    ...(can(role, "admin") ? admins : []),
    ...about
  ];
  return (
    <div className="flex flex-wrap items-start gap-8">
      <SettingsNav base={base} sections={shown} label={label} />
      <div className="flex min-w-0 flex-[999_1_560px] flex-col gap-4">
        {children}
      </div>
    </div>
  );
};

export const SettingsTab = ({
  title,
  children
}: {
  title: string;
  children: React.ReactNode;
}) => {
  return (
    <>
      <h1 className="sr-only">{title}</h1>
      {children}
    </>
  );
};
