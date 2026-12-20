import { Fragment, useState } from "react";
import { Meter } from "@/components/charts/meter";
import { Link } from "@/components/link";
import { TimeAgo } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import { NoValue } from "@/components/ui/text";
import type { ConnectorSource, ConnectorSyncJob } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import { duration } from "@/lib/time";
import {
  countsText,
  errorsOf,
  isActive,
  jobLooks,
  progressOf,
  triggerNames
} from "./looks";

const took = (job: ConnectorSyncJob): string | null => {
  if (!job.started_at) return null;
  const end = job.completed_at ? new Date(job.completed_at) : new Date();
  return duration((end.getTime() - new Date(job.started_at).getTime()) / 1000);
};

export const JobsCard = ({
  jobs,
  total,
  sources,
  footer
}: {
  jobs: ConnectorSyncJob[];
  total: number;
  sources?: ConnectorSource[];
  footer: React.ReactNode;
}) => {
  const columns = sources ? 7 : 6;
  return (
    <Card as="section" aria-labelledby="h-jobs" className="min-w-0">
      <CardHeader id="h-jobs" title="Sync jobs">
        <span className="text-xs font-normal text-ink-muted">
          {jobs.length < total
            ? `Newest ${jobs.length} of ${total}`
            : pluralize(total, "job")}
        </span>
      </CardHeader>
      <TableWrap flush>
        <Table className="w-full">
          <thead>
            <tr>
              <th scope="col">Status</th>
              {sources && <th scope="col">Source</th>}
              <th scope="col">Trigger</th>
              <th scope="col">Result</th>
              <th scope="col">Started</th>
              <th scope="col">Took</th>
              <th scope="col">
                <span className="sr-only">Log</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {jobs.map((job) => (
              <JobRow
                key={job.id}
                job={job}
                source={
                  sources
                    ? (sources.find((s) => s.id === job.source_id) ?? null)
                    : undefined
                }
                columns={columns}
              />
            ))}
            {jobs.length === 0 && (
              <EmptyRow columns={columns}>No syncs yet.</EmptyRow>
            )}
          </tbody>
        </Table>
      </TableWrap>
      <CardFooter>{footer}</CardFooter>
    </Card>
  );
};

const JobRow = ({
  job,
  source,
  columns
}: {
  job: ConnectorSyncJob;
  source: ConnectorSource | null | undefined;
  columns: number;
}) => {
  const [open, setOpen] = useState(false);
  const progress = progressOf(job);
  const errors = errorsOf(job);
  const active = isActive(job);
  const logId = `log-${job.id}`;
  return (
    <Fragment>
      <tr>
        <td className="whitespace-nowrap">
          <StatusBadge {...jobLooks[job.status]} />
        </td>
        {source !== undefined && (
          <td className="whitespace-nowrap">
            {source ? (
              <Link
                href={`/connectors/${source.id}`}
                className="font-mono text-xs text-ink hover:underline"
              >
                {source.root_name}
              </Link>
            ) : (
              <span className="text-ink-muted">Removed source</span>
            )}
          </td>
        )}
        <td className="whitespace-nowrap">{triggerNames[job.trigger]}</td>
        <td className="w-full max-w-0 min-w-56">
          {active && progress ? (
            <div className="flex min-w-0 flex-col gap-1">
              <span className="truncate text-xs">
                {progress.message || "Working…"}
              </span>
              <Meter value={progress.percent} max={100} className="max-w-60" />
            </div>
          ) : job.status === "failed" && job.error_message ? (
            <span className="block truncate text-xs text-bad">
              {job.error_message}
            </span>
          ) : (
            <span className="text-xs">
              {job.status === "pending" ? "Waiting to start" : countsText(job)}
            </span>
          )}
        </td>
        <td className="text-xs whitespace-nowrap">
          {job.started_at ? <TimeAgo time={job.started_at} /> : <NoValue />}
        </td>
        <td className="text-xs whitespace-nowrap">
          {took(job) ?? <NoValue />}
        </td>
        <td>
          <div className="flex justify-end">
            <Button
              type="button"
              size="small"
              variant="plain"
              aria-expanded={open}
              aria-controls={logId}
              onClick={() => setOpen(!open)}
            >
              {open ? "Hide log" : "Log"}
            </Button>
          </div>
        </td>
      </tr>
      {open && (
        <tr id={logId}>
          <td colSpan={columns} className="bg-surface">
            <dl className="grid grid-cols-facts gap-x-4 gap-y-1 py-1 font-mono text-xs terms:text-ink-faint defs:min-w-0 defs:wrap-anywhere defs:text-ink">
              <dt>job</dt>
              <dd>{job.id}</dd>
              <dt>found</dt>
              <dd>{job.total_found}</dd>
              <dt>result</dt>
              <dd>{countsText(job)}</dd>
              {progress && (
                <>
                  <dt>phase</dt>
                  <dd>
                    {progress.phase} · {progress.percent}% ·{" "}
                    {progress.processed}/{progress.total}
                  </dd>
                  {progress.message && (
                    <>
                      <dt>message</dt>
                      <dd>{progress.message}</dd>
                    </>
                  )}
                </>
              )}
              {job.error_message && (
                <>
                  <dt>error</dt>
                  <dd className="text-bad">{job.error_message}</dd>
                </>
              )}
              {errors.map((e) => (
                <Fragment key={`${e.name}\n${e.error}`}>
                  <dt>failed</dt>
                  <dd>
                    <span className="text-ink">{e.name}</span>{" "}
                    <span className="text-bad">{e.error}</span>
                  </dd>
                </Fragment>
              ))}
            </dl>
          </td>
        </tr>
      )}
    </Fragment>
  );
};
