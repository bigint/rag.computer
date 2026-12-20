import { useQuery } from "@tanstack/react-query";
import { StatusMix } from "@/components/collections/status-mix";
import { Link } from "@/components/link";
import { TimeAgo } from "@/components/page";
import { NoValue, Truncate } from "@/components/ui/text";
import { collectionQueries } from "@/lib/api/queries-collections";
import type { Collection } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";
import { collectionHref } from "./changes";

export const CollectionRow = ({ collection }: { collection: Collection }) => {
  const stats = useQuery(collectionQueries.stats(collection.name));
  return (
    <tr>
      <th scope="row" className="max-w-80">
        <Link
          href={collectionHref(collection.name)}
          className="font-mono hover:underline"
        >
          {collection.name}
        </Link>
        {collection.description && (
          <Truncate
            text={collection.description}
            className="text-xs font-normal text-ink-muted"
          />
        )}
      </th>
      <td>
        <span className="font-mono text-xs whitespace-nowrap">
          {collection.embedding_model}
        </span>
        <span className="block text-xs">
          {formatNumber(collection.dimension)} dimensions
        </span>
      </td>
      <td className="text-end">{formatNumber(collection.document_count)}</td>
      <td className="text-end">
        {stats.data ? formatNumber(stats.data.total_chunks) : <NoValue />}
      </td>
      <td>
        {stats.data ? (
          <StatusMix counts={stats.data.status_counts} />
        ) : (
          <NoValue />
        )}
      </td>
      <td className="whitespace-nowrap">
        <TimeAgo time={collection.updated_at} />
      </td>
    </tr>
  );
};
