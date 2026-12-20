import { RuntimeSection } from "../runtime/section";

export const ChatSettingsView = () => {
  return (
    <RuntimeSection
      title="Chat"
      cards={[
        {
          group: "chat",
          title: "Chat",
          note: "A request or a user's own preferences can override these."
        }
      ]}
    />
  );
};
