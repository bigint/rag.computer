import { useQuery } from "@tanstack/react-query";
import { Pending, settled } from "@/components/pending";
import { collectionQueries } from "@/lib/api/queries-collections";
import { useCollection } from "../frame";
import { AnalyticsCard } from "./analytics";
import { EmbeddingCard } from "./embedding";
import { RecentDocuments } from "./recent";
import { OverviewStats } from "./stats";

export const CollectionOverviewView = () => {
  const collection = useCollection();
  const stats = useQuery(collectionQueries.stats(collection.name));
  const analytics = useQuery(collectionQueries.analytics(collection.name));
  const recent = useQuery(collectionQueries.recentDocuments(collection.name));
  if (!stats.data || !settled([analytics, recent])) {
    return <Pending queries={[stats]} />;
  }
  return (
    <div className="flex flex-col gap-5">
      <OverviewStats stats={stats.data} analytics={analytics.data} />
      <div className="grid gap-4 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <RecentDocuments
          collection={collection}
          stats={stats.data}
          documents={recent.data?.documents}
        />
        <EmbeddingCard collection={collection} stats={stats.data} />
      </div>
      {analytics.data && <AnalyticsCard analytics={analytics.data} />}
    </div>
  );
};
