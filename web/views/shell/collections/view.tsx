import { useQuery } from "@tanstack/react-query";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { EmptyPage, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Button } from "@/components/ui/button";
import { collectionQueries } from "@/lib/api/queries-collections";
import { usePathname, useRouter, useSearchParams } from "@/lib/navigation";
import { pluralize } from "@/lib/text";
import { NewCollectionModal } from "./new/modal";
import { CollectionsSummary } from "./summary";
import { CollectionsTable } from "./table";

const useNewParam = () => {
  const router = useRouter();
  const path = usePathname();
  const search = useSearchParams();
  const open = search.get("new") === "1";
  const set = (on: boolean) => {
    const next = new URLSearchParams(search.toString());
    if (on) next.set("new", "1");
    else next.delete("new");
    const text = next.toString();
    router.replace(text ? `${path}?${text}` : path);
  };
  return [open, set] as const;
};

export const CollectionsView = () => {
  useCrumbs([{ label: "Collections", href: "/collections" }]);
  const list = useQuery(collectionQueries.list());
  const totals = useQuery(collectionQueries.totals());
  const [creating, setCreating] = useNewParam();

  const modal = (
    <NewCollectionModal open={creating} onClose={() => setCreating(false)} />
  );

  if (!list.data || !totals.data) {
    return (
      <div data-wide="">
        <Pending queries={[list, totals]} />
        {modal}
      </div>
    );
  }

  const collections = list.data.collections;
  const newButton = (
    <Button type="button" variant="primary" onClick={() => setCreating(true)}>
      <Icon name="plus" />
      New collection
    </Button>
  );

  if (collections.length === 0) {
    return (
      <>
        <AutoRefresh topics={["collections"]} />
        <EmptyPage
          title="No collections yet"
          icon="collections"
          action={newButton}
        >
          A collection holds documents and their chunks under one embedding
          model. Create one, then upload files or connect a bucket.
        </EmptyPage>
        {modal}
      </>
    );
  }

  const failed = totals.data.documents_failed;
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["collections"]} />
      <PageHeader
        title="Collections"
        meta={
          <span>
            {pluralize(collections.length, "collection")} holding{" "}
            {pluralize(totals.data.documents_total, "document")}. Each one keeps
            its documents, chunks and vectors under one embedding model.
          </span>
        }
      >
        {newButton}
      </PageHeader>
      <CollectionsSummary totals={totals.data} failed={failed} />
      <CollectionsTable collections={collections} />
      {modal}
    </div>
  );
};
