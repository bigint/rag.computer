import { ConfirmButton } from "@/components/confirm-button";
import { Link } from "@/components/link";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { useAction } from "@/lib/api/action";
import { purgeEmbeddingCache } from "./changes";

export const CacheCard = () => {
  const purge = useAction({
    run: purgeEmbeddingCache,
    done: (status) => ({ notice: status.message }),
    alert: true
  });
  return (
    <Card as="section" aria-labelledby="h-cache" className="min-w-0">
      <CardHeader id="h-cache" title="Embedding cache" />
      <CardBody>
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="min-w-60 flex-1">
            <div className="font-medium">Purge cached query embeddings</div>
            <div className="text-xs text-ink-muted">
              Repeated queries reuse their embeddings. Purge after changing a
              model in place; how long entries last is set in{" "}
              <Link
                href="/settings/search"
                className="text-accent underline decoration-ink-subtle underline-offset-2 hover:decoration-current"
              >
                Settings → Search
              </Link>
              .
            </div>
          </div>
          <ConfirmButton
            size="small"
            message="Purge the embedding cache?"
            detail="Queries embed again until the cache warms up. Stored documents are not touched."
            confirmLabel="Purge cache"
            disabled={purge.isPending}
            onConfirm={() => purge.mutate()}
          >
            Purge cache
          </ConfirmButton>
        </div>
      </CardBody>
    </Card>
  );
};
