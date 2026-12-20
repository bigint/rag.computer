import { DangerCard } from "@/components/settings/danger-card";
import { useAction } from "@/lib/api/action";
import { purgeEmbeddingCache } from "../changes";
import { RuntimeSection } from "../runtime/section";

const PurgeCache = () => {
  const purge = useAction({
    run: purgeEmbeddingCache,
    done: (status) => ({ notice: status.message }),
    alert: true
  });
  return (
    <DangerCard
      id="embedding-cache"
      title="Embedding cache"
      what="Purge the embedding cache"
      detail="Deletes every cached chunk embedding. Documents stay searchable; reprocessing them calls the provider again."
      confirm="Purge the embedding cache?"
      confirmDetail="Every cached embedding is deleted. This can't be undone."
      button="Purge cache"
      pending={purge.isPending}
      onConfirm={() => purge.mutate()}
    />
  );
};

export const RetentionSettingsView = () => {
  return (
    <RuntimeSection
      title="Retention"
      cards={[
        {
          group: "retention",
          title: "Retention",
          note: "Older rows are removed by the daily cleanup."
        }
      ]}
    >
      <PurgeCache />
    </RuntimeSection>
  );
};
