import { Link } from "@/components/link";

export const Tabs = ({
  label,
  tabs
}: {
  label: string;
  tabs: { href: string; label: string; current: boolean; count?: number }[];
}) => {
  return (
    <nav
      aria-label={label}
      className="flex gap-1 border-b border-line text-sm font-medium"
    >
      {tabs.map((t) => (
        <Link
          key={t.href}
          href={t.href}
          aria-current={t.current ? "page" : undefined}
          className="-mb-px flex items-center gap-1.5 border-b-2 border-transparent px-3 py-2 text-ink-muted hover:text-ink aria-[current=page]:border-accent aria-[current=page]:text-ink"
        >
          {t.label}
          {t.count !== undefined && (
            <span className="rounded-sm bg-raised px-1.5 font-mono text-xs font-normal text-ink-muted">
              {t.count}
            </span>
          )}
        </Link>
      ))}
    </nav>
  );
};
