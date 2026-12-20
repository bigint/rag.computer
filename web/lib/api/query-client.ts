import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { safeReturnTo } from "@/lib/return-to";
import { ApiError, isStatus } from "./client";

declare module "@tanstack/react-query" {
  // biome-ignore lint/style/useConsistentTypeDefinitions: only an interface merges with the library's
  interface Register {
    defaultError: Error;
    queryMeta: { stream?: boolean };
    mutationMeta: { signingIn?: boolean };
  }
}

const signInPages = new Set(["/sign-in", "/setup"]);
let leaving = false;

export const startOver = (path: string): void => {
  window.location.assign(path);
};

const signInPath = (here: string): string => {
  return `/sign-in?return_to=${encodeURIComponent(safeReturnTo(here))}`;
};

const signInAgain = (error: unknown): void => {
  if (!isStatus(error, 401) || leaving) return;
  const { pathname, search } = window.location;
  if (signInPages.has(pathname)) return;
  leaving = true;
  startOver(signInPath(pathname + search));
};

const retry = (failures: number, error: Error): boolean => {
  if (error instanceof ApiError && error.status < 500) return false;
  return failures < 2;
};

export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: signInAgain }),
  mutationCache: new MutationCache({
    onError: (error, _variables, _context, mutation) => {
      if (!mutation.meta?.signingIn) signInAgain(error);
    }
  }),
  defaultOptions: {
    queries: { staleTime: 5_000, retry },
    mutations: { retry: false }
  }
});
