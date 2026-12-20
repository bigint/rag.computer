import { Icon } from "@/components/icon";
import { cx } from "@/lib/cx";
import type { Look } from "@/lib/states";
import { badgeClass } from "./badge";
import { dot, type Tone } from "./tone";

export const StatusBadge = ({ tone, icon, label }: Look) => {
  return (
    <span className={badgeClass(tone)}>
      <Icon name={icon} />
      {label}
    </span>
  );
};

export const dotClass = (tone: Tone): string => {
  return cx("inline-block size-2 shrink-0 rounded-full", dot[tone]);
};

export const StatusDot = ({ tone, label }: Pick<Look, "tone" | "label">) => {
  return (
    <span
      className={dotClass(tone)}
      role="img"
      aria-label={label}
      data-tooltip={label}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: focus is how a keyboard reads the tooltip
      tabIndex={0}
    />
  );
};
