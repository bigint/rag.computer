import { Link } from "@/components/link";
import { TimeAgo } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import { Truncate } from "@/components/ui/text";
import { Toggle } from "@/components/ui/toggle";
import { useAction } from "@/lib/api/action";
import type { Collection, ConnectorSource } from "@/lib/api/types";
import { useRouter } from "@/lib/navigation";
import { pluralize } from "@/lib/text";
import { longTime, timeAgoInWords } from "@/lib/time";
import { syncSource, updateSource } from "./changes";
import { scheduleText, sourceLooks, tenantOf } from "./looks";

export const SourcesCard = ({
  sources,
  total,
  collection,
  collections
}: {
  sources: ConnectorSource[];
  total: number;
  collection: string;
  collections: Collection[];
}) => {
  const router = useRouter();
  const names = collections.map((c) => c.name);
  return (
    <Card as="section" aria-labelledby="h-sources" className="min-w-0">
      <CardHeader id="h-sources" title="Sources">
        <search className="flex flex-wrap items-center gap-2" data-dense="">
          <select
            aria-label="Collection"
            value={collection}
            onChange={(e) => {
              const next = e.currentTarget.value;
              router.replace(
                next
                  ? `/connectors?collection=${encodeURIComponent(next)}`
                  : "/connectors"
              );
            }}
          >
            <option value="">Every collection</option>
            {names.map((name) => (
              <option key={name} value={name}>
                {name}
              </option>
            ))}
          </select>
          <span className="text-xs font-normal text-ink-muted">
            {sources.length === total
              ? pluralize(total, "source")
              : `${sources.length} of ${pluralize(total, "source")}`}
          </span>
        </search>
      </CardHeader>
      <TableWrap flush>
        <Table className="w-full">
          <thead>
            <tr>
              <th scope="col">Status</th>
              <th scope="col">Source</th>
              <th scope="col">Collection</th>
              <th scope="col">Schedule</th>
              <th scope="col">Synced</th>
              <th scope="col">
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {sources.map((source) => (
              <SourceRow
                key={source.id}
                source={source}
                collection={collections.find(
                  (c) => c.name === source.collection_name
                )}
              />
            ))}
            {sources.length === 0 && (
              <EmptyRow columns={6}>
                No sources sync into {collection}.
              </EmptyRow>
            )}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>
        Turning a schedule on or off checks the bucket again with the saved
        keys.
      </CardFooter>
    </Card>
  );
};

const SourceRow = ({
  source,
  collection
}: {
  source: ConnectorSource;
  collection: Collection | undefined;
}) => {
  const sync = useAction({
    run: () => syncSource(source.id),
    done: () => ({ notice: `Sync of ${source.root_name} queued.` }),
    alert: true
  });
  const schedule = useAction({
    run: (on: boolean) => updateSource(source.id, { schedule_enabled: on }),
    done: (saved) => ({
      notice: saved.schedule_enabled
        ? `${saved.root_name} syncs on its schedule again.`
        : `${saved.root_name} syncs only when asked.`
    }),
    alert: true
  });
  const tenant = tenantOf(source, collection);
  return (
    <tr>
      <td className="whitespace-nowrap">
        <StatusBadge {...sourceLooks[source.status]} />
      </td>
      <th scope="row" className="w-full max-w-0 min-w-56 font-normal">
        <Link
          href={`/connectors/${source.id}`}
          className="block truncate font-mono text-xs font-medium text-ink hover:underline"
        >
          {source.root_name}
        </Link>
        {source.last_error ? (
          <Truncate text={source.last_error} className="text-xs text-bad" />
        ) : (
          tenant && (
            <span className="text-xs text-ink-muted">
              Tenant <span className="font-mono">{tenant}</span>
            </span>
          )
        )}
      </th>
      <td className="whitespace-nowrap">
        <Link
          href={`/collections/${encodeURIComponent(source.collection_name)}`}
          className="font-mono text-xs hover:text-ink hover:underline"
        >
          {source.collection_name}
        </Link>
      </td>
      <td className="whitespace-nowrap">
        <span className="flex items-center gap-2">
          <Toggle
            on={source.schedule_enabled}
            label={`Sync ${source.root_name} on a schedule`}
            disabled={schedule.isPending}
            onChange={(on) => schedule.mutate(on)}
          />
          <span className="text-xs">{scheduleText(source)}</span>
        </span>
      </td>
      <td className="text-xs whitespace-nowrap">
        <div>
          <TimeAgo time={source.last_sync_at} />
        </div>
        {source.schedule_enabled && source.next_sync_at && (
          <div className="text-ink-faint">
            Next <Upcoming time={source.next_sync_at} />
          </div>
        )}
      </td>
      <td>
        <div className="flex justify-end">
          <Button
            type="button"
            size="small"
            disabled={sync.isPending || source.status === "syncing"}
            onClick={() => sync.mutate()}
          >
            Sync now
          </Button>
        </div>
      </td>
    </tr>
  );
};

export const Upcoming = ({ time }: { time: string }) => {
  const date = new Date(time);
  if (date.getTime() <= Date.now()) return <span>Due now</span>;
  return (
    <span data-tooltip={longTime(date)}>
      in {timeAgoInWords(new Date(), date)}
    </span>
  );
};
