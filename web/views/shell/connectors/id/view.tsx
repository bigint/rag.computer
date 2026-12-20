import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { PageHeader, TimeAgo } from "@/components/page";
import { Pending } from "@/components/pending";
import { ShellNotFound } from "@/components/route-states";
import { DangerCard } from "@/components/settings/danger-card";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Facts } from "@/components/ui/facts";
import { StatusBadge } from "@/components/ui/status";
import { NoValue } from "@/components/ui/text";
import { useAction } from "@/lib/api/action";
import { connectorQueries } from "@/lib/api/queries-connectors";
import type {
  Collection,
  ConnectorSource,
  ConnectorSyncJobList
} from "@/lib/api/types";
import { useIdParam } from "@/lib/navigation";
import { deleteSource, syncSource } from "../changes";
import { JobsCard } from "../jobs-card";
import { scheduleText, sourceLooks, tenantOf } from "../looks";
import { SourceFormModal } from "../source-form";
import { Upcoming } from "../sources-card";

export const SourceView = () => {
  const id = useIdParam();
  const sources = useQuery(connectorQueries.sources());
  const jobs = useQuery(connectorQueries.jobs({ source: id, limit: 50 }));
  const collections = useQuery(connectorQueries.collections());
  const source = sources.data?.sources.find((s) => s.id === id);
  useCrumbs([
    { label: "Connectors", href: "/connectors" },
    { label: source?.root_name ?? "Source" }
  ]);
  if (!sources.data || !jobs.data || !collections.data) {
    return <Pending queries={[sources, jobs, collections]} />;
  }
  if (!source) return <ShellNotFound />;
  return (
    <SourcePage
      source={source}
      collection={collections.data.collections.find(
        (c) => c.name === source.collection_name
      )}
      jobs={jobs.data}
    />
  );
};

const SourcePage = ({
  source,
  collection,
  jobs
}: {
  source: ConnectorSource;
  collection: Collection | undefined;
  jobs: ConnectorSyncJobList;
}) => {
  const [editing, setEditing] = useState(false);
  const sync = useAction({
    run: () => syncSource(source.id),
    done: () => ({ notice: "Sync queued." }),
    alert: true
  });
  const remove = useAction({
    run: () => deleteSource(source.id),
    done: () => ({ notice: `${source.root_name} removed.`, to: "/connectors" }),
    alert: true
  });
  const tenant = tenantOf(source, collection);
  const collectionHref = `/collections/${encodeURIComponent(source.collection_name)}`;
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["connectors"]} />
      <PageHeader
        title={source.root_name}
        icon="connectors"
        mono
        badge={<StatusBadge {...sourceLooks[source.status]} />}
        meta={
          <>
            <span>
              Into <Link href={collectionHref}>{source.collection_name}</Link>
            </span>
            <span>{scheduleText(source)}</span>
            <span>
              Last synced <TimeAgo time={source.last_sync_at} />
            </span>
          </>
        }
      >
        <Button type="button" onClick={() => setEditing(true)}>
          <Icon name="pencil" />
          Edit
        </Button>
        <Button
          type="button"
          variant="primary"
          disabled={sync.isPending || source.status === "syncing"}
          onClick={() => sync.mutate()}
        >
          <Icon name="retry" />
          Sync now
        </Button>
      </PageHeader>
      <SourceFormModal
        key={source.updated_at}
        source={source}
        open={editing}
        onClose={() => setEditing(false)}
      />
      {source.last_error && (
        <Alert tone="bad" title="The last sync failed.">
          <p className="wrap-anywhere">{source.last_error}</p>
        </Alert>
      )}
      <Card as="section" aria-labelledby="h-source" className="min-w-0">
        <CardHeader id="h-source" title="Source" />
        <CardBody>
          <Facts>
            <dt>Bucket</dt>
            <dd className="font-mono text-xs">{source.bucket}</dd>
            <dt>Prefix</dt>
            <dd className="font-mono text-xs">
              {source.prefix || <span className="font-sans">Whole bucket</span>}
            </dd>
            <dt>Endpoint</dt>
            <dd className="font-mono text-xs">
              {source.endpoint_url ?? <span className="font-sans">AWS S3</span>}
            </dd>
            <dt>Region</dt>
            <dd className="font-mono text-xs">{source.region}</dd>
            <dt>Addressing</dt>
            <dd>{source.force_path_style ? "Path-style" : "Virtual-hosted"}</dd>
            <dt>Keys</dt>
            <dd>
              {source.has_credentials
                ? "Saved, encrypted at rest."
                : "None saved. Edit the source to add them."}
            </dd>
            <dt>Collection</dt>
            <dd>
              <Link href={collectionHref}>{source.collection_name}</Link>
            </dd>
            {collection?.tenant_field && (
              <>
                <dt>Tenant</dt>
                <dd>
                  {tenant ? (
                    <span className="font-mono text-xs">
                      {collection.tenant_field} = {tenant}
                    </span>
                  ) : (
                    <NoValue />
                  )}
                </dd>
              </>
            )}
            <dt>Schedule</dt>
            <dd>{scheduleText(source)}</dd>
            <dt>Next sync</dt>
            <dd>
              {source.schedule_enabled && source.next_sync_at ? (
                <Upcoming time={source.next_sync_at} />
              ) : (
                <NoValue />
              )}
            </dd>
            <dt>Added</dt>
            <dd>
              <TimeAgo time={source.created_at} />
            </dd>
          </Facts>
        </CardBody>
      </Card>
      <JobsCard
        jobs={jobs.jobs}
        total={jobs.total}
        footer="A sync lists the prefix, ingests new and changed files and deletes documents whose file is gone."
      />
      <DangerCard
        id="danger"
        title="Remove"
        what="Remove this source"
        detail="Deletes its saved keys, sync history and every document it brought into the collection."
        confirm={`Remove ${source.root_name}?`}
        confirmDetail={`Its documents leave ${source.collection_name}. The bucket itself isn't touched. This can't be undone.`}
        typeToConfirm={source.bucket}
        button="Remove source"
        pending={remove.isPending}
        onConfirm={() => remove.mutate()}
      />
    </div>
  );
};
