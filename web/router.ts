import { createRouter } from "@tanstack/react-router";
import { ShellError } from "@/components/route-states";
import { routeTree } from "./routeTree.gen";

type Search = Record<string, string | string[]>;

const parseSearch = (search: string): Search => {
  const parsed: Search = {};
  for (const [key, value] of new URLSearchParams(search)) {
    const seen = parsed[key];
    parsed[key] = seen === undefined ? value : [...[seen].flat(), value];
  }
  return parsed;
};

const stringifySearch = (search: Record<string, unknown>): string => {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(search)) {
    for (const one of [value].flat()) {
      if (one !== undefined) params.append(key, String(one));
    }
  }
  const query = params.toString();
  return query ? `?${query}` : "";
};

export const router = createRouter({
  routeTree,
  scrollRestoration: true,
  defaultErrorComponent: ShellError,
  parseSearch,
  stringifySearch
});

declare module "@tanstack/react-router" {
  // biome-ignore lint/style/useConsistentTypeDefinitions: only an interface merges with the library's
  interface Register {
    router: typeof router;
  }
  // biome-ignore lint/style/useConsistentTypeDefinitions: only an interface merges with the library's
  interface StaticDataRouteOption {
    title?: string;
  }
}
