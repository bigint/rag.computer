import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { EmptyState } from "@/components/page";
import { Pending } from "@/components/pending";
import { SettingsTab } from "@/components/settings/layout";
import { UnsavedGuard } from "@/components/unsaved-guard";
import { settingsQueries } from "@/lib/api/queries-settings";
import type { SettingGroup } from "@/lib/api/types";
import { useCan } from "@/lib/role";
import { changedKeys, type Drafts, GroupCard } from "./group-card";

export type GroupCardSpec = {
  group: SettingGroup;
  title: string;
  note: string;
};

const AdminsOnly = ({ title }: { title: string }) => {
  return (
    <SettingsTab title={title}>
      <EmptyState title="Admins only" icon="security">
        Only an admin can see and change these settings.
      </EmptyState>
    </SettingsTab>
  );
};

const Groups = ({
  title,
  cards,
  children
}: {
  title: string;
  cards: GroupCardSpec[];
  children?: React.ReactNode;
}) => {
  const read = useQuery(settingsQueries.settings());
  const [drafts, setDrafts] = useState<Drafts>({});
  const list = read.data;
  if (!list) return <Pending queries={[read]} />;
  const dirty =
    changedKeys(
      list.specs.filter((spec) => cards.some((c) => c.group === spec.group)),
      list.values,
      drafts
    ).length > 0;
  return (
    <>
      <AutoRefresh
        topics={["settings"]}
        keys={[settingsQueries.settings().queryKey]}
      />
      <UnsavedGuard
        dirty={dirty}
        message={`Leave ${title.toLowerCase()} settings without saving?`}
      />
      {cards.map((card) => (
        <GroupCard
          key={card.group}
          id={`group-${card.group}`}
          title={card.title}
          note={card.note}
          specs={list.specs.filter((spec) => spec.group === card.group)}
          values={list.values}
          drafts={drafts}
          setDrafts={setDrafts}
        />
      ))}
      {children}
    </>
  );
};

export const RuntimeSection = ({
  title,
  cards,
  children
}: {
  title: string;
  cards: GroupCardSpec[];
  children?: React.ReactNode;
}) => {
  const admin = useCan("admin");
  if (!admin) return <AdminsOnly title={title} />;
  return (
    <SettingsTab title={title}>
      <Groups title={title} cards={cards}>
        {children}
      </Groups>
    </SettingsTab>
  );
};
