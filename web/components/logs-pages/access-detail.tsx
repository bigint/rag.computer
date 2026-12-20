import { formatValue } from "@/components/charts/format";
import { Badge } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Facts } from "@/components/ui/facts";
import { Modal } from "@/components/ui/modal";
import { statusTone } from "@/components/ui/tone";
import type { AccessLogEntry } from "@/lib/api/types";
import { longTime } from "@/lib/time";
import { authOf, principalOf } from "./access-words";
import { MetadataFacts } from "./metadata-facts";

export const AccessDetail = ({
  entry,
  onClose
}: {
  entry: AccessLogEntry | null;
  onClose: () => void;
}) => {
  return (
    <Modal
      open={entry !== null}
      onClose={onClose}
      title="Request"
      description={entry ? longTime(entry.created_at) : undefined}
    >
      {entry && (
        <div className="flex min-w-0 flex-col gap-4">
          <div className="flex min-w-0 items-center gap-2">
            <Badge tone={statusTone(entry.status_code)} mono>
              {entry.status_code}
            </Badge>
            <span className="min-w-0 font-mono text-xs wrap-anywhere">
              {entry.method} {entry.path}
            </span>
          </div>
          <Facts>
            <dt>Who</dt>
            <dd>{principalOf(entry)}</dd>
            <dt>Signed in with</dt>
            <dd>{authOf(entry)}</dd>
            <dt>Action</dt>
            <dd className="font-mono text-xs">{entry.action}</dd>
            <dt>Outcome</dt>
            <dd>{entry.success ? "Succeeded" : "Failed"}</dd>
            <dt>Took</dt>
            <dd>{formatValue(entry.latency_ms, "ms")}</dd>
          </Facts>
          <MetadataFacts
            facts={[
              ["collection", entry.collection_name],
              ["route", entry.route],
              ["resource", entry.resource_type],
              ["resource_id", entry.resource_id],
              ["request_id", entry.request_id],
              ["actor_id", entry.actor_id],
              ["api_key_id", entry.api_key_id],
              ["ip", entry.ip],
              ["user_agent", entry.user_agent]
            ]}
            metadata={entry.metadata}
          />
          <div className="flex justify-end">
            <Button
              type="button"
              size="small"
              variant="plain"
              onClick={onClose}
            >
              Close
            </Button>
          </div>
        </div>
      )}
    </Modal>
  );
};
