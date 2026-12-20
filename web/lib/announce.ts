export const ANNOUNCER = "announcer";

let waiting: ReturnType<typeof setTimeout> | undefined;

export const announce = (text: string): void => {
  const region = document.getElementById(ANNOUNCER);
  if (!region) return;
  clearTimeout(waiting);
  region.textContent = "";
  waiting = setTimeout(() => {
    waiting = undefined;
    region.textContent = text;
  }, 60);
};
