import { RuntimeSection } from "../runtime/section";

export const WebhookSettingsView = () => {
  return (
    <RuntimeSection
      title="Webhooks"
      cards={[
        {
          group: "webhooks",
          title: "Webhook delivery",
          note: "Retries follow the delays in order, then the delivery fails."
        }
      ]}
    />
  );
};
