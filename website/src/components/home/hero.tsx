import { ArrowRight } from "lucide-react";
import { GitHubIcon } from "@/components/icons";
import { repoUrl } from "@/lib/layout.shared";
import { DocLink } from "./doc-link";

export const Hero = () => (
  <section className="relative overflow-hidden border-b">
    <img
      alt=""
      aria-hidden="true"
      className="absolute inset-0 size-full object-cover object-center opacity-60 grayscale dark:opacity-30"
      fetchPriority="high"
      src="/home/bengaluru-hero.webp"
    />
    <div className="absolute inset-0 bg-linear-to-b from-fd-background via-fd-background/85 to-fd-background/20 md:bg-linear-to-r" />
    <div className="absolute inset-x-0 bottom-0 h-28 bg-linear-to-t from-fd-background to-transparent" />

    <div className="relative mx-auto max-w-6xl px-6 py-20 md:py-24 lg:py-28">
      <div className="flex max-w-2xl flex-col gap-5">
        <p className="font-mono text-xs text-fd-muted-foreground">
          Open source · Self-hosted · Postgres + pgvector
        </p>
        <h1 className="text-5xl font-semibold tracking-[-0.04em] text-balance md:text-6xl md:leading-[1.05]">
          Self-hosted RAG for your documents.
        </h1>
        <p className="max-w-[34em] text-lg leading-relaxed text-fd-muted-foreground text-pretty">
          Upload documents, parse them with Docling, via docling-serve, embed
          them with your provider, and run semantic, keyword and hybrid search
          on Postgres + pgvector, all through one API served by a single Go
          binary.
        </p>
        <div className="mt-1 flex flex-wrap gap-2.5">
          <DocLink
            page=""
            className="inline-flex h-[42px] items-center gap-2 rounded-md bg-fd-primary px-[18px] text-sm font-medium text-fd-primary-foreground hover:opacity-90"
          >
            Get started
            <ArrowRight className="size-4" aria-hidden="true" />
          </DocLink>
          <a
            href={repoUrl}
            className="inline-flex h-[42px] items-center gap-2 rounded-md border bg-fd-background px-[18px] text-sm font-medium hover:bg-fd-accent"
          >
            <GitHubIcon className="size-4" />
            Star on GitHub
          </a>
        </div>
      </div>
    </div>
  </section>
);
