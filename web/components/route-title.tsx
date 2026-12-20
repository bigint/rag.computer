import { useMatches } from "@tanstack/react-router";
import { useLayoutEffect } from "react";

export const RouteTitle = () => {
  const title = useMatches({
    select: (matches) =>
      matches.findLast((match) => match.staticData.title)?.staticData.title
  });
  useLayoutEffect(() => {
    document.title = title ?? "bigRAG";
  }, [title]);
  return null;
};
