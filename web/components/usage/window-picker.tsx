import { Segmented, segment } from "@/components/ui/segmented";
import { useRouter, useSearchParams } from "@/lib/navigation";

export const WINDOWS = [1, 7, 30, 90, 365] as const;

const label = (days: number): string => (days === 1 ? "24h" : `${days}d`);

export const windowWords = (days: number): string =>
  days === 1 ? "the last 24 hours" : `the last ${days} days`;

export const useWindow = (
  fallback: number,
  allowed: readonly number[] = WINDOWS
): [number, (days: number) => void] => {
  const router = useRouter();
  const asked = Number(useSearchParams().get("window"));
  const days = allowed.includes(asked) ? asked : fallback;
  const setDays = (next: number) => {
    const params = new URLSearchParams(window.location.search);
    if (next === fallback) params.delete("window");
    else params.set("window", String(next));
    const query = params.toString();
    router.replace(`${window.location.pathname}${query ? `?${query}` : ""}`);
  };
  return [days, setDays];
};

export const WindowPicker = ({
  value,
  onChange,
  windows = WINDOWS
}: {
  value: number;
  onChange: (days: number) => void;
  windows?: readonly number[];
}) => {
  return (
    <Segmented role="group" aria-label="Time window">
      {windows.map((days) => (
        <button
          key={days}
          type="button"
          aria-pressed={days === value}
          onClick={() => onChange(days)}
          className={segment}
        >
          {label(days)}
        </button>
      ))}
    </Segmented>
  );
};
