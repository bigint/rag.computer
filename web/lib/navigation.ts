import {
  useLocation,
  useParams,
  useRouter as useTanStackRouter
} from "@tanstack/react-router";
import { useMemo } from "react";

export const useRouter = () => {
  const router = useTanStackRouter();
  return useMemo(
    () => ({
      push: (href: string) => {
        void router.navigate({ href });
      },
      replace: (href: string) => {
        void router.navigate({ href, replace: true, resetScroll: false });
      }
    }),
    [router]
  );
};

export const usePathname = (): string => {
  return useLocation({ select: (location) => location.pathname });
};

export const useSearchParams = (): URLSearchParams => {
  const search = useLocation({ select: (location) => location.searchStr });
  return useMemo(() => new URLSearchParams(search), [search]);
};

export const writeSearch = (
  edit: (params: URLSearchParams) => void,
  push = false
): void => {
  const params = new URLSearchParams(window.location.search);
  edit(params);
  const search = params.toString();
  const url = `${window.location.pathname}${search ? `?${search}` : ""}${window.location.hash}`;
  if (push) window.history.pushState(null, "", url);
  else window.history.replaceState(null, "", url);
};

export const useIdParam = (): string => {
  const { id = "" } = useParams({ strict: false });
  return id.toLowerCase();
};
