import type { PageOptions } from "../types/index.js";

export function pageParams(options: PageOptions = {}): Record<string, string> {
  const params: Record<string, string> = {};
  if (options.limit !== undefined) params.limit = String(options.limit);
  if (options.offset !== undefined) params.offset = String(options.offset);
  if (options.cursor !== undefined) params.cursor = options.cursor;
  if (options.include_total !== undefined) {
    params.include_total = options.include_total ? "true" : "false";
  }
  return params;
}

export function windowParams(windowDays: number | undefined): Record<string, string> {
  return windowDays === undefined ? {} : { window_days: String(windowDays) };
}

export async function* paginate<T, P extends { next_cursor?: string | null }>(
  pageSize: number,
  fetchPage: (position: { cursor?: string; offset?: number }) => Promise<P>,
  itemsOf: (page: P) => T[],
): AsyncGenerator<T> {
  let cursor: string | undefined;
  let offset = 0;
  while (true) {
    const page = await fetchPage(cursor === undefined ? { offset } : { cursor });
    const items = itemsOf(page);
    for (const item of items) yield item;
    if (page.next_cursor) {
      cursor = page.next_cursor;
      continue;
    }
    if (cursor !== undefined || items.length < pageSize) return;
    offset += items.length;
  }
}
