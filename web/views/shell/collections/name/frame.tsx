import { useQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { createContext, use } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { providerName } from "@/components/collections/labels";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { Badge, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { ButtonLink } from "@/components/ui/button";
import { PathTabs } from "@/components/ui/path-tabs";
import { collectionQueries } from "@/lib/api/queries-collections";
import type { Collection } from "@/lib/api/types";
import { usePathname } from "@/lib/navigation";
import { formatNumber } from "@/lib/text";
import { collectionHref } from "../changes";

const CollectionContext = createContext<Collection | null>(null);

export const useCollection = (): Collection => {
  const collection = use(CollectionContext);
  if (!collection) throw new Error("only for pages in CollectionFrame");
  return collection;
};

const useCollectionName = (): string => {
  const { name = "" } = useParams({ strict: false });
  return name;
};

const FrameCrumbs = ({ name, base }: { name: string; base: string }) => {
  useCrumbs([
    { label: "Collections", href: "/collections" },
    { label: name, href: base, switch: { kind: "collection", current: name } }
  ]);
  return null;
};

const useDeep = (base: string): boolean => {
  const pathname = usePathname();
  return /^\/documents\/[^/]+/.test(pathname.slice(base.length));
};

const Header = ({ collection }: { collection: Collection }) => {
  const base = collectionHref(collection.name);
  return (
    <PageHeader
      title={collection.name}
      icon="collections"
      mono
      badge={
        <>
          {collection.reranking_enabled && <Badge>Reranking</Badge>}
          {collection.multimodal_enabled && <Badge>Elements</Badge>}
          {collection.tenant_field && (
            <Badge mono>{collection.tenant_field}</Badge>
          )}
        </>
      }
      meta={
        <>
          <span>{collection.description || "No description."}</span>
          <span>
            {providerName(collection.embedding_provider)}{" "}
            <span className="font-mono">{collection.embedding_model}</span>
          </span>
          <span>{formatNumber(collection.dimension)} dimensions</span>
        </>
      }
    >
      <ButtonLink href={`${base}/search`}>
        <Icon name="search" />
        Search
      </ButtonLink>
      <ButtonLink href={`${base}/documents`} variant="primary">
        <Icon name="upload" />
        Add documents
      </ButtonLink>
    </PageHeader>
  );
};

export const CollectionFrame = ({
  children
}: {
  children: React.ReactNode;
}) => {
  const name = useCollectionName();
  const base = collectionHref(name);
  const deep = useDeep(base);
  const read = useQuery(collectionQueries.one(name));
  const collection = read.data;
  const crumbs = !deep && <FrameCrumbs name={name} base={base} />;
  if (!collection) {
    return (
      <div data-wide="">
        {crumbs}
        <Pending queries={[read]} />
      </div>
    );
  }
  return (
    <div data-wide="" className="flex flex-col gap-5">
      {crumbs}
      <AutoRefresh topics={[`collection:${collection.id}`]} />
      <Header collection={collection} />
      <PathTabs
        label="Collection"
        base={base}
        tabs={[
          { path: "", label: "Overview" },
          {
            path: "documents",
            label: "Documents",
            count: collection.document_count
          },
          { path: "search", label: "Search" },
          { path: "connectors", label: "Connectors" },
          { path: "settings", label: "Settings" }
        ]}
      />
      <CollectionContext value={collection}>{children}</CollectionContext>
    </div>
  );
};
