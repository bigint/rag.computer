import { ConfirmButton } from "@/components/confirm-button";
import { Icon } from "@/components/icon";
import { Badge, TimeAgo } from "@/components/page";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/api/action";
import type { APIKey, CreatedAPIKey } from "@/lib/api/types";
import { longTime } from "@/lib/time";
import { deleteKey, rotateKey, updateKey } from "./changes";
import { fullAccess } from "./scopes";

const Scopes = ({ scopes }: { scopes: string[] }) => {
  if (scopes.length === 0 || scopes.includes(fullAccess)) {
    return <Badge>Full access</Badge>;
  }
  return (
    <div className="flex max-w-80 flex-wrap gap-1">
      {scopes.map((scope) => (
        <Badge key={scope} mono>
          {scope}
        </Badge>
      ))}
    </div>
  );
};

const Expiry = ({ at }: { at: string | null }) => {
  if (!at) return <div className="text-ink-muted">Never expires</div>;
  if (new Date(at).getTime() <= Date.now()) {
    return (
      <div data-tooltip={longTime(at)}>
        <Badge tone="warn">
          <Icon name="warn" />
          Expired
        </Badge>
      </div>
    );
  }
  return (
    <div className="text-ink-muted">
      Expires {longTime(at).replace(/, \d\d:\d\d UTC$/, "")}
    </div>
  );
};

export const KeyRow = ({
  apiKey,
  onRotated
}: {
  apiKey: APIKey;
  onRotated: (key: CreatedAPIKey) => void;
}) => {
  const rotate = useAction({
    run: () => rotateKey(apiKey.id),
    alert: true
  });
  const toggle = useAction({
    run: () => updateKey(apiKey.id, { active: !apiKey.active }),
    done: (key) => ({
      notice: key.active ? `${key.name} turned on.` : `${key.name} turned off.`
    }),
    alert: true
  });
  const revoke = useAction({
    run: () => deleteKey(apiKey.id),
    done: () => ({ notice: `${apiKey.name} revoked.` }),
    alert: true
  });
  const busy = rotate.isPending || toggle.isPending || revoke.isPending;
  return (
    <tr>
      <th scope="row" className="whitespace-nowrap">
        <span className="flex items-center gap-2 font-medium">
          {apiKey.name}
          {!apiKey.active && (
            <Badge>
              <Icon name="off" />
              Off
            </Badge>
          )}
        </span>
        <span className="font-mono text-xs font-normal text-ink-muted">
          {apiKey.prefix}…
        </span>
      </th>
      <td>
        <Scopes scopes={apiKey.scopes} />
      </td>
      <td className="whitespace-nowrap">
        {apiKey.collection ? (
          <span className="font-mono text-xs">{apiKey.collection}</span>
        ) : (
          <span className="text-ink-muted">Any</span>
        )}
        {apiKey.tenant && (
          <div className="text-xs text-ink-muted">
            Tenant <span className="font-mono">{apiKey.tenant}</span>
          </div>
        )}
      </td>
      <td className="text-xs whitespace-nowrap">
        <div>
          Used <TimeAgo time={apiKey.last_used_at} />
        </div>
        <Expiry at={apiKey.expires_at} />
      </td>
      <td>
        <div className="flex justify-end gap-2">
          <ConfirmButton
            size="small"
            message={`Rotate ${apiKey.name}?`}
            detail="bigRAG makes a new secret and the current one stops working at once. Anything using it needs the new one."
            disabled={busy}
            onConfirm={() => rotate.mutate(undefined, { onSuccess: onRotated })}
          >
            Rotate
          </ConfirmButton>
          <Button
            type="button"
            size="small"
            disabled={busy}
            onClick={() => toggle.mutate()}
          >
            {apiKey.active ? "Turn off" : "Turn on"}
          </Button>
          <ConfirmButton
            variant="danger"
            size="small"
            message={`Revoke ${apiKey.name}?`}
            detail="Anything using this key stops working at once. This can't be undone."
            disabled={busy}
            onConfirm={() => revoke.mutate()}
          >
            Revoke
          </ConfirmButton>
        </div>
      </td>
    </tr>
  );
};
