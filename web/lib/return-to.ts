const refused = new Set(["/sign-in"]);

const base = "http://bigrag.invalid";

const isLocalPath = (value: string): boolean => {
  return (
    value.startsWith("/") &&
    !value.startsWith("//") &&
    // biome-ignore lint/suspicious/noControlCharactersInRegex: refusing control characters is the point
    !/[\\\u0000-\u001f\u007f]/.test(value)
  );
};

export const safeReturnTo = (value: string | null | undefined): string => {
  if (!value || !isLocalPath(value)) return "/";
  let url: URL;
  try {
    url = new URL(value, base);
  } catch {
    return "/";
  }
  const path = url.pathname + url.search;
  if (url.origin !== base || refused.has(url.pathname) || !isLocalPath(path)) {
    return "/";
  }
  return path;
};
