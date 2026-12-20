import { ANNOUNCER } from "@/lib/announce";

export const Announcer = () => {
  return (
    <div
      id={ANNOUNCER}
      className="sr-only"
      role="status"
      aria-live="polite"
      aria-atomic="true"
    />
  );
};
