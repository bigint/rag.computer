import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useRef } from "react";
import { problemsOf } from "@/lib/api/action";
import { isStatus } from "@/lib/api/client";
import { newTurn, titleOf, useConversations } from "./conversations";
import type { ChatSettings } from "./settings";
import { requestOf } from "./settings";
import { streamChat } from "./stream";

const reasonOf = (error: unknown): string => {
  if (isStatus(error, 401)) return "Your session ended. Sign in again.";
  const { error: sentence, errors } = problemsOf(error);
  const first = Object.entries(errors ?? {})[0];
  if (first) return `${first[0]} ${first[1].join(", ")}`;
  return sentence ?? "Chat request failed.";
};

export const useChat = (settings: ChatSettings) => {
  const client = useQueryClient();
  const abort = useRef<AbortController | null>(null);

  useEffect(() => () => abort.current?.abort(), []);

  const stop = useCallback(() => {
    abort.current?.abort();
  }, []);

  const ask = useCallback(
    async (conversationId: string, text: string, collection: string) => {
      const store = useConversations.getState();
      if (store.streamingId) return;
      const question = newTurn("user", text, "complete");
      const answer = newTurn("assistant", "", "streaming");
      store.addTurns(conversationId, [question, answer]);
      store.setStreaming(conversationId);
      const controller = new AbortController();
      abort.current = controller;

      let pending = "";
      let frame: number | null = null;
      const flush = () => {
        frame = null;
        if (pending === "") return;
        const text = pending;
        pending = "";
        useConversations.getState().appendText(conversationId, answer.id, text);
      };
      const patch = (change: Parameters<typeof store.patchTurn>[2]) => {
        flush();
        useConversations
          .getState()
          .patchTurn(conversationId, answer.id, change);
      };

      try {
        await streamChat(
          requestOf(text, collection, settings),
          controller.signal,
          (event) => {
            switch (event.name) {
              case "sources":
                patch({
                  sources: event.data.sources,
                  timings: event.data.timings
                });
                return;
              case "delta":
                pending += event.data.delta;
                frame ??= requestAnimationFrame(flush);
                return;
              case "assistant_message":
                patch({
                  content: event.data.content,
                  status: event.data.status,
                  error: event.data.error_message,
                  sources: event.data.sources
                });
                return;
              case "error":
                patch({ status: "error", error: event.data.error });
                if (/saved chat key/i.test(event.data.error))
                  void client.invalidateQueries({ queryKey: ["preferences"] });
                return;
              default:
                return;
            }
          }
        );
        const now = useConversations
          .getState()
          .conversations.find((c) => c.id === conversationId)
          ?.turns.find((t) => t.id === answer.id);
        if (now?.status === "streaming") patch({ status: "complete" });
      } catch (error) {
        if (controller.signal.aborted) patch({ status: "stopped" });
        else patch({ status: "error", error: reasonOf(error) });
      } finally {
        if (frame !== null) cancelAnimationFrame(frame);
        flush();
        if (abort.current === controller) abort.current = null;
        useConversations.getState().setStreaming(null);
      }
    },
    [client, settings]
  );

  const send = useCallback(
    (text: string, collection: string) => {
      const store = useConversations.getState();
      const id = store.currentId ?? store.start(collection, titleOf(text));
      void ask(id, text, collection);
    },
    [ask]
  );

  const resend = useCallback(
    (conversationId: string, fromIndex: number, text: string) => {
      const store = useConversations.getState();
      const conversation = store.conversations.find(
        (c) => c.id === conversationId
      );
      if (!conversation || store.streamingId) return;
      store.cut(conversationId, fromIndex);
      void ask(conversationId, text, conversation.collection);
    },
    [ask]
  );

  return { send, resend, stop };
};
