import { Toaster as Sonner } from "sonner";
import { Icon } from "@/components/icon";

export const Toaster = () => {
  return (
    <Sonner
      position="bottom-right"
      icons={{
        success: <Icon name="check" className="size-4 text-ok" />,
        error: <Icon name="bad" className="size-4 text-bad" />
      }}
      toastOptions={{
        unstyled: true,
        classNames: {
          toast:
            "flex w-(--width) items-start gap-2.5 rounded-card border border-line bg-canvas px-3.5 py-3 text-sm text-ink shadow-lg",
          error: "border-bad-line",
          icon: "mt-0.5 flex shrink-0",
          content: "min-w-0 flex-1 break-words"
        }
      }}
    />
  );
};
