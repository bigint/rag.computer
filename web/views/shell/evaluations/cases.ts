import type { EvaluationCase } from "@/lib/api/types";
import { randomId } from "@/lib/uuid";

export type CaseRow = { key: string; query: string; ids: string };

export const blankRow = (): CaseRow => ({
  key: randomId(),
  query: "",
  ids: ""
});

export const idsOf = (text: string): string[] =>
  text
    .split(/[\s,;|]+/)
    .map((id) => id.trim())
    .filter((id) => id !== "");

export const casesOf = (rows: CaseRow[]): EvaluationCase[] =>
  rows
    .filter((row) => row.query.trim() !== "" || row.ids.trim() !== "")
    .map((row) => ({ query: row.query.trim(), relevant_ids: idsOf(row.ids) }));

const rowOf = (query: string, ids: string[]): CaseRow => ({
  key: randomId(),
  query,
  ids: ids.join(", ")
});

const asIds = (value: unknown): string[] | null => {
  if (Array.isArray(value)) return value.map(String);
  if (typeof value === "string") return idsOf(value);
  return null;
};

const fromJson = (text: string): CaseRow[] => {
  const parsed: unknown = JSON.parse(text);
  const list = Array.isArray(parsed)
    ? parsed
    : (parsed as { cases?: unknown })?.cases;
  if (!Array.isArray(list))
    throw new Error(
      "Paste a JSON array of cases, or an object with a cases array."
    );
  return list.map((item, index) => {
    const entry = item as { query?: unknown; relevant_ids?: unknown };
    const ids = asIds(entry.relevant_ids);
    if (typeof entry.query !== "string" || ids === null)
      throw new Error(
        `Case ${index + 1} needs a query string and a relevant_ids list.`
      );
    return rowOf(entry.query, ids);
  });
};

const csvCells = (line: string): string[] => {
  const cells: string[] = [];
  let cell = "";
  let quoted = false;
  for (let i = 0; i < line.length; i++) {
    const char = line[i];
    if (quoted) {
      if (char === '"' && line[i + 1] === '"') {
        cell += '"';
        i++;
      } else if (char === '"') quoted = false;
      else cell += char;
    } else if (char === '"') quoted = true;
    else if (char === "," || char === "\t") {
      cells.push(cell);
      cell = "";
    } else cell += char;
  }
  cells.push(cell);
  return cells.map((value) => value.trim());
};

const fromCsv = (text: string): CaseRow[] => {
  const lines = text.split(/\r?\n/).filter((line) => line.trim() !== "");
  const first = csvCells(lines[0] ?? "");
  const header = first[0]?.toLowerCase() === "query";
  const rows = (header ? lines.slice(1) : lines).map((line, index) => {
    const [query = "", ...rest] = csvCells(line);
    const ids = rest.flatMap(idsOf);
    if (query === "" || ids.length === 0)
      throw new Error(
        `Line ${index + (header ? 2 : 1)} needs a query, then one or more relevant ids.`
      );
    return rowOf(query, ids);
  });
  return rows;
};

export const parseCases = (text: string): CaseRow[] => {
  const trimmed = text.trim();
  if (trimmed === "") throw new Error("Paste some cases first.");
  const rows =
    trimmed.startsWith("[") || trimmed.startsWith("{")
      ? fromJson(trimmed)
      : fromCsv(trimmed);
  if (rows.length === 0) throw new Error("No cases were found.");
  return rows;
};

export const caseErrors = (
  errors: Record<string, string[]> | undefined,
  rows: CaseRow[]
): Map<string, string[]> => {
  const byRow = new Map<string, string[]>();
  const filled = rows.filter(
    (row) => row.query.trim() !== "" || row.ids.trim() !== ""
  );
  for (const [name, messages] of Object.entries(errors ?? {})) {
    const match = /^cases\.(\d+)\.\w+$/.exec(name);
    const row = match ? filled[Number(match[1])] : undefined;
    if (!match || !row) continue;
    byRow.set(row.key, [...(byRow.get(row.key) ?? []), ...messages]);
  }
  return byRow;
};
