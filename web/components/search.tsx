import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Link } from "@/components/link";
import { queries } from "@/lib/api/queries";
import { cx } from "@/lib/cx";
import { usePresence } from "@/lib/motion";
import { useRouter } from "@/lib/navigation";
import { pluralize } from "@/lib/text";
import { Icon, type IconName } from "./icon";
import { PLACES } from "./places";

type Result = {
  kind: "page" | "collection";
  name: string;
  href: string;
  icon: IconName;
};

const KIND_LABELS: Record<Result["kind"], string> = {
  page: "Page",
  collection: "Collection"
};

const LIMIT = 8;

const optionId = (r: Result) =>
  `search-${r.kind}-${r.href.replace(/[^a-z0-9]+/gi, "-")}`;

const pagesFor = (q: string): Result[] => {
  const words = q.trim().toLowerCase();
  return PLACES.filter((place) => place.label.toLowerCase().includes(words))
    .slice(0, LIMIT)
    .map((place) => ({
      kind: "page",
      name: place.label,
      href: place.href,
      icon: place.icon
    }));
};

const collectionsFor = async (
  client: ReturnType<typeof useQueryClient>,
  q: string
): Promise<Result[]> => {
  try {
    const body = await client.fetchQuery(
      queries.collectionNames(q.trim(), LIMIT)
    );
    return body.collections.map((c) => ({
      kind: "collection",
      name: c.name,
      href: `/collections/${encodeURIComponent(c.name)}`,
      icon: "collections"
    }));
  } catch {
    return [];
  }
};

const useJump = (input: React.RefObject<HTMLInputElement | null>) => {
  const router = useRouter();
  const client = useQueryClient();
  const [query, setQuery] = useState("");
  const [answer, setAnswer] = useState<{ q: string; results: Result[] } | null>(
    null
  );
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const opening = useRef(false);
  const current = useRef("");

  useEffect(() => () => clearTimeout(timer.current), []);

  const reset = () => {
    clearTimeout(timer.current);
    opening.current = false;
    current.current = "";
    setQuery("");
    setAnswer(null);
    setActive(-1);
  };

  const go = (r: Result) => {
    reset();
    input.current?.blur();
    router.push(r.href);
  };

  const ask = async (q: string) => {
    if (!q.trim()) {
      setAnswer(null);
      return;
    }
    const results = [...(await collectionsFor(client, q)), ...pagesFor(q)];
    if (current.current !== q) return;
    setAnswer({ q, results });
    setActive(-1);
    const first = results[0];
    if (opening.current && first) go(first);
    opening.current = false;
  };

  const change = (q: string) => {
    setQuery(q);
    setOpen(true);
    current.current = q;
    opening.current = false;
    clearTimeout(timer.current);
    timer.current = setTimeout(() => ask(q), 120);
  };

  const shown = open && answer && query.trim() ? answer : null;
  const stale = shown !== null && shown.q !== query;
  const results = shown?.results ?? [];
  const picked = results[active];

  const move = (step: number) => {
    if (!shown) {
      setOpen(true);
      return;
    }
    if (results.length === 0) return;
    setActive((at) => (at + step + results.length + 1) % (results.length + 1));
  };

  const key = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.nativeEvent.isComposing) return;
    switch (event.key) {
      case "ArrowDown":
      case "ArrowUp":
        event.preventDefault();
        move(event.key === "ArrowDown" ? 1 : -1);
        return;
      case "Escape":
        if (shown) {
          event.preventDefault();
          setOpen(false);
          setActive(-1);
        } else if (query) {
          event.preventDefault();
          reset();
        }
        return;
      case "Enter": {
        event.preventDefault();
        const known = answer?.q === query ? answer.results : undefined;
        const target = picked && !stale ? picked : known?.[0];
        if (target) {
          go(target);
        } else if (query.trim() && answer?.q !== query) {
          clearTimeout(timer.current);
          opening.current = true;
          ask(query);
        }
      }
    }
  };

  return {
    query,
    change,
    shown,
    stale,
    results,
    picked,
    key,
    reset,
    setOpen,
    setActive
  };
};

const Results = ({
  results,
  picked,
  q,
  onPick
}: {
  results: Result[];
  picked: Result | undefined;
  q: string;
  onPick: () => void;
}) =>
  results.length > 0 ? (
    <div
      id="search-results"
      role="listbox"
      aria-label="Search results"
      className="overflow-hidden rounded-md border border-line bg-canvas py-1 shadow-lg"
    >
      {results.map((r) => (
        <Link
          key={optionId(r)}
          id={optionId(r)}
          href={r.href}
          role="option"
          aria-selected={r === picked}
          tabIndex={-1}
          onMouseDown={(e) => e.preventDefault()}
          onClick={onPick}
          className={cx(
            "flex items-center gap-2 px-2.5 py-1.5 text-sm text-ink hover:bg-raised icons:size-4 icons:text-ink-faint",
            r === picked && "bg-raised"
          )}
        >
          <Icon name={r.icon} />
          <span className="truncate">{r.name}</span>
          <span className="ms-auto text-xs text-ink-faint">
            {KIND_LABELS[r.kind]}
          </span>
        </Link>
      ))}
    </div>
  ) : (
    <p className="overflow-hidden rounded-md border border-line bg-canvas px-2.5 py-2 text-xs text-ink-muted shadow-lg">
      Nothing called “{q.trim()}”.
    </p>
  );

export const Search = () => {
  const input = useRef<HTMLInputElement>(null);
  const {
    query,
    change,
    shown,
    stale,
    results,
    picked,
    key,
    reset,
    setOpen,
    setActive
  } = useJump(input);
  const [last, setLast] = useState(shown);
  if (shown && shown !== last) setLast(shown);
  const list = usePresence<HTMLDivElement>(shown !== null, "menu");

  return (
    <search className="relative block w-96 max-w-full">
      <form onSubmit={(e) => e.preventDefault()}>
        <label htmlFor="jump-q" className="sr-only">
          Search collections and pages
        </label>
        <Icon
          name="search"
          className="pointer-events-none absolute start-2.5 top-1/2 size-4 -translate-y-1/2 text-ink-subtle"
        />
        <input
          ref={input}
          type="search"
          id="jump-q"
          name="q"
          role="combobox"
          aria-autocomplete="list"
          aria-expanded={shown !== null && results.length > 0}
          aria-controls={
            shown && results.length > 0 ? "search-results" : undefined
          }
          aria-activedescendant={
            picked && !stale ? optionId(picked) : undefined
          }
          aria-keyshortcuts="Meta+K Control+K"
          placeholder="Search collections and pages"
          autoComplete="off"
          value={query}
          onChange={(e) => change(e.target.value)}
          onFocus={() => setOpen(true)}
          onBlur={() => {
            setOpen(false);
            setActive(-1);
          }}
          onKeyDown={key}
          className="h-8 max-w-none ps-8 text-xs"
        />
      </form>
      <p className="sr-only" role="status">
        {shown && !stale
          ? results.length > 0
            ? pluralize(results.length, "result")
            : "No matches"
          : ""}
      </p>
      <div className="absolute inset-x-0 top-full z-20 mt-1">
        {list.present && last && (
          <div
            ref={list.ref}
            className={cx(
              "origin-top",
              "*:transition-opacity *:duration-150",
              stale && "*:opacity-60"
            )}
            aria-busy={stale || undefined}
          >
            <Results
              results={last.results}
              picked={picked}
              q={last.q}
              onPick={() => {
                reset();
                input.current?.blur();
              }}
            />
          </div>
        )}
      </div>
    </search>
  );
};
