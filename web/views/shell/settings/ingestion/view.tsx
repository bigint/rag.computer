import { RuntimeSection } from "../runtime/section";

export const IngestionSettingsView = () => {
  return (
    <RuntimeSection
      title="Ingestion"
      cards={[
        {
          group: "ingestion",
          title: "Uploads and conversion",
          note: "Limits apply to new uploads and vector writes."
        },
        {
          group: "queue",
          title: "Queue and connectors",
          note: "Workers read these on their next job."
        }
      ]}
    />
  );
};
