import { Card, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import type { PlatformStats, Readiness } from "@/lib/api/types";
import { checksOf } from "./health";

export const HealthCard = ({
  readiness,
  platform
}: {
  readiness: Readiness;
  platform: PlatformStats;
}) => {
  const checks = checksOf(readiness, platform);
  const healthy = readiness.status === "ok";
  return (
    <Card as="section" aria-labelledby="h-health" className="min-w-0">
      <CardHeader id="h-health" title="Health">
        <StatusBadge
          tone={healthy ? "ok" : "warn"}
          icon={healthy ? "check" : "warn"}
          label={healthy ? "Ready" : "Degraded"}
        />
      </CardHeader>
      <ul>
        {checks.map((check) => (
          <li
            key={check.name}
            className="flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-line px-4 py-2.5 first:border-t-0"
          >
            <span className="w-24 shrink-0 font-medium">{check.name}</span>
            <span className="min-w-0 flex-1 basis-48 text-ink-muted">
              {check.detail}
            </span>
            <StatusBadge {...check.look} />
          </li>
        ))}
      </ul>
    </Card>
  );
};
