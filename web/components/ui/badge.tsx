import { soft, type Tone } from "@/components/ui/tone";
import { cx } from "@/lib/cx";

export const badgeClass = (tone: Tone = "mute", mono = false): string => {
  return cx(
    "inline-flex items-center gap-1 rounded-sm px-1.5 py-0.5 text-xs font-medium whitespace-nowrap icons:size-3.5 icons:stroke-2",
    soft[tone],
    mono && "font-mono font-normal"
  );
};
