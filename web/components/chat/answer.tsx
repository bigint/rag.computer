import { memo, useMemo } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { cx } from "@/lib/cx";

const CITE = "#cite-";
const CODE = /(```[\s\S]*?(?:```|$)|`[^`\n]*`)/g;
const MARKER = /\[(\d+(?:\s*,\s*\d+)*)\](?!\()/g;

const linkCitations = (content: string, count: number): string =>
  content
    .split(CODE)
    .map((part, index) =>
      index % 2 === 1
        ? part
        : part.replace(MARKER, (whole, list: string) => {
            const numbers = list.split(",").map((n) => Number(n.trim()));
            if (!numbers.every((n) => n >= 1 && n <= count)) return whole;
            return numbers.map((n) => `[${n}](${CITE}${n})`).join("");
          })
    )
    .join("");

const plugins = [remarkGfm];

const partsFor = (onCite: (n: number) => void): Components => ({
  h1: ({ node: _, ...props }) => (
    <h3 className="text-base font-semibold" {...props} />
  ),
  h2: ({ node: _, ...props }) => (
    <h3 className="text-sm font-semibold" {...props} />
  ),
  h3: ({ node: _, ...props }) => (
    <h4 className="text-sm font-semibold" {...props} />
  ),
  a: ({ node: _, href, children, ...props }) => {
    if (href?.startsWith(CITE)) {
      const n = Number(href.slice(CITE.length));
      return (
        <button
          type="button"
          onClick={() => onCite(n)}
          aria-label={`Source ${n}`}
          className="mx-0.5 inline-flex cursor-pointer items-center rounded-sm bg-raised px-1 align-baseline font-mono text-2xs font-medium text-ink hover:bg-accent-soft"
        >
          {n}
        </button>
      );
    }
    return (
      <a
        className="text-accent underline decoration-ink-subtle underline-offset-2 hover:decoration-current"
        target="_blank"
        rel="noreferrer noopener"
        href={href}
        {...props}
      >
        {children}
      </a>
    );
  },
  ul: ({ node: _, ...props }) => (
    <ul className="flex list-disc flex-col gap-1 ps-5" {...props} />
  ),
  ol: ({ node: _, ...props }) => (
    <ol className="flex list-decimal flex-col gap-1 ps-5" {...props} />
  ),
  blockquote: ({ node: _, ...props }) => (
    <blockquote
      className="border-s-2 border-line-strong ps-3 text-ink-muted"
      {...props}
    />
  ),
  pre: ({ node: _, ...props }) => (
    <pre
      className="overflow-x-auto rounded-card border border-line bg-canvas px-3.5 py-3"
      {...props}
    />
  ),
  code: ({ node: _, className, ...props }) => (
    <code
      className={cx(
        "rounded-sm bg-raised px-1 py-0.5 [pre_&]:bg-transparent [pre_&]:p-0",
        className
      )}
      {...props}
    />
  ),
  table: ({ node: _, ...props }) => (
    <div className="overflow-x-auto rounded-card border border-line bg-canvas">
      <table
        className="text-sm cells:border-t cells:border-line cells:px-3 cells:py-2 head-cells:border-t-0 head-cells:bg-surface head-cells:text-xs head-cells:font-medium head-cells:text-ink-muted"
        {...props}
      />
    </div>
  ),
  hr: ({ node: _, ...props }) => <hr className="border-line" {...props} />
});

export const Answer = memo(
  ({
    content,
    sourceCount,
    onCite
  }: {
    content: string;
    sourceCount: number;
    onCite: (n: number) => void;
  }) => {
    const parts = useMemo(() => partsFor(onCite), [onCite]);
    const linked = useMemo(
      () => linkCitations(content, sourceCount),
      [content, sourceCount]
    );
    return (
      <div className="flex min-w-0 flex-col gap-3 wrap-anywhere">
        <ReactMarkdown remarkPlugins={plugins} components={parts}>
          {linked}
        </ReactMarkdown>
      </div>
    );
  }
);
