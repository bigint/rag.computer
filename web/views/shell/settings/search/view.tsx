import { RuntimeSection } from "../runtime/section";

export const SearchSettingsView = () => {
  return (
    <RuntimeSection
      title="Search"
      cards={[
        {
          group: "search",
          title: "Search and embeddings",
          note: "The defaults apply to collections made without a preset."
        }
      ]}
    />
  );
};
