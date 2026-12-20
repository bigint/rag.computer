export type Tone = "ok" | "warn" | "bad" | "info" | "mute";

export const soft: Record<Tone, string> = {
  ok: "bg-ok-soft text-ok",
  warn: "bg-warn-soft text-warn",
  bad: "bg-bad-soft text-bad",
  info: "bg-info-soft text-info",
  mute: "bg-mute-soft text-mute"
};

export const ink: Record<Tone, string> = {
  ok: "text-ok",
  warn: "text-warn",
  bad: "text-bad",
  info: "text-info",
  mute: "text-mute"
};

export const dot: Record<Tone, string> = {
  ok: "bg-ok",
  warn: "bg-warn",
  bad: "bg-bad",
  info: "bg-info",
  mute: "bg-mute"
};

export const statusTone = (status: number): Tone => {
  if (status >= 500) return "bad";
  if (status >= 400) return "warn";
  if (status >= 300) return "mute";
  return "ok";
};
