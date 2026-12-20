import { useEffect } from "react";

export const titleOf = (...parts: (string | null | undefined)[]): string => {
  return [...parts.filter(Boolean), "bigRAG"].join(" · ");
};

export const useDocumentTitle = (title: string | null | undefined): void => {
  useEffect(() => {
    if (!title) return;
    const before = document.title;
    document.title = title;
    return () => {
      if (document.title === title) document.title = before;
    };
  }, [title]);
};
