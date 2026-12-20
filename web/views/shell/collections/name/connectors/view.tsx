import { useQuery } from "@tanstack/react-query";
import { AutoRefresh } from "@/components/auto-refresh";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { EmptyState, TimeAgo } from "@/components/page";
import { Pending } from "@/components/pending";
import { ButtonLink } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { Table } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import { collectionQueries } from "@/lib/api/queries-collections";
import type { ConnectorSource, ConnectorSourceStatus } from "@/lib/api/types";
import type { Look } from "@/lib/states";
import { pluralize } from "@/lib/text";
import { longTime, timeAgoInWords } from "@/lib/time";
import { useCollection } from "../frame";

const looks: Record<ConnectorSourceStatus, Look> = {
  idle: { tone: "ok", icon: "check", label: "Idle" },
  syncing: { tone: "info", icon: "processing", label: "Syncing" },
  error: { tone: "bad", icon: "bad", label: "Error" }
};

const addHref = (name: string) =>
  `/connectors?new=1&collection=${encodeURIComponent(name)}`;

export const CollectionConnectorsView = () => {
  const collection = useCollection();
  const read = useQuery(collectionQueries.sources(collection.name));
  if (read.data === undefined) return <Pending queries={[read]} />;
  const add = (
    <ButtonLink href={addHref(collection.name)} variant="primary">
      <Icon name="plus" />
      Add source
    </ButtonLink>
  );
  if (read.data === null) {
    return (
      <EmptyState title="Connectors aren't available" icon="connectors">
        Only admins can see the sources that sync into a collection, or this
        server has no connectors.
      </EmptyState>
    );
  }
  const sources = read.data.sources;
  return (
    <>
      <AutoRefresh topics={["connectors"]} />
      {sources.length === 0 ? (
        <EmptyState title="No sources yet" icon="connectors" action={add}>
          A source keeps this collection in step with an S3 or R2 bucket prefix:
          new and changed files are uploaded, removed ones deleted.
        </EmptyState>
      ) : (
        <Card as="section" aria-label="Sources">
          <CardHeader title="S3 sources">
            <div className="flex items-center gap-3">
              <span className="text-xs font-normal text-ink-muted">
                {pluralize(sources.length, "source")}
              </span>
              <ButtonLink
                href={addHref(collection.name)}
                size="small"
                variant="primary"
              >
                <Icon name="plus" />
                Add source
              </ButtonLink>
            </div>
          </CardHeader>
          <div className="relative overflow-x-auto">
            <Table>
              <thead>
                <tr>
                  <th scope="col">Bucket and prefix</th>
                  <th scope="col">Status</th>
                  <th scope="col">Schedule</th>
                  <th scope="col">Last sync</th>
                  <th scope="col">Next sync</th>
                </tr>
              </thead>
              <tbody>
                {sources.map((s) => (
                  <SourceRow key={s.id} source={s} />
                ))}
              </tbody>
            </Table>
          </div>
          <CardFooter>
            Sync, edit and remove sources on the{" "}
            <Link
              href="/connectors"
              className="text-accent underline decoration-ink-subtle underline-offset-2"
            >
              Connectors
            </Link>{" "}
            page.
          </CardFooter>
        </Card>
      )}
    </>
  );
};

const SourceRow = ({ source }: { source: ConnectorSource }) => {
  return (
    <tr>
      <th scope="row" className="max-w-96">
        <Truncate
          mono
          text={`${source.bucket}/${source.prefix}`}
          className="text-xs"
        />
        {source.endpoint_url && (
          <Truncate
            text={source.endpoint_url}
            className="text-xs font-normal text-ink-muted"
          />
        )}
      </th>
      <td>
        <StatusBadge {...looks[source.status]} />
        {source.last_error && (
          <Truncate
            text={source.last_error}
            className="max-w-64 text-xs text-bad"
          />
        )}
      </td>
      <td className="whitespace-nowrap">
        {source.schedule_enabled
          ? `Every ${pluralize(source.sync_interval_hours, "hour")}`
          : "Manual"}
      </td>
      <td className="whitespace-nowrap">
        <TimeAgo time={source.last_sync_at} />
      </td>
      <td className="whitespace-nowrap">
        {source.schedule_enabled && source.next_sync_at ? (
          <span data-tooltip={longTime(new Date(source.next_sync_at))}>
            in {timeAgoInWords(new Date(), new Date(source.next_sync_at))}
          </span>
        ) : (
          "Not scheduled"
        )}
      </td>
    </tr>
  );
};
