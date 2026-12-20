import { ArrowRight } from "lucide-react";
import { DocLink } from "./doc-link";

const commands = [
  "git clone https://github.com/bigint/rag.computer",
  "cd rag.computer",
  "docker compose up -d"
];

export const CtaSection = () => (
  <section>
    <div className="mx-auto flex max-w-3xl flex-col items-center gap-5 px-6 py-20 text-center md:py-24">
      <h2 className="text-3xl font-semibold tracking-[-0.03em] text-balance md:text-4xl">
        Deploy bigRAG on Postgres + pgvector.
      </h2>
      <p className="max-w-lg leading-relaxed text-fd-muted-foreground md:text-lg">
        Run a single Go binary next to Postgres and docling-serve. Vectors,
        chunk text and keyword search all live in Postgres.
      </p>
      <pre className="mt-2 w-full max-w-md rounded-[10px] border bg-fd-card px-5 py-4 text-left font-mono text-[13px] leading-relaxed">
        <code>
          {commands.map((command) => (
            <span key={command} className="block">
              <span className="text-fd-muted-foreground" aria-hidden="true">
                ${" "}
              </span>
              {command}
            </span>
          ))}
        </code>
      </pre>
      <div className="mt-1 flex flex-wrap justify-center gap-2.5">
        <DocLink
          page="deployment/docker"
          className="inline-flex h-[42px] items-center gap-2 rounded-md bg-fd-primary px-[18px] text-sm font-medium text-fd-primary-foreground hover:opacity-90"
        >
          Deployment guide
          <ArrowRight className="size-4" aria-hidden="true" />
        </DocLink>
        <DocLink
          page="getting-started/quickstart"
          className="inline-flex h-[42px] items-center rounded-md border px-[18px] text-sm font-medium hover:bg-fd-accent"
        >
          Quickstart
        </DocLink>
      </div>
    </div>
  </section>
);
