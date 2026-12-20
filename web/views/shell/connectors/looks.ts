import type {
  Collection,
  ConnectorSource,
  ConnectorSourceStatus,
  ConnectorSyncJob,
  ConnectorSyncStatus,
  ConnectorSyncTrigger,
  JsonValue
} from "@/lib/api/types";
import type { Look } from "@/lib/states";
import { formatNumber, pluralize } from "@/lib/text";

export const sourceLooks: Record<ConnectorSourceStatus, Look> = {
  idle: { tone: "ok", icon: "check", label: "Idle" },
  syncing: { tone: "info", icon: "processing", label: "Syncing" },
  error: { tone: "bad", icon: "bad", label: "Error" }
};

export const jobLooks: Record<ConnectorSyncStatus, Look> = {
  pending: { tone: "mute", icon: "queued", label: "Queued" },
  running: { tone: "info", icon: "processing", label: "Running" },
  complete: { tone: "ok", icon: "check", label: "Complete" },
  failed: { tone: "bad", icon: "bad", label: "Failed" }
};

export const triggerNames: Record<ConnectorSyncTrigger, string> = {
  initial: "First sync",
  manual: "Sync now",
  scheduled: "Schedule"
};

export const intervals = [
  { hours: 1, label: "Every hour" },
  { hours: 6, label: "Every 6 hours" },
  { hours: 24, label: "Every day" },
  { hours: 168, label: "Every week" }
];

export const scheduleText = (source: ConnectorSource): string => {
  if (!source.schedule_enabled) return "Manual only";
  const known = intervals.find((i) => i.hours === source.sync_interval_hours);
  return (
    known?.label ?? `Every ${pluralize(source.sync_interval_hours, "hour")}`
  );
};

export type Progress = {
  phase: string;
  message: string;
  percent: number;
  processed: number;
  total: number;
};

const objectOf = (
  value: JsonValue | undefined
): Record<string, JsonValue> | null =>
  typeof value === "object" && value !== null && !Array.isArray(value)
    ? value
    : null;

const numberOf = (value: JsonValue | undefined): number =>
  typeof value === "number" ? value : 0;

export const progressOf = (job: ConnectorSyncJob): Progress | null => {
  const progress = objectOf(job.details.progress);
  if (!progress) return null;
  return {
    phase: typeof progress.phase === "string" ? progress.phase : "",
    message: typeof progress.message === "string" ? progress.message : "",
    percent: numberOf(progress.progress_percent),
    processed: numberOf(progress.processed_items),
    total: numberOf(progress.total_items)
  };
};

export type SyncError = { name: string; error: string };

export const errorsOf = (job: ConnectorSyncJob): SyncError[] => {
  const list = job.details.errors;
  if (!Array.isArray(list)) return [];
  return list.flatMap((item) => {
    const entry = objectOf(item);
    if (!entry) return [];
    const name =
      typeof entry.name === "string" && entry.name
        ? entry.name
        : typeof entry.remote_id === "string"
          ? entry.remote_id
          : "";
    return [
      { name, error: typeof entry.error === "string" ? entry.error : "" }
    ];
  });
};

export const countsText = (job: ConnectorSyncJob): string => {
  const parts = [
    [job.total_created, "new"],
    [job.total_updated, "updated"],
    [job.total_deleted, "removed"],
    [job.total_skipped, "unchanged"],
    [job.total_failed, "failed"]
  ] as const;
  const said = parts
    .filter(([n]) => n > 0)
    .map(([n, word]) => `${formatNumber(n)} ${word}`);
  return said.length > 0 ? said.join(", ") : "Nothing changed";
};

export const tenantOf = (
  source: ConnectorSource,
  collection: Collection | undefined
): string | null => {
  const field = collection?.tenant_field;
  if (!field) return null;
  const value = source.metadata[field];
  return typeof value === "string" && value ? value : null;
};

export const isActive = (job: ConnectorSyncJob): boolean =>
  job.status === "pending" || job.status === "running";
