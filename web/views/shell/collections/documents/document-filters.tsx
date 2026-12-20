import { useEffect, useEffectEvent, useState } from "react";
import { DOCUMENT_STATUSES, documentLook } from "@/components/documents/status";
import type { DocumentSort } from "@/lib/api/queries-documents";

const SORTS: { value: string; label: string }[] = [
  { value: "created_at:desc", label: "Newest first" },
  { value: "created_at:asc", label: "Oldest first" },
  { value: "updated_at:desc", label: "Recently updated" },
  { value: "filename:asc", label: "Name, A to Z" },
  { value: "filename:desc", label: "Name, Z to A" },
  { value: "file_size:desc", label: "Largest first" },
  { value: "chunk_count:desc", label: "Most chunks" }
];

export const sortValue = (sort: DocumentSort, order: string): string =>
  `${sort}:${order}`;

const useTypedFilter = (value: string, onChange: (value: string) => void) => {
  const [text, setText] = useState(value);
  const [seen, setSeen] = useState(value);
  if (value !== seen) {
    setSeen(value);
    if (value.trim() !== text.trim()) setText(value);
  }
  const apply = useEffectEvent((wanted: string) => onChange(wanted));
  useEffect(() => {
    const wanted = text.trim();
    if (wanted === value.trim()) return;
    const timer = setTimeout(() => apply(wanted), 250);
    return () => clearTimeout(timer);
  }, [text, value]);
  return [text, setText] as const;
};

export const DocumentFilters = ({
  q,
  status,
  sort,
  setParam
}: {
  q: string;
  status: string;
  sort: string;
  setParam: (key: string, value: string) => void;
}) => {
  const [text, setText] = useTypedFilter(q, (v) => setParam("q", v));
  return (
    <form
      onSubmit={(e) => e.preventDefault()}
      data-dense=""
      className="flex flex-wrap items-center gap-3"
    >
      <label htmlFor="documents-q" className="sr-only">
        Search documents
      </label>
      <input
        type="search"
        id="documents-q"
        value={text}
        maxLength={200}
        onChange={(e) => setText(e.currentTarget.value)}
        placeholder="Name, type, error or ID"
      />
      <label htmlFor="documents-status" className="sr-only">
        Status
      </label>
      <select
        id="documents-status"
        value={status}
        onChange={(e) => setParam("status", e.currentTarget.value)}
      >
        <option value="">All statuses</option>
        {DOCUMENT_STATUSES.map((s) => (
          <option key={s} value={s}>
            {documentLook(s).label}
          </option>
        ))}
      </select>
      <label htmlFor="documents-sort" className="sr-only">
        Sort
      </label>
      <select
        id="documents-sort"
        value={sort}
        onChange={(e) =>
          setParam(
            "sort",
            e.currentTarget.value === "created_at:desc"
              ? ""
              : e.currentTarget.value
          )
        }
      >
        {SORTS.map((s) => (
          <option key={s.value} value={s.value}>
            {s.label}
          </option>
        ))}
      </select>
    </form>
  );
};
