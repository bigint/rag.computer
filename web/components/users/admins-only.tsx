import type { IconName } from "@/components/icon";
import { EmptyPage } from "@/components/page";

export const AdminsOnly = ({
  title,
  icon,
  children
}: {
  title: string;
  icon: IconName;
  children: React.ReactNode;
}) => {
  return (
    <EmptyPage title={title} icon={icon} action={null}>
      {children} Ask an admin if you need a change here.
    </EmptyPage>
  );
};
