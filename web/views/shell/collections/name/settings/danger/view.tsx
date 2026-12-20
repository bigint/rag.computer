import { useQuery } from "@tanstack/react-query";
import { DangerCard } from "@/components/settings/danger-card";
import { SettingsTab } from "@/components/settings/layout";
import { useAction } from "@/lib/api/action";
import { collectionQueries } from "@/lib/api/queries-collections";
import { pluralize } from "@/lib/text";
import { deleteCollection, truncateCollection } from "../../../changes";
import { useCollection } from "../../frame";

export const CollectionDangerView = () => {
  const collection = useCollection();
  const stats = useQuery(collectionQueries.stats(collection.name));
  const truncate = useAction({
    run: () => truncateCollection(collection.name),
    done: () => ({
      notice: `${collection.name} emptied. Its settings are kept.`
    }),
    alert: true
  });
  const remove = useAction({
    run: () => deleteCollection(collection.name),
    done: () => ({
      notice: `${collection.name} deleted.`,
      to: "/collections"
    }),
    alert: true
  });
  const held = [
    pluralize(collection.document_count, "document"),
    stats.data ? pluralize(stats.data.total_chunks, "chunk") : "their chunks"
  ].join(" and ");
  return (
    <SettingsTab title="Danger zone">
      <DangerCard
        id="truncate"
        title="Empty collection"
        what={`Remove every document from ${collection.name}`}
        detail={`Deletes ${held}, and the staged files. The embedding model and settings stay. This can't be undone.`}
        confirm={`Empty ${collection.name}?`}
        confirmDetail={`All ${held} are deleted. This can't be undone.`}
        typeToConfirm={collection.name}
        button="Empty collection"
        pending={truncate.isPending}
        onConfirm={() => truncate.mutate()}
      />
      <DangerCard
        id="delete"
        title="Delete collection"
        what={`Delete ${collection.name}`}
        detail={`Deletes the collection, its ${held}, its vector table and its connector sources. API keys pinned to it stop working. This can't be undone.`}
        confirm={`Delete ${collection.name}?`}
        confirmDetail="The collection and everything in it are gone. This can't be undone."
        typeToConfirm={collection.name}
        button="Delete collection"
        pending={remove.isPending || remove.isSuccess}
        onConfirm={() => remove.mutate()}
      />
    </SettingsTab>
  );
};
