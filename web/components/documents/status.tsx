import { StatusBadge } from "@/components/ui/status";
import type { DocumentProgress, DocumentStatus } from "@/lib/api/types";
import type { Look } from "@/lib/states";
import { sentenceCase } from "@/lib/text";

export const DOCUMENT_STATUSES: DocumentStatus[] = [
  "pending",
  "processing",
  "ready",
  "failed"
];

const looks: Record<DocumentStatus, Look> = {
  pending: { tone: "mute", icon: "queued", label: "Queued" },
  processing: { tone: "info", icon: "processing", label: "Processing" },
  ready: { tone: "ok", icon: "check", label: "Ready" },
  failed: { tone: "bad", icon: "bad", label: "Failed" }
};

export const documentLook = (status: DocumentStatus): Look => looks[status];

const STEP_LABELS: Record<string, string> = {
  queued: "Queued",
  processing: "Preparing",
  model_loaded: "Model loaded",
  converting: "Parsing",
  converted: "Parsed",
  text_extracted: "Text extracted",
  chunked: "Chunked",
  embedding: "Embedding",
  complete: "Ready",
  failed: "Failed",
  retrying: "Retrying",
  cancelled: "Cancelled"
};

export const stepLabel = (step: string): string =>
  STEP_LABELS[step] ?? sentenceCase(step);

export const progressPercent = (progress: DocumentProgress): number =>
  Math.round(Math.min(Math.max(progress.progress, 0), 1) * 100);

export const DocumentStatusBadge = ({
  status,
  progress
}: {
  status: DocumentStatus;
  progress?: DocumentProgress;
}) => {
  const look = documentLook(status);
  if (status !== "processing" || !progress) return <StatusBadge {...look} />;
  return (
    <StatusBadge
      {...look}
      label={`${stepLabel(progress.step)} ${progressPercent(progress)}%`}
    />
  );
};

const UNITS = ["B", "KB", "MB", "GB", "TB"];

export const formatSize = (bytes: number): string => {
  let value = bytes;
  let step = 0;
  while (value >= 1024 && step < UNITS.length - 1) {
    value /= 1024;
    step++;
  }
  const text =
    step === 0 || value >= 100 ? String(Math.round(value)) : value.toFixed(1);
  return `${text} ${UNITS[step]}`;
};
