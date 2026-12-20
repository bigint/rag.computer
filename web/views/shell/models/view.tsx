import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { Link } from "@/components/link";
import { PageHeader } from "@/components/page";
import { Pending, settled } from "@/components/pending";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { collectionChoices } from "@/lib/api/queries-chat";
import { modelQueries } from "@/lib/api/queries-models";
import type { Collection, EmbeddingPreset } from "@/lib/api/types";
import { useCan } from "@/lib/role";
import { CacheCard } from "./cache-card";
import { CatalogCard } from "./catalog-card";
import { PresetModal } from "./preset-modal";
import { PresetsCard } from "./presets-card";

type Editing = { open: boolean; preset: EmbeddingPreset | null };

const usageOf = (collections: Collection[]): Map<string, string[]> => {
  const usage = new Map<string, string[]>();
  for (const collection of collections) {
    const id = collection.embedding_preset_id;
    if (!id) continue;
    usage.set(id, [...(usage.get(id) ?? []), collection.name]);
  }
  return usage;
};

const settingsLink =
  "text-accent underline decoration-ink-subtle underline-offset-2 hover:decoration-current";

export const ModelsView = () => {
  useCrumbs([{ label: "Models" }]);
  const admin = useCan("admin");
  const presets = useQuery({ ...modelQueries.presets(), enabled: admin });
  const catalog = useQuery(modelQueries.catalog());
  const collections = useQuery({ ...collectionChoices(), enabled: admin });
  const [editing, setEditing] = useState<Editing>({
    open: false,
    preset: null
  });
  const usage = useMemo(
    () => usageOf(collections.data?.collections ?? []),
    [collections.data]
  );

  const reads = admin ? [presets, catalog, collections] : [catalog];
  const ready = settled(reads) && reads.every((read) => read.data);

  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["collections", "settings"]} />
      <PageHeader
        title="Models"
        meta={
          <span>
            Embedding presets collections are created from, and the models
            bigRAG knows. Chat and search defaults live in{" "}
            <Link href="/settings/chat" className={settingsLink}>
              Settings → Chat
            </Link>{" "}
            and{" "}
            <Link href="/settings/search" className={settingsLink}>
              Settings → Search
            </Link>
            .
          </span>
        }
      >
        {admin && presets.data && (
          <Button
            type="button"
            variant="primary"
            size="small"
            onClick={() => setEditing({ open: true, preset: null })}
          >
            New preset
          </Button>
        )}
      </PageHeader>
      {ready ? (
        <>
          {admin && presets.data ? (
            <PresetsCard
              presets={presets.data.presets}
              usage={usage}
              onNew={() => setEditing({ open: true, preset: null })}
              onEdit={(preset) => setEditing({ open: true, preset })}
            />
          ) : (
            <Alert tone="info" title="Only admins manage embedding presets.">
              Ask an admin to add a preset for the model you need.
            </Alert>
          )}
          <CatalogCard models={catalog.data?.models ?? []} />
          {admin && <CacheCard />}
        </>
      ) : (
        <Pending queries={reads} />
      )}
      {admin && (
        <PresetModal
          open={editing.open}
          editing={editing.preset}
          usedBy={editing.preset ? (usage.get(editing.preset.id) ?? []) : []}
          catalog={catalog.data?.models ?? []}
          onClose={() => setEditing((now) => ({ ...now, open: false }))}
        />
      )}
    </div>
  );
};
