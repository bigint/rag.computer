import { useLayoutEffect, useRef, useState } from "react";

type Pose = {
  hidden: Keyframe;
  shown: Keyframe;
  in: number;
  out: number;
};

const poses = {
  menu: {
    hidden: { opacity: 0, transform: "translateY(-4px) scale(0.98)" },
    shown: { opacity: 1, transform: "translateY(0px) scale(1)" },
    in: 180,
    out: 120
  },
  dialog: {
    hidden: { opacity: 0, transform: "translateY(8px) scale(0.97)" },
    shown: { opacity: 1, transform: "translateY(0px) scale(1)" },
    in: 180,
    out: 120
  },
  drawer: {
    hidden: { opacity: 1, transform: "translateX(-100%)" },
    shown: { opacity: 1, transform: "translateX(0%)" },
    in: 240,
    out: 120
  },
  rise: {
    hidden: { opacity: 0, transform: "translateY(4px)" },
    shown: { opacity: 1, transform: "translateY(0px)" },
    in: 180,
    out: 120
  }
} satisfies Record<string, Pose>;

export type PoseName = keyof typeof poses;

const ENTER = "cubic-bezier(0.16, 1, 0.3, 1)";
const LEAVE = "cubic-bezier(0.4, 0, 1, 1)";

const looks = (name: PoseName): [Keyframe, Keyframe] => {
  const { hidden, shown } = poses[name];
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  return [reduced ? { ...shown, opacity: 0 } : hidden, shown];
};

const running = new WeakMap<Element, Animation>();

export const play = async (
  el: HTMLElement,
  name: PoseName,
  coming: boolean
): Promise<boolean> => {
  running.get(el)?.cancel();
  const [hidden, shown] = looks(name);
  const animation = el.animate(
    coming ? [hidden, shown] : [shown, hidden],
    coming
      ? { duration: poses[name].in, easing: ENTER }
      : { duration: poses[name].out, easing: LEAVE, fill: "forwards" }
  );
  running.set(el, animation);
  try {
    await animation.finished;
    return true;
  } catch {
    return false;
  }
};

export const settle = (el: HTMLElement) => {
  running.get(el)?.cancel();
  running.delete(el);
};

export const usePresence = <T extends HTMLElement>(
  show: boolean,
  name: PoseName
) => {
  const ref = useRef<T>(null);
  const was = useRef(show);
  const [present, setPresent] = useState(show);
  if (show && !present) setPresent(true);

  useLayoutEffect(() => {
    const el = ref.current;
    if (show === was.current || !el) return;
    was.current = show;
    if (show) play(el, name, true);
    else
      play(el, name, false).then((done) => {
        if (done) setPresent(false);
      });
  }, [show, name]);

  return { ref, present };
};
