import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { EmptyState, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { AdminsOnly } from "@/components/users/admins-only";
import { queries } from "@/lib/api/queries";
import { connectorQueries } from "@/lib/api/queries-connectors";
import { useRouter, useSearchParams } from "@/lib/navigation";
import { formatNumber } from "@/lib/text";
import { JobsCard } from "./jobs-card";
import { isActive } from "./looks";
import { SourceFormModal } from "./source-form";
import { SourcesCard } from "./sources-card";

export const ConnectorsView = () => {
  useCrumbs([{ label: "Connectors", href: "/connectors" }]);
  const params = useSearchParams();
  const router = useRouter();
  const collection = params.get("collection") ?? "";
  const asked = params.get("new") === "1";
  const [creating, setCreating] = useState(asked);
  const me = useQuery(queries.me());
  const admin = me.data?.user.role === "admin";
  const sources = useQuery({ ...connectorQueries.sources(), enabled: admin });
  const jobs = useQuery({
    ...connectorQueries.jobs({ collection, limit: 25 }),
    enabled: admin
  });
  const collections = useQuery({
    ...connectorQueries.collections(),
    enabled: admin
  });
  if (me.data && !admin) {
    return (
      <AdminsOnly title="Connectors" icon="connectors">
        Only admins can manage connectors.
      </AdminsOnly>
    );
  }
  if (!sources.data || !jobs.data || !collections.data) {
    return <Pending queries={[me, sources, jobs, collections]} />;
  }
  const all = sources.data.sources;
  const shown = collection
    ? all.filter((s) => s.collection_name === collection)
    : all;
  const syncing = all.filter((s) => s.status === "syncing").length;
  const failing = all.filter((s) => s.status === "error").length;
  const waiting = jobs.data.jobs.filter(isActive).length;
  const closeNew = () => {
    setCreating(false);
    if (asked) {
      router.replace(
        collection
          ? `/connectors?collection=${encodeURIComponent(collection)}`
          : "/connectors"
      );
    }
  };
  const addButton = (
    <Button type="button" variant="primary" onClick={() => setCreating(true)}>
      <Icon name="plus" />
      Add S3 source
    </Button>
  );
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["connectors"]} />
      <PageHeader
        title="Connectors"
        meta={
          <span>
            S3 and S3-compatible buckets (R2, MinIO and others) mirrored into
            collections, on a schedule or on demand.
          </span>
        }
      >
        {addButton}
      </PageHeader>
      <SourceFormModal
        key={collection}
        collection={collection}
        open={creating}
        onClose={closeNew}
        onSaved={(saved) => router.push(`/connectors/${saved.id}`)}
      />
      {all.length === 0 ? (
        <EmptyState title="No sources yet" icon="connectors" action={addButton}>
          Point bigRAG at a bucket prefix and it keeps a collection in step with
          it: new and changed files are ingested, removed ones deleted.
        </EmptyState>
      ) : (
        <>
          <StatGrid label="Connector figures">
            <StatTile label="Sources" value={formatNumber(all.length)} />
            <StatTile label="Syncing now" value={formatNumber(syncing)} />
            <StatTile label="With errors" value={formatNumber(failing)} />
            <StatTile
              label="Jobs waiting or running"
              value={formatNumber(waiting)}
            />
          </StatGrid>
          <SourcesCard
            sources={shown}
            total={all.length}
            collection={collection}
            collections={collections.data.collections}
          />
          <JobsCard
            jobs={jobs.data.jobs}
            total={jobs.data.total}
            sources={all}
            footer={
              collection
                ? `Syncs into ${collection}. Open a source for all its syncs.`
                : "Open a source for all its syncs. A source syncs one job at a time."
            }
          />
        </>
      )}
    </div>
  );
};
