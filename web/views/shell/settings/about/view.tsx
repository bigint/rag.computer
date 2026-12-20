import { useQuery } from "@tanstack/react-query";
import { Pending } from "@/components/pending";
import { SettingsTab } from "@/components/settings/layout";
import { overviewQueries } from "@/lib/api/queries-overview";
import { settingsQueries } from "@/lib/api/queries-settings";
import { useCan } from "@/lib/role";
import { ResetCard } from "./reset-card";
import { StorageCard } from "./storage-card";
import { VersionCard } from "./version-card";

const AdminCards = () => {
  const storage = useQuery(settingsQueries.vectorStorage());
  return (
    <>
      {storage.data ? (
        <StorageCard storage={storage.data} />
      ) : (
        <Pending queries={[storage]} />
      )}
      <ResetCard />
    </>
  );
};

export const AboutView = () => {
  const admin = useCan("admin");
  const health = useQuery(settingsQueries.health());
  const status = useQuery(overviewQueries.status());
  return (
    <SettingsTab title="About">
      {health.data ? (
        <VersionCard
          version={health.data.version}
          readiness={status.data?.readiness}
        />
      ) : (
        <Pending queries={[health]} />
      )}
      {admin && <AdminCards />}
    </SettingsTab>
  );
};
