import {
  SettingsFrame,
  type SettingsSection
} from "@/components/settings/layout";
import { collectionHref } from "../../changes";
import { useCollection } from "../frame";

const sections: SettingsSection[] = [
  ["general", "General", "settings"],
  ["search", "Search", "search"],
  ["ingestion", "Ingestion", "upload"],
  ["danger", "Danger zone", "warn"]
];

export const CollectionSettingsFrame = ({
  children
}: {
  children: React.ReactNode;
}) => {
  const collection = useCollection();
  return (
    <SettingsFrame
      base={`${collectionHref(collection.name)}/settings`}
      sections={sections}
      label="Collection settings"
    >
      {children}
    </SettingsFrame>
  );
};
