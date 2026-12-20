import { useTypedFilter } from "@/components/collections/typed-filter";
import { Card, CardHeader } from "@/components/ui/card";
import { EmptyRow, Table } from "@/components/ui/table";
import type { Collection } from "@/lib/api/types";
import { usePathname, useRouter, useSearchParams } from "@/lib/navigation";
import { pluralize } from "@/lib/text";
import { CollectionRow } from "./row";

const matches = (collection: Collection, needle: string): boolean => {
  if (!needle) return true;
  return [collection.name, collection.description, collection.embedding_model]
    .join(" ")
    .toLowerCase()
    .includes(needle);
};

export const CollectionsTable = ({
  collections
}: {
  collections: Collection[];
}) => {
  const router = useRouter();
  const path = usePathname();
  const search = useSearchParams();
  const query = search.get("q") ?? "";
  const needle = query.trim().toLowerCase();
  const shown = collections.filter((c) => matches(c, needle));

  const setQuery = (value: string) => {
    const next = new URLSearchParams(search.toString());
    if (value) next.set("q", value);
    else next.delete("q");
    const text = next.toString();
    router.replace(text ? `${path}?${text}` : path);
  };

  return (
    <Card as="section" aria-label="All collections">
      <CardHeader>
        <form
          onSubmit={(e) => e.preventDefault()}
          data-dense=""
          className="flex flex-wrap items-center gap-3"
        >
          <SearchBox value={query} onChange={setQuery} />
        </form>
        <span className="text-xs font-normal text-ink-muted">
          {shown.length === collections.length
            ? `Showing ${pluralize(collections.length, "collection")}`
            : `Showing ${shown.length} of ${collections.length} collections`}
        </span>
      </CardHeader>
      <div className="relative overflow-x-auto">
        <Table>
          <thead>
            <tr>
              <th scope="col">Collection</th>
              <th scope="col">Embedding model</th>
              <th scope="col" className="text-end">
                Documents
              </th>
              <th scope="col" className="text-end">
                Chunks
              </th>
              <th scope="col">Status</th>
              <th scope="col">Updated</th>
            </tr>
          </thead>
          <tbody>
            {shown.map((c) => (
              <CollectionRow key={c.id} collection={c} />
            ))}
            {shown.length === 0 && (
              <EmptyRow columns={6}>No collections match this filter.</EmptyRow>
            )}
          </tbody>
        </Table>
      </div>
    </Card>
  );
};

const SearchBox = ({
  value,
  onChange
}: {
  value: string;
  onChange: (value: string) => void;
}) => {
  const [text, setText] = useTypedFilter(value, onChange);
  return (
    <>
      <label htmlFor="q" className="sr-only">
        Filter collections
      </label>
      <input
        type="search"
        id="q"
        name="q"
        value={text}
        onChange={(e) => setText(e.currentTarget.value)}
        placeholder="Filter collections"
      />
    </>
  );
};
