import { DangerCard } from "@/components/settings/danger-card";
import { useAction } from "@/lib/api/action";
import { resetSettings } from "../changes";

export const ResetCard = () => {
  const reset = useAction({
    run: () => resetSettings([]),
    done: () => ({ notice: "Every setting is back to its default." }),
    alert: true
  });
  return (
    <DangerCard
      id="reset-settings"
      title="Reset settings"
      what="Reset every runtime setting"
      detail="Search, chat, ingestion, security, retention and webhook settings go back to their defaults, and saved provider keys are removed."
      confirm="Reset every setting?"
      confirmDetail="Every setting changed here goes back to its default and saved keys are deleted. This can't be undone."
      typeToConfirm="reset"
      button="Reset settings"
      pending={reset.isPending}
      onConfirm={() => reset.mutate()}
    />
  );
};
