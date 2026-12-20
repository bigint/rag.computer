const termsOf = (query: string): string[] => {
  const words = query
    .toLowerCase()
    .split(/[^\p{L}\p{N}]+/u)
    .filter((word) => word.length >= 3);
  return [...new Set(words)].sort((a, b) => b.length - a.length);
};

const escapePattern = (text: string): string =>
  text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

export const Highlight = ({ text, query }: { text: string; query: string }) => {
  const terms = termsOf(query);
  if (terms.length === 0) return <>{text}</>;
  const pattern = new RegExp(
    `(?<![\\p{L}\\p{N}])(${terms.map(escapePattern).join("|")})(?![\\p{L}\\p{N}])`,
    "giu"
  );
  const parts = text.split(pattern);
  let offset = 0;
  return (
    <>
      {parts.map((part, index) => {
        const key = `${offset}:${index % 2}`;
        offset += part.length;
        return index % 2 === 1 ? (
          <mark key={key} className="rounded-sm bg-warn-soft px-0.5 text-ink">
            {part}
          </mark>
        ) : (
          <span key={key}>{part}</span>
        );
      })}
    </>
  );
};
