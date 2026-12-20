import { usePathname } from "@/lib/navigation";
import { Tabs } from "./tabs";

export type PathTab = {
  path: string;
  label: string;
  count?: number;
};

export const usePathTabs = (base: string, tabs: PathTab[]) => {
  const pathname = usePathname();
  const here = pathname === base ? "" : pathname.slice(base.length + 1);
  return tabs.map(({ path, label, count }) => ({
    href: path ? `${base}/${path}` : base,
    label,
    current: path ? here === path || here.startsWith(`${path}/`) : here === "",
    count
  }));
};

export const PathTabs = ({
  label,
  base,
  tabs
}: {
  label: string;
  base: string;
  tabs: PathTab[];
}) => {
  return <Tabs label={label} tabs={usePathTabs(base, tabs)} />;
};
