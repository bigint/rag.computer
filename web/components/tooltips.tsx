import { useEffect, useRef } from "react";
import { usePathname } from "@/lib/navigation";

const DELAY = 400;
const WARM = 300;
const GAP = 6;
const GUTTER = 8;

type Trigger = HTMLElement | SVGElement;
type Point = {
  x: number;
  y: number;
};

const triggerFor = (event: Event): Trigger | null => {
  const target = event.target;
  if (!(target instanceof Element)) return null;
  const found = target.closest("[data-tooltip]") as Trigger | null;
  if (!found?.dataset.tooltip) return null;
  return found;
};

const describe = (el: HTMLDivElement, on: Trigger, add: boolean) => {
  const tooltip = on.dataset.tooltip ?? "";
  if (add && on.getAttribute("aria-label")?.includes(tooltip)) return;
  const ids = (on.getAttribute("aria-describedby") ?? "")
    .split(" ")
    .filter((id) => id && id !== el.id);
  if (add) ids.push(el.id);
  if (ids.length) on.setAttribute("aria-describedby", ids.join(" "));
  else on.removeAttribute("aria-describedby");
};

const place = (
  el: HTMLDivElement,
  trigger: Trigger | null,
  point: Point | null
) => {
  if (!trigger) return;
  const anchor = point
    ? { left: point.x, right: point.x, top: point.y, bottom: point.y }
    : trigger.getBoundingClientRect();
  const { width, height } = el.getBoundingClientRect();
  const clamp = (value: number, size: number, room: number) =>
    Math.min(Math.max(value, GUTTER), room - GUTTER - size);
  const left = (anchor.left + anchor.right) / 2 - width / 2;
  let top = anchor.top - GAP - height;
  if (top < GUTTER) top = anchor.bottom + GAP;

  el.style.setProperty(
    "left",
    `${Math.round(clamp(left, width, window.innerWidth))}px`
  );
  el.style.setProperty(
    "top",
    `${Math.round(clamp(top, height, window.innerHeight))}px`
  );
};

const watch = (el: HTMLDivElement) => {
  let trigger: Trigger | null = null;
  let pending: Trigger | null = null;
  let point: Point | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let observer: MutationObserver | undefined;
  let hiddenAt = -Infinity;

  const hide = () => {
    clearTimeout(timer);
    pending = null;
    if (!trigger) return;
    observer?.disconnect();
    describe(el, trigger, false);
    trigger = null;
    hiddenAt = performance.now();
    if (el.matches(":popover-open")) el.hidePopover();
  };

  const refresh = () => {
    if (!trigger) return;
    if (!trigger.isConnected || !trigger.dataset.tooltip) return hide();
    el.textContent = trigger.dataset.tooltip;
    place(el, trigger, point);
  };

  const show = (next: Trigger, at: Point | null = null) => {
    pending = null;
    if (!next.isConnected) return;
    el.textContent = next.dataset.tooltip ?? "";
    el.showPopover();
    trigger = next;
    point = at;
    place(el, trigger, point);
    describe(el, next, true);
    observer = new MutationObserver(refresh);
    observer.observe(next, { attributeFilter: ["data-tooltip"] });
  };

  const enter = (event: PointerEvent) => {
    if (event.pointerType === "touch") return;
    const next = triggerFor(event);
    if (!next || next === trigger || next === pending) return;
    hide();
    const at =
      next instanceof SVGElement
        ? { x: event.clientX, y: event.clientY }
        : null;
    const warm = performance.now() - hiddenAt < WARM;
    timer = setTimeout(() => show(next, at), warm ? 0 : DELAY);
    pending = next;
  };

  const leave = (event: PointerEvent) => {
    const current = pending ?? trigger;
    const to = event.relatedTarget;
    if (
      current?.contains(event.target as Node) &&
      !(to instanceof Node && current.contains(to))
    )
      hide();
  };

  const focus = (event: FocusEvent) => {
    const next = triggerFor(event);
    if (next && (event.target as Element).matches(":focus-visible")) {
      hide();
      show(next);
    }
  };

  const blur = (event: FocusEvent) => {
    if (trigger?.contains(event.target as Node)) hide();
  };

  const key = (event: KeyboardEvent) => {
    if (event.key === "Escape") hide();
  };

  const scroll = () => {
    if (trigger) hide();
  };

  const listeners: [string, EventListener, AddEventListenerOptions?][] = [
    ["pointerover", enter as EventListener],
    ["pointerout", leave as EventListener],
    ["focusin", focus as EventListener],
    ["focusout", blur as EventListener],
    ["pointerdown", hide],
    ["keydown", key as EventListener],
    ["scroll", scroll, { capture: true, passive: true }]
  ];
  for (const [name, listener, options] of listeners)
    document.addEventListener(name, listener, options);

  return () => {
    hide();
    for (const [name, listener, options] of listeners)
      document.removeEventListener(name, listener, options);
  };
};

export const Tooltips = () => {
  const tip = useRef<HTMLDivElement>(null);
  const pathname = usePathname();

  // biome-ignore lint/correctness/useExhaustiveDependencies: a new pathname is what starts it over
  useEffect(() => {
    const el = tip.current;
    if (!el) return;
    return watch(el);
  }, [pathname]);

  return (
    <div
      ref={tip}
      id="tooltip"
      className="pointer-events-none fixed max-w-80 rounded-sm bg-ink px-2 py-1 text-xs leading-snug font-medium wrap-anywhere text-canvas opacity-0 shadow-lg transition-opacity duration-100 ease-out open:opacity-100 motion-reduce:transition-none open:starting:opacity-0"
      popover="manual"
      role="tooltip"
    />
  );
};
