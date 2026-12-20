import { StackBar } from "@/components/charts/stack-bar";
import { formatNumber } from "@/lib/text";

type Counts = { [key in string]: number };

const count = (counts: Counts, key: string) => counts[key] ?? 0;

export const statusSentence = (counts: Counts): string => {
  const parts = [
    ["ready", "ready"],
    ["processing", "processing"],
    ["pending", "queued"],
    ["failed", "failed"]
  ]
    .filter(([key]) => count(counts, key as string) > 0)
    .map(
      ([key, word]) => `${formatNumber(count(counts, key as string))} ${word}`
    );
  return parts.length > 0 ? parts.join(", ") : "No documents";
};

export const StatusMix = ({ counts }: { counts: Counts }) => {
  const sentence = statusSentence(counts);
  return (
    <div className="flex min-w-32 flex-col gap-1">
      <StackBar
        label={sentence}
        parts={[
          { label: "Ready", value: count(counts, "ready"), tone: "ok" },
          {
            label: "Processing",
            value: count(counts, "processing"),
            tone: "2"
          },
          { label: "Queued", value: count(counts, "pending"), tone: "mute" },
          { label: "Failed", value: count(counts, "failed"), tone: "bad" }
        ]}
      />
      <span className="text-xs text-ink-muted">{sentence}</span>
    </div>
  );
};
