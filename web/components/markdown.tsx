import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { cx } from "@/lib/cx";

const parts: Components = {
  h1: ({ node: _, ...props }) => (
    <h3 className="text-base font-semibold" {...props} />
  ),
  h2: ({ node: _, ...props }) => (
    <h3 className="text-sm font-semibold" {...props} />
  ),
  h3: ({ node: _, ...props }) => (
    <h4 className="text-sm font-semibold" {...props} />
  ),
  p: ({ node: _, ...props }) => <p {...props} />,
  a: ({ node: _, ...props }) => (
    <a
      className="text-accent underline decoration-ink-subtle underline-offset-2 hover:decoration-current"
      target="_blank"
      rel="noreferrer noopener"
      {...props}
    />
  ),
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
      className="overflow-x-auto rounded-card border border-line bg-surface px-3.5 py-3"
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
    <div className="overflow-x-auto rounded-card border border-line">
      <table
        className="text-sm cells:border-t cells:border-line cells:px-3 cells:py-2 head-cells:border-t-0 head-cells:bg-surface head-cells:text-xs head-cells:font-medium head-cells:text-ink-muted"
        {...props}
      />
    </div>
  ),
  hr: ({ node: _, ...props }) => <hr className="border-line" {...props} />
};

export const Markdown = ({
  children,
  className
}: {
  children: string;
  className?: string;
}) => {
  return (
    <div className={cx("flex min-w-0 flex-col gap-3 wrap-anywhere", className)}>
      <ReactMarkdown remarkPlugins={[remarkGfm]} components={parts}>
        {children}
      </ReactMarkdown>
    </div>
  );
};
