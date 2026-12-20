import {
  providerName,
  searchModeName,
  strategyName
} from "@/components/collections/labels";
import { Badge } from "@/components/page";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Facts } from "@/components/ui/facts";
import { NoValue } from "@/components/ui/text";
import type { Collection, CollectionStats } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";

export const EmbeddingCard = ({
  collection,
  stats
}: {
  collection: Collection;
  stats: CollectionStats;
}) => {
  return (
    <Card as="section" aria-labelledby="h-embedding" className="min-w-0">
      <CardHeader id="h-embedding" title="Configuration">
        <span className="font-mono text-xs font-normal text-ink-muted">
          {collection.id}
        </span>
      </CardHeader>
      <CardBody>
        <Facts>
          <dt>Provider</dt>
          <dd>{providerName(collection.embedding_provider)}</dd>
          <dt>Model</dt>
          <dd className="font-mono">{collection.embedding_model}</dd>
          <dt>Dimension</dt>
          <dd>{formatNumber(collection.dimension)}</dd>
          <dt>Key</dt>
          <dd>
            {collection.embedding_preset_id ? (
              "From its preset"
            ) : collection.has_api_key ? (
              "Its own key"
            ) : (
              <Badge tone="warn">No key</Badge>
            )}
          </dd>
          <dt>Vector index</dt>
          <dd>
            {stats.vectors.index === "hnsw"
              ? "HNSW, cosine"
              : "None, exact scan"}{" "}
            · {formatNumber(stats.vectors.rows)} rows
          </dd>
          <dt>Chunking</dt>
          <dd>
            {strategyName(collection.chunk_strategy)},{" "}
            {formatNumber(collection.chunk_size)} characters with{" "}
            {formatNumber(collection.chunk_overlap)} overlap
          </dd>
          <dt>Search</dt>
          <dd>
            {searchModeName(collection.default_search_mode)}, top{" "}
            {collection.default_top_k}
            {collection.default_min_score != null &&
              `, score at least ${collection.default_min_score}`}
          </dd>
          <dt>Reranking</dt>
          <dd>
            {collection.reranking_enabled ? (
              <span className="font-mono">{collection.reranking_model}</span>
            ) : (
              "Off"
            )}
          </dd>
          <dt>Elements</dt>
          <dd>
            {collection.multimodal_enabled
              ? collection.multimodal_enrichment_enabled
                ? "Kept and summarised"
                : "Kept"
              : "Off"}
          </dd>
          <dt>Tenant field</dt>
          <dd>
            {collection.tenant_field ? (
              <span className="font-mono">{collection.tenant_field}</span>
            ) : (
              <NoValue />
            )}
          </dd>
          <dt>Metadata schema</dt>
          <dd>{collection.has_metadata_schema ? "Enforced" : "None"}</dd>
        </Facts>
      </CardBody>
    </Card>
  );
};
