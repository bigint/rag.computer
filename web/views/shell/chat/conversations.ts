import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { ChatSource, QueryTimings } from "@/lib/api/types";
import { randomId } from "@/lib/uuid";

export type TurnStatus = "streaming" | "complete" | "error" | "stopped";

export type Turn = {
  id: string;
  role: "user" | "assistant";
  content: string;
  status: TurnStatus;
  error: string | null;
  sources: ChatSource[];
  timings: QueryTimings | null;
  at: string;
};

export type Conversation = {
  id: string;
  title: string;
  collection: string;
  turns: Turn[];
  updatedAt: string;
};

type Store = {
  conversations: Conversation[];
  currentId: string | null;
  draftCollection: string;
  streamingId: string | null;
  open: (id: string | null) => void;
  start: (collection: string, title: string) => string;
  chooseCollection: (collection: string) => void;
  addTurns: (id: string, turns: Turn[]) => void;
  patchTurn: (id: string, turnId: string, change: Partial<Turn>) => void;
  appendText: (id: string, turnId: string, text: string) => void;
  cut: (id: string, fromIndex: number) => void;
  rename: (id: string, title: string) => void;
  remove: (id: string) => void;
  setStreaming: (id: string | null) => void;
};

const KEPT_CONVERSATIONS = 50;
const KEPT_SOURCE_TEXT = 1200;
const TITLE_LENGTH = 80;

export const titleOf = (text: string): string => {
  const line = text.replace(/\s+/g, " ").trim();
  return line.length > TITLE_LENGTH
    ? `${line.slice(0, TITLE_LENGTH - 1)}…`
    : line;
};

export const newTurn = (
  role: Turn["role"],
  content: string,
  status: TurnStatus
): Turn => ({
  id: randomId(),
  role,
  content,
  status,
  error: null,
  sources: [],
  timings: null,
  at: new Date().toISOString()
});

const touch = (
  conversations: Conversation[],
  id: string,
  change: (conversation: Conversation) => Conversation
): Conversation[] => {
  const index = conversations.findIndex((c) => c.id === id);
  const found = conversations[index];
  if (!found) return conversations;
  const next = conversations.slice();
  next[index] = change(found);
  return next;
};

const mapTurn = (
  conversation: Conversation,
  turnId: string,
  change: (turn: Turn) => Turn
): Conversation => ({
  ...conversation,
  turns: conversation.turns.map((turn) =>
    turn.id === turnId ? change(turn) : turn
  )
});

const kept = (conversation: Conversation): Conversation => ({
  ...conversation,
  turns: conversation.turns.map((turn) => ({
    ...turn,
    status: turn.status === "streaming" ? "stopped" : turn.status,
    sources: turn.sources.map((source) => ({
      ...source,
      text: source.text.slice(0, KEPT_SOURCE_TEXT),
      multimodal_elements: []
    }))
  }))
});

export const useConversations = create<Store>()(
  persist(
    (set) => ({
      conversations: [],
      currentId: null,
      draftCollection: "",
      streamingId: null,
      open: (id) => set({ currentId: id }),
      start: (collection, title) => {
        const id = randomId();
        const now = new Date().toISOString();
        set((state) => ({
          currentId: id,
          conversations: [
            { id, title, collection, turns: [], updatedAt: now },
            ...state.conversations
          ].slice(0, KEPT_CONVERSATIONS)
        }));
        return id;
      },
      chooseCollection: (collection) =>
        set((state) =>
          state.currentId
            ? {
                conversations: touch(
                  state.conversations,
                  state.currentId,
                  (c) => ({ ...c, collection })
                )
              }
            : { draftCollection: collection }
        ),
      addTurns: (id, turns) =>
        set((state) => {
          const conversations = touch(state.conversations, id, (c) => ({
            ...c,
            turns: [...c.turns, ...turns],
            updatedAt: new Date().toISOString()
          }));
          const moved = conversations.find((c) => c.id === id);
          return {
            conversations: moved
              ? [moved, ...conversations.filter((c) => c.id !== id)]
              : conversations
          };
        }),
      patchTurn: (id, turnId, change) =>
        set((state) => ({
          conversations: touch(state.conversations, id, (c) =>
            mapTurn(c, turnId, (turn) => ({ ...turn, ...change }))
          )
        })),
      appendText: (id, turnId, text) =>
        set((state) => ({
          conversations: touch(state.conversations, id, (c) =>
            mapTurn(c, turnId, (turn) => ({
              ...turn,
              content: turn.content + text
            }))
          )
        })),
      cut: (id, fromIndex) =>
        set((state) => ({
          conversations: touch(state.conversations, id, (c) => ({
            ...c,
            turns: c.turns.slice(0, fromIndex)
          }))
        })),
      rename: (id, title) =>
        set((state) => ({
          conversations: touch(state.conversations, id, (c) => ({
            ...c,
            title
          }))
        })),
      remove: (id) =>
        set((state) => ({
          conversations: state.conversations.filter((c) => c.id !== id),
          currentId: state.currentId === id ? null : state.currentId
        })),
      setStreaming: (id) => set({ streamingId: id })
    }),
    {
      name: "bigrag:chats",
      version: 1,
      partialize: (state) => ({
        conversations: state.conversations.map(kept),
        currentId: state.currentId,
        draftCollection: state.draftCollection
      })
    }
  )
);

export const useCurrent = (): Conversation | null =>
  useConversations(
    (state) => state.conversations.find((c) => c.id === state.currentId) ?? null
  );
