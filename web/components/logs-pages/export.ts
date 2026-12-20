import type { AccessLogEntry } from "@/lib/api/types";
import { principalOf } from "./access-words";

const COLUMNS: Array<[string, (entry: AccessLogEntry) => string]> = [
  ["time", (e) => e.created_at],
  ["method", (e) => e.method],
  ["path", (e) => e.path],
  ["status", (e) => String(e.status_code)],
  ["latency_ms", (e) => String(e.latency_ms)],
  ["action", (e) => e.action],
  ["collection", (e) => e.collection_name ?? ""],
  ["principal", principalOf],
  ["auth_method", (e) => e.auth_method ?? ""],
  ["ip", (e) => e.ip ?? ""],
  ["user_agent", (e) => e.user_agent ?? ""],
  ["request_id", (e) => e.request_id ?? ""]
];

const cell = (text: string): string =>
  /[",\n\r]/.test(text) ? `"${text.replaceAll('"', '""')}"` : text;

export const accessCsv = (entries: readonly AccessLogEntry[]): string =>
  [
    COLUMNS.map(([name]) => name).join(","),
    ...entries.map((entry) =>
      COLUMNS.map(([, read]) => cell(read(entry))).join(",")
    )
  ].join("\n");

export const download = (name: string, text: string, type: string): void => {
  const url = URL.createObjectURL(new Blob([text], { type }));
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  URL.revokeObjectURL(url);
};
