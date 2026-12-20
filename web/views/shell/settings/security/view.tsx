import { RuntimeSection } from "../runtime/section";

export const SecuritySettingsView = () => {
  return (
    <RuntimeSection
      title="Security"
      cards={[
        {
          group: "security",
          title: "Security",
          note: "Cookie changes apply to the next sign in."
        }
      ]}
    />
  );
};
