import { Segmented, segment } from "@/components/ui/segmented";
import { useSearchParams, writeSearch } from "@/lib/navigation";
import { usePrefs } from "@/lib/prefs";
import { isRange, RANGES, type Range } from "./format";

const DEFAULT_RANGE: Range = "24h";

export const useRange = (): [Range, (range: Range) => void] => {
  const asked = useSearchParams().get("range");
  const saved = usePrefs((p) => p.chartRange);
  const setPref = usePrefs((p) => p.setPref);
  const range = isRange(asked) ? asked : saved;
  const setRange = (next: Range) => {
    setPref("chartRange", next);
    writeSearch((params) => {
      if (next === DEFAULT_RANGE) params.delete("range");
      else params.set("range", next);
    });
  };
  return [range, setRange];
};

export const RangePicker = ({
  value,
  onChange
}: {
  value: Range;
  onChange: (range: Range) => void;
}) => {
  return (
    <Segmented role="group" aria-label="Time range">
      {RANGES.map((range) => (
        <button
          key={range}
          type="button"
          aria-pressed={range === value}
          onClick={() => onChange(range)}
          className={segment}
        >
          {range}
        </button>
      ))}
    </Segmented>
  );
};
