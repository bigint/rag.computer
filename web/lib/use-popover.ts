import { useCallback, useEffect, useRef, useState } from "react";
import { type PoseName, play, settle } from "@/lib/motion";

export const usePopover = <T extends HTMLElement>(
  pose: PoseName,
  trigger?: React.RefObject<HTMLElement | null>
) => {
  const ref = useRef<T>(null);
  const [open, setOpen] = useState(false);

  const close = useCallback(async () => {
    const el = ref.current;
    if (!el?.matches(":popover-open") || el.dataset.closing !== undefined)
      return;
    el.dataset.closing = "";
    await play(el, pose, false);
    if (el.dataset.closing === undefined) return;
    delete el.dataset.closing;
    el.hidePopover();
  }, [pose]);

  const show = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    if (el.dataset.closing !== undefined) {
      delete el.dataset.closing;
      play(el, pose, true);
    } else if (!el.matches(":popover-open")) {
      el.showPopover();
    }
  }, [pose]);

  const toggle = useCallback(() => {
    const el = ref.current;
    if (el?.matches(":popover-open") && el.dataset.closing === undefined)
      close();
    else show();
  }, [close, show]);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const before = (event: Event) => {
      if ((event as ToggleEvent).newState === "open") play(el, pose, true);
    };
    const toggled = (event: Event) => {
      const now = (event as ToggleEvent).newState === "open";
      if (!now) settle(el);
      setOpen(now);
    };
    el.addEventListener("beforetoggle", before);
    el.addEventListener("toggle", toggled);
    return () => {
      el.removeEventListener("beforetoggle", before);
      el.removeEventListener("toggle", toggled);
    };
  }, [pose]);

  useEffect(() => {
    const el = ref.current;
    if (!open || !el) return;
    const key = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !event.defaultPrevented) close();
    };
    const down = (event: PointerEvent) => {
      const target = event.target as Node;
      if (trigger?.current?.contains(target)) return;
      if (target !== el && el.contains(target)) return;
      if (target === el) {
        const box = el.getBoundingClientRect();
        const inside =
          event.clientX >= box.left &&
          event.clientX <= box.right &&
          event.clientY >= box.top &&
          event.clientY <= box.bottom;
        if (inside) return;
      }
      close();
    };
    document.addEventListener("keydown", key);
    document.addEventListener("pointerdown", down);
    return () => {
      document.removeEventListener("keydown", key);
      document.removeEventListener("pointerdown", down);
    };
  }, [open, close, trigger]);

  return { ref, open, show, close, toggle };
};
