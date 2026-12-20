import { Legend, StackBar } from "@/components/charts/stack-bar";
import { Alert } from "@/components/ui/alert";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { Table } from "@/components/ui/table";
import type { PlatformStats } from "@/lib/api/types";
import { cx } from "@/lib/cx";
import { formatNumber } from "@/lib/text";
import { reasonOf } from "./health";

const Count = ({
  value,
  bad = false
}: {
  value: number | null;
  bad?: boolean;
}) => {
  if (value === null) return <span className="text-ink-faint">—</span>;
  return (
    <span className={cx(bad && value > 0 && "font-medium text-bad")}>
      {formatNumber(value)}
    </span>
  );
};

const HEALTH = {
  ok: { tone: "ok", icon: "check", label: "Flowing" },
  degraded: { tone: "warn", icon: "warn", label: "Slow" },
  down: { tone: "bad", icon: "bad", label: "Stalled" }
} as const;

export const QueueCard = ({ platform }: { platform: PlatformStats }) => {
  const {
    documents: d,
    queue: q,
    webhook_outbox: w,
    connector_jobs: c
  } = platform;
  const parts = [
    { label: "Ready", value: d.ready, tone: "1" as const },
    { label: "Processing", value: d.processing, tone: "2" as const },
    { label: "Waiting", value: d.pending, tone: "line" as const },
    { label: "Failed", value: d.failed, tone: "bad" as const }
  ];
  const rows: Array<[string, number, number | null, number]> = [
    ["Documents", q.pending, q.processing, q.failed],
    ["Webhook deliveries", w.pending, null, w.failed],
    ["Connector syncs", c.pending, c.running, c.failed]
  ];
  return (
    <Card
      as="section"
      aria-labelledby="h-queue"
      className="min-w-0 overflow-clip"
    >
      <CardHeader id="h-queue" title="Ingestion">
        <StatusBadge {...HEALTH[platform.queue_health.status]} />
      </CardHeader>
      <CardBody>
        {platform.queue_health.reasons.length > 0 && (
          <Alert
            tone={platform.queue_health.status === "down" ? "bad" : "warn"}
          >
            {platform.queue_health.reasons.map((reason) => (
              <p key={reason}>{reasonOf(reason)}</p>
            ))}
          </Alert>
        )}
        <div className="flex flex-col gap-2">
          <StackBar
            parts={parts}
            label={parts.map((p) => `${p.label} ${p.value}`).join(", ")}
          />
          <Legend
            items={parts.map((p) => ({
              tone: p.tone,
              label: (
                <>
                  {p.label}{" "}
                  <span className="font-medium text-ink">
                    {formatNumber(p.value)}
                  </span>
                </>
              )
            }))}
          />
        </div>
      </CardBody>
      <Table>
        <thead>
          <tr>
            <th scope="col">Queue</th>
            <th scope="col" className="text-end">
              Waiting
            </th>
            <th scope="col" className="text-end">
              Running
            </th>
            <th scope="col" className="text-end">
              Failed
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map(([name, waiting, running, failed]) => (
            <tr key={name}>
              <th scope="row">{name}</th>
              <td className="text-end">
                <Count value={waiting} />
              </td>
              <td className="text-end">
                <Count value={running} />
              </td>
              <td className="text-end">
                <Count value={failed} bad />
              </td>
            </tr>
          ))}
        </tbody>
      </Table>
      {q.retrying + q.stale_processing > 0 && (
        <p className="border-t border-line px-4 py-2.5 text-xs text-ink-muted">
          {formatNumber(q.retrying)} retrying,{" "}
          {formatNumber(q.stale_processing)} past their lease.
        </p>
      )}
    </Card>
  );
};
