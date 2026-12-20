import { cx } from "@/lib/cx";
import { useCopy } from "@/lib/use-copy";
import { Icon } from "./icon";

export const CodeBlock = ({ code, label }: { code: string; label: string }) => {
  const { copied, copy } = useCopy(2000);
  return (
    <div className="overflow-hidden rounded-card border border-line">
      <div className="flex items-center justify-between border-b border-line bg-surface px-3 py-1.5 font-mono text-xs text-ink-muted">
        <span>{label}</span>
        <button
          type="button"
          className={cx(
            "inline-flex cursor-pointer items-center gap-1 rounded-sm border-0 bg-transparent px-1 py-0.5 font-sans text-xs font-medium hover:bg-raised icons:size-3.5",
            copied ? "text-ok" : "text-ink-muted hover:text-ink"
          )}
          onClick={() => copy(code)}
        >
          <Icon name={copied ? "copied" : "copy"} />
          <span>{copied ? "Copied" : "Copy"}</span>
        </button>
        <span role="status" className="sr-only">
          {copied ? "Copied" : ""}
        </span>
      </div>
      <pre className="overflow-x-auto bg-canvas p-3 leading-relaxed">
        <code>{code}</code>
      </pre>
    </div>
  );
};
