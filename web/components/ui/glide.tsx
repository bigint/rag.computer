import { useLayoutEffect, useRef, useState } from "react";
import { cx } from "@/lib/cx";

type Box = {
  x: number;
  y: number;
  width: number;
  height: number;
};

const CHOSEN = ':scope > [aria-pressed="true"], :scope > [aria-current="true"]';

export const Glide = ({ className }: { className: string }) => {
  const self = useRef<HTMLSpanElement>(null);
  const [box, setBox] = useState<Box | null>(null);

  useLayoutEffect(() => {
    const row = self.current?.parentElement;
    if (!row) return;
    const measure = () => {
      const on = row.querySelector<HTMLElement>(CHOSEN);
      if (!on) {
        row.removeAttribute("data-glide");
        setBox(null);
        return;
      }
      row.setAttribute("data-glide", "");
      setBox({
        x: on.offsetLeft,
        y: on.offsetTop,
        width: on.offsetWidth,
        height: on.offsetHeight
      });
    };
    measure();
    const changes = new MutationObserver(measure);
    changes.observe(row, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: ["aria-pressed", "aria-current"]
    });
    const sizes = new ResizeObserver(measure);
    sizes.observe(row);
    return () => {
      changes.disconnect();
      sizes.disconnect();
      row.removeAttribute("data-glide");
    };
  }, []);

  return (
    <span ref={self} aria-hidden="true" className="contents">
      {box && (
        <span
          className={cx(
            "pointer-events-none absolute top-0 left-0 transition-[translate,width,height] duration-220 ease-[cubic-bezier(0.16,1,0.3,1)] motion-reduce:transition-none",
            className
          )}
          style={{
            translate: `${box.x}px ${box.y}px`,
            width: box.width,
            height: box.height
          }}
        />
      )}
    </span>
  );
};
