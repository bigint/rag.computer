import { ApiError } from "@/lib/api/client";
import type {
  ChatCreateRequest,
  ChatDeltaEvent,
  ChatErrorEvent,
  ChatMessage,
  ChatSourcesEvent
} from "@/lib/api/types";

export type ChatEvent =
  | { name: "user_message"; data: ChatMessage }
  | { name: "sources"; data: ChatSourcesEvent }
  | { name: "delta"; data: ChatDeltaEvent }
  | { name: "assistant_message"; data: ChatMessage }
  | { name: "done"; data: Record<string, never> }
  | { name: "error"; data: ChatErrorEvent };

const parseFrame = (frame: string): ChatEvent | "end" | null => {
  let name = "message";
  const data: string[] = [];
  for (const line of frame.split(/\r?\n/)) {
    if (line.startsWith(":")) continue;
    if (line.startsWith("event:")) name = line.slice(6).trim();
    else if (line.startsWith("data:"))
      data.push(line.slice(5).replace(/^ /, ""));
  }
  const payload = data.join("\n");
  if (payload === "") return null;
  if (payload === "[DONE]") return "end";
  try {
    return { name, data: JSON.parse(payload) } as ChatEvent;
  } catch {
    return null;
  }
};

const failureOf = async (response: Response): Promise<ApiError> => {
  const text = await response.text();
  let body: unknown = text;
  try {
    body = JSON.parse(text);
  } catch {
    body = text === "" ? undefined : text;
  }
  return new ApiError(response.status, body);
};

export const streamChat = async (
  request: ChatCreateRequest,
  signal: AbortSignal,
  onEvent: (event: ChatEvent) => void
): Promise<void> => {
  const response = await fetch("/v1/chat", {
    method: "POST",
    headers: {
      Accept: "text/event-stream",
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ ...request, stream: true }),
    credentials: "same-origin",
    redirect: "error",
    signal
  });
  if (!response.ok || !response.body) throw await failureOf(response);
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  let buffer = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buffer += value;
    const frames = buffer.split(/\r?\n\r?\n/);
    buffer = frames.pop() ?? "";
    for (const frame of frames) {
      const event = parseFrame(frame);
      if (event === "end") return;
      if (event) onEvent(event);
    }
  }
  const last = parseFrame(buffer);
  if (last && last !== "end") onEvent(last);
};
