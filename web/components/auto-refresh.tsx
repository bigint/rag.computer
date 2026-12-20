import { type QueryKey, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { openLive } from "@/lib/live";

const GAP = 3_000;

export const AutoRefresh = ({
  topics,
  keys
}: {
  topics: string[];
  keys?: QueryKey[];
}) => {
  const client = useQueryClient();
  const named = topics.join(",");
  const only = JSON.stringify(keys ?? null);
  useEffect(() => {
    const queryKeys = JSON.parse(only) as QueryKey[] | null;
    let last = 0;
    let pending = false;
    let reconnecting = false;
    let timer: ReturnType<typeof setTimeout> | null = null;

    const refresh = () => {
      if (document.hidden) {
        pending = true;
        return;
      }
      const wait = last + GAP - Date.now();
      if (wait > 0) {
        timer ??= setTimeout(() => {
          timer = null;
          refresh();
        }, wait);
        return;
      }
      pending = false;
      last = Date.now();
      if (queryKeys) {
        for (const queryKey of queryKeys) {
          void client.invalidateQueries({ queryKey, exact: true });
        }
        return;
      }
      void client.invalidateQueries({
        type: "active",
        predicate: (query) => !query.meta?.stream
      });
    };
    const shown = () => {
      if (!document.hidden && pending) refresh();
    };

    const live = openLive(
      { stream: "topics", topics: named },
      {
        received: refresh,
        connected: () => {
          if (reconnecting) refresh();
        },
        disconnected: () => {
          reconnecting = true;
        }
      }
    );
    document.addEventListener("visibilitychange", shown);
    return () => {
      live.close();
      if (timer) clearTimeout(timer);
      document.removeEventListener("visibilitychange", shown);
    };
  }, [client, named, only]);
  return null;
};
