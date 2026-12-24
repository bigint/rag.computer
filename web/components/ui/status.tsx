import { Icon } from "@/components/icon";
import type { Look } from "@/lib/states";
import { badgeClass } from "./badge";

export const StatusBadge = ({ tone, icon, label }: Look) => {
  return (
    <span className={badgeClass(tone)}>
      <Icon name={icon} />
      {label}
    </span>
  );
};
