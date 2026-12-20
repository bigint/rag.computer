import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";
import { get } from "./client";
import type { Webhook, WebhookDeliveryList, WebhookList } from "./types";

export const webhookQueries = {
  list: () =>
    queryOptions({
      queryKey: ["webhooks"],
      queryFn: () =>
        get<WebhookList>("/v1/admin/webhooks", {
          limit: 100,
          include_total: true
        })
    }),
  one: (id: string) =>
    queryOptions({
      queryKey: ["webhooks", id],
      queryFn: () => get<Webhook>(`/v1/admin/webhooks/${id}`)
    }),
  deliveries: (id: string) =>
    infiniteQueryOptions({
      queryKey: ["webhooks", id, "deliveries"],
      queryFn: ({ pageParam }) =>
        get<WebhookDeliveryList>(`/v1/admin/webhooks/${id}/deliveries`, {
          limit: 25,
          cursor: pageParam || undefined,
          include_total: pageParam === ""
        }),
      initialPageParam: "",
      getNextPageParam: (last) => last.next_cursor ?? undefined
    })
};
