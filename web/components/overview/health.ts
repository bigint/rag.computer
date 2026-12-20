import type { PlatformStats, Readiness } from "@/lib/api/types";
import type { Look } from "@/lib/states";

const WHY: Record<string, string> = {
  not_configured: "Not configured.",
  auth_failed: "The provider refused the key.",
  rate_limited: "The provider is rate limiting requests.",
  timeout: "It didn't answer in time.",
  unreachable: "It can't be reached.",
  misconfigured: "It is misconfigured.",
  unknown: "It failed for an unknown reason."
};

export const whyOf = (error: string | undefined): string =>
  WHY[error ?? "unknown"] ?? WHY.unknown ?? "";

const ok: Look = { tone: "ok", icon: "check", label: "Healthy" };
const down: Look = { tone: "bad", icon: "bad", label: "Down" };
const off: Look = { tone: "mute", icon: "off", label: "Not set" };

export type Check = {
  name: string;
  look: Look;
  detail: string;
};

const embeddingCheck = (r: Readiness): Check => {
  const name = "Embedding";
  if (r.embedding === true) {
    return { name, look: ok, detail: "The default provider answered a test." };
  }
  if (r.embedding === false) {
    return { name, look: down, detail: whyOf(r.embedding_error) };
  }
  if (r.embedding_error === "not_configured") {
    return {
      name,
      look: off,
      detail:
        "No default embedding key is set. Collections use their presets' keys."
    };
  }
  return {
    name,
    look: { tone: "mute", icon: "unknown", label: "Not checked" },
    detail: "The default key comes from settings."
  };
};

export const checksOf = (r: Readiness, p: PlatformStats): Check[] => [
  {
    name: "Postgres",
    look: r.postgres ? ok : down,
    detail: r.postgres ? "The database answers." : whyOf(r.postgres_error)
  },
  {
    name: "pgvector",
    look: r.vector_store ? ok : down,
    detail: r.vector_store
      ? `Version ${r.vector_store_version ?? "unknown"}.`
      : whyOf(r.vector_store_error)
  },
  {
    name: "Docling",
    look: r.docling ? ok : down,
    detail: r.docling
      ? "docling-serve converts documents."
      : whyOf(r.docling_error)
  },
  embeddingCheck(r),
  {
    name: "Workers",
    look: p.workers.online ? ok : down,
    detail: p.workers.online
      ? `${p.workers.workers} ingestion ${p.workers.workers === 1 ? "worker runs" : "workers run"} here.`
      : "No ingestion worker is running."
  }
];

const REASONS: Record<string, string> = {
  worker_offline_with_active_queue:
    "No worker is running and documents are waiting.",
  worker_offline: "No worker is running.",
  stale_processing_jobs:
    "Some documents are still processing past their lease.",
  retrying_jobs: "Some documents failed once and are being retried."
};

export const reasonOf = (reason: string): string =>
  REASONS[reason] ?? `${reason.replaceAll("_", " ")}.`;
