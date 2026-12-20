import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Facts } from "@/components/ui/facts";
import { StatusBadge } from "@/components/ui/status";
import type { Readiness } from "@/lib/api/types";
import { versionLabel } from "@/lib/text";

export const VersionCard = ({
  version,
  readiness
}: {
  version: string;
  readiness?: Readiness;
}) => {
  return (
    <Card as="section" aria-labelledby="h-about" className="min-w-0">
      <CardHeader id="h-about" title="About" />
      <CardBody>
        <Facts>
          <dt>Version</dt>
          <dd className="font-mono">{versionLabel(version)}</dd>
          {readiness && (
            <>
              <dt>Readiness</dt>
              <dd>
                <StatusBadge
                  tone={readiness.status === "ok" ? "ok" : "warn"}
                  icon={readiness.status === "ok" ? "check" : "warn"}
                  label={readiness.status === "ok" ? "Ready" : "Degraded"}
                />
              </dd>
            </>
          )}
          <dt>Source</dt>
          <dd>
            <a
              href="https://github.com/bigint/rag.computer"
              target="_blank"
              rel="noreferrer"
            >
              github.com/bigint/rag.computer
            </a>
          </dd>
        </Facts>
      </CardBody>
    </Card>
  );
};
