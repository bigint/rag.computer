const RENEW_EVERY = 10_000;
const RETRY_FIRST = 1_000;
const RETRY_MAX = 30_000;

type LiveHandlers = {
  received: (data: unknown, type: string) => void;
  connected?: () => void;
  disconnected?: () => void;
  rejected?: () => void;
};

export const openLive = (
  params: Record<string, string>,
  { received, connected, disconnected, rejected }: LiveHandlers
): { close(): void } => {
  const query = new URLSearchParams(params).toString();
  const scheme = location.protocol === "https:" ? "wss:" : "ws:";
  const url = `${scheme}//${location.host}/live?${query}`;
  let socket: WebSocket | null = null;
  let closed = false;
  let retry = RETRY_FIRST;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let renewer: ReturnType<typeof setInterval> | undefined;

  const open = () => {
    if (closed) return;
    const current = new WebSocket(url);
    socket = current;
    let confirmed = false;
    current.onmessage = (event: MessageEvent<string>) => {
      let message: { type?: string; data?: unknown };
      try {
        message = JSON.parse(event.data);
      } catch {
        return;
      }
      if (message.type === "confirm") {
        confirmed = true;
        retry = RETRY_FIRST;
        connected?.();
      } else if (message.data !== undefined) {
        received(message.data, message.type ?? "");
      }
    };
    current.onclose = async () => {
      clearInterval(renewer);
      if (closed) return;
      disconnected?.();
      if (!confirmed && (await refused())) {
        if (!closed) rejected?.();
        return;
      }
      if (closed) return;
      timer = setTimeout(open, retry);
      retry = Math.min(retry * 2, RETRY_MAX);
    };
    renewer = setInterval(() => {
      if (current.readyState === WebSocket.OPEN) current.send("renew");
    }, RENEW_EVERY);
  };

  const refused = async (): Promise<boolean> => {
    try {
      const response = await fetch(`/live?${query}`, {
        credentials: "same-origin",
        signal: AbortSignal.timeout(5_000)
      });
      return [401, 403, 404].includes(response.status);
    } catch {
      return false;
    }
  };

  open();
  return {
    close() {
      closed = true;
      clearTimeout(timer);
      clearInterval(renewer);
      socket?.close();
    }
  };
};
