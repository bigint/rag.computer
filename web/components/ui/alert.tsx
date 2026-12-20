import { Icon, type IconName } from "@/components/icon";
import { cx } from "@/lib/cx";

type AlertTone = "info" | "ok" | "warn" | "bad";

const looks: Record<AlertTone, { box: string; icon: IconName; ink: string }> = {
  info: {
    box: "border-info-line bg-info-soft",
    icon: "info",
    ink: "text-info"
  },
  ok: { box: "border-ok-line bg-ok-soft", icon: "check", ink: "text-ok" },
  warn: {
    box: "border-warn-line bg-warn-soft",
    icon: "warn",
    ink: "text-warn"
  },
  bad: { box: "border-bad-line bg-bad-soft", icon: "bad", ink: "text-bad" }
};

export const Alert = ({
  tone = "info",
  title,
  actions,
  live = true,
  children
}: {
  tone?: AlertTone;
  title?: React.ReactNode;
  actions?: React.ReactNode;
  live?: boolean;
  children?: React.ReactNode;
}) => {
  const look = looks[tone];
  return (
    <div
      className={cx(
        "flex flex-wrap items-start gap-2.5 rounded-card border px-3.5 py-3 text-sm",
        look.box
      )}
      role={live ? (tone === "bad" ? "alert" : "status") : undefined}
    >
      <Icon name={look.icon} className={cx("mt-0.5 size-4", look.ink)} />
      <div className="flex min-w-0 flex-1 basis-72 flex-col gap-1">
        {title && <p className="font-medium">{title}</p>}
        {children}
      </div>
      {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
    </div>
  );
};
