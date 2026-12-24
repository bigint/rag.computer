export const formatNumber = (n: number): string => {
  return n.toLocaleString("en-US");
};

export const pluralize = (count: number, singular: string): string => {
  return `${formatNumber(count)} ${count === 1 ? singular : `${singular}s`}`;
};

const list = new Intl.ListFormat("en", { type: "conjunction" });

export const toSentence = (items: string[]): string => list.format(items);

export const truncate = (text: string, length: number): string => {
  const characters = Array.from(text);
  if (characters.length <= length) return text;
  return `${characters.slice(0, Math.max(length - 3, 0)).join("")}...`;
};

export const sentenceCase = (text: string): string => {
  const words = text.replace(/[_-]+/g, " ").trim();
  return words.charAt(0).toUpperCase() + words.slice(1);
};

export const versionLabel = (version: string): string =>
  /^\d/.test(version) ? `v${version}` : version;
