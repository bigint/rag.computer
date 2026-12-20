import { useLayoutEffect, useRef } from "react";

export const useVars = <T extends HTMLElement | SVGElement>(
  vars: Record<`--${string}`, string>
) => {
  const ref = useRef<T>(null);
  const key = Object.entries(vars)
    .map(([name, value]) => `${name}\n${value}`)
    .join("\n\n");
  useLayoutEffect(() => {
    const style = ref.current?.style;
    if (!style) return;
    for (const pair of key.split("\n\n")) {
      const [name, value] = pair.split("\n");
      if (name && value !== undefined) style.setProperty(name, value);
    }
  }, [key]);
  return ref;
};

export const percent = (fraction: number): string => {
  const f = Number.isFinite(fraction) ? Math.min(Math.max(fraction, 0), 1) : 0;
  return `${(f * 100).toFixed(2)}%`;
};
