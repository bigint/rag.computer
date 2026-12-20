import { useQuery } from "@tanstack/react-query";
import { AutoRefresh } from "@/components/auto-refresh";
import { formatValue } from "@/components/charts/format";
import { StatGrid, StatTile } from "@/components/charts/stat-tile";
import { useCrumbs } from "@/components/crumbs";
import { Icon } from "@/components/icon";
import { ActivityCard } from "@/components/overview/activity-card";
import { HealthCard } from "@/components/overview/health-card";
import { QueueCard } from "@/components/overview/queue-card";
import { Badge, PageHeader } from "@/components/page";
import { Pending, settled } from "@/components/pending";
import { ButtonLink } from "@/components/ui/button";
import { UsageCharts } from "@/components/usage/usage-charts";
import { overviewQueries } from "@/lib/api/queries-overview";
import { usageQueries } from "@/lib/api/queries-usage";
import type { PlatformStats, Readiness } from "@/lib/api/types";
import { useCan } from "@/lib/role";
import { formatNumber, pluralize } from "@/lib/text";
import { clockUtc } from "@/lib/time";

const TOPICS = ["collections", "settings", "webhooks", "connectors"];

const attentionOf = (readiness: Readiness, platform: PlatformStats) => {
  let count = 0;
  if (!readiness.postgres) count++;
  if (!readiness.vector_store) count++;
  if (!readiness.docling) count++;
  if (readiness.embedding === false) count++;
  if (platform.queue_health.status !== "ok") count++;
  return count;
};

export const OverviewView = () => {
  useCrumbs([{ label: "Overview" }]);
  const admin = useCan("admin");
  const status = useQuery(overviewQueries.status());
  const month = useQuery(usageQueries.usage(30));
  const day = useQuery(usageQueries.usage(1));
  const activity = useQuery({ ...overviewQueries.activity(), enabled: admin });

  const overview = status.data;
  if (!overview || !settled([month, day, activity])) {
    return (
      <div data-wide="" className="flex flex-col gap-5">
        <Pending queries={[status]} />
      </div>
    );
  }
  const { platform, readiness } = overview;
  const docs = platform.documents;
  const attention = attentionOf(readiness, platform);

  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={TOPICS} />
      <PageHeader
        title="Overview"
        badge={
          attention > 0 && (
            <Badge tone="warn">
              <Icon name="warn" />
              {attention} need{attention === 1 ? "s" : ""} attention
            </Badge>
          )
        }
        meta={
          <>
            <span>
              {pluralize(docs.total, "document")} in{" "}
              {pluralize(platform.collections, "collection")}
            </span>
            <span>{pluralize(platform.webhooks, "webhook")}</span>
            {status.dataUpdatedAt > 0 && (
              <span>Updated {clockUtc(status.dataUpdatedAt)}</span>
            )}
          </>
        }
      >
        <ButtonLink href="/chat">
          <Icon name="chat" /> Ask a question
        </ButtonLink>
        <ButtonLink href="/collections" variant="primary">
          <Icon name="collections" /> Collections
        </ButtonLink>
      </PageHeader>

      <StatGrid label="Figures">
        <StatTile
          label="Collections"
          value={formatNumber(platform.collections)}
        />
        <StatTile
          label="Documents"
          value={
            <>
              {formatNumber(docs.ready)}
              {docs.total !== docs.ready && (
                <span className="text-sm font-normal text-ink-muted">
                  {" "}
                  of {formatNumber(docs.total)}
                </span>
              )}
            </>
          }
        />
        <StatTile
          label="Chunks"
          value={formatValue(docs.total_chunks, "count")}
        />
        <StatTile
          label="Tokens"
          value={formatValue(docs.total_tokens, "count")}
        />
        <StatTile
          label="Queries in 24h"
          value={day.data ? formatNumber(day.data.queries_total) : "—"}
        />
        <StatTile
          label="Failed documents"
          value={
            <span className={docs.failed > 0 ? "text-bad" : undefined}>
              {formatNumber(docs.failed)}
            </span>
          }
        />
      </StatGrid>

      {month.data && <UsageCharts usage={month.data} />}

      <section className="grid grid-cols-auto-lg items-start gap-4">
        <HealthCard readiness={readiness} platform={platform} />
        <QueueCard platform={platform} />
      </section>

      {admin && activity.data && (
        <ActivityCard entries={activity.data.entries} />
      )}
    </div>
  );
};
