import { type Plot, W } from "./draw";
import { useHoverSync } from "./hover-sync";

const STEP: Record<string, (i: number, last: number) => number> = {
  ArrowLeft: (i) => Math.max(i - 1, 0),
  ArrowRight: (i, last) => (i < 0 ? last : Math.min(i + 1, last)),
  Home: () => 0,
  End: (_, last) => last
};

export const HoverLayer = ({ plot, title }: { plot: Plot; title: string }) => {
  const sync = useHoverSync();

  const move = (event: React.PointerEvent<HTMLDivElement>) => {
    const box = event.currentTarget.getBoundingClientRect();
    if (box.width === 0) return;
    const at = ((event.clientX - box.left) / box.width) * W;
    let best: number | null = null;
    for (const t of plot.times) {
      if (
        best == null ||
        Math.abs(plot.x(t) - at) < Math.abs(plot.x(best) - at)
      ) {
        best = t;
      }
    }
    sync.set(best);
  };
  const leave = () => sync.set(null);
  const key = (event: React.KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape") return sync.set(null);
    const step = STEP[event.key];
    const { times } = plot;
    if (!step || times.length === 0) return;
    event.preventDefault();
    const i = sync.t == null ? -1 : times.indexOf(sync.t);
    sync.set(times[step(i, times.length - 1)] ?? null);
  };

  return (
    // biome-ignore lint/a11y/noNoninteractiveElementInteractions: the pointer and the arrow keys read the plot's times
    <div
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the arrow keys step through the plot's times
      tabIndex={0}
      role="application"
      aria-label={`${title}: use the arrow keys to read values`}
      className="absolute inset-0 cursor-crosshair touch-pan-y"
      onPointerMove={move}
      onPointerLeave={leave}
      onKeyDown={key}
      onBlur={leave}
    />
  );
};
