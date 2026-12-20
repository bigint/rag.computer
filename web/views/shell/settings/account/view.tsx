import { useQuery } from "@tanstack/react-query";
import { Pending } from "@/components/pending";
import { SettingsTab } from "@/components/settings/layout";
import { queries } from "@/lib/api/queries";
import { PasswordCard } from "./password-card";
import { ProfileCard } from "./profile-card";
import { SessionsCard } from "./sessions-card";

export const AccountView = () => {
  const me = useQuery(queries.me());
  return (
    <SettingsTab title="Account">
      {me.data ? (
        <>
          <ProfileCard user={me.data.user} />
          <PasswordCard />
          <SessionsCard />
        </>
      ) : (
        <Pending queries={[me]} />
      )}
    </SettingsTab>
  );
};
