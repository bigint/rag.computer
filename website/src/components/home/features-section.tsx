import {
  Database,
  FileSearch,
  FileText,
  Layers,
  Search,
  Webhook
} from "lucide-react";
import { DocLink } from "./doc-link";

const features = [
  {
    title: "Any document format",
    description:
      "PDF, DOCX, PPTX, HTML, Markdown, images with OCR, and more, parsed by Docling, via docling-serve.",
    page: "concepts/documents",
    Icon: FileText
  },
  {
    title: "Any embedding model",
    description:
      "OpenAI, Cohere, Voyage, and OpenAI-compatible models with per-collection configuration. Mix providers across collections.",
    page: "concepts/embeddings",
    Icon: Layers
  },
  {
    title: "Postgres + pgvector search",
    description:
      "Semantic, keyword and hybrid search from the same chunk table, with Reciprocal Rank Fusion for mixed queries.",
    page: "concepts/search",
    Icon: Search
  },
  {
    title: "Collection isolation",
    description:
      "Every chunk belongs to one collection, so vector writes, keyword indexes, exports and deletes stay scoped.",
    page: "concepts/collections",
    Icon: Database
  },
  {
    title: "Webhooks",
    description:
      "HMAC-signed webhook payloads with automatic retries for collection and connector events.",
    page: "concepts/webhooks",
    Icon: Webhook
  },
  {
    title: "TypeScript SDK",
    description:
      "Zero-dependency client for Node.js, browsers, Deno and Bun, with full type safety and automatic retries.",
    page: "sdks/typescript",
    Icon: FileSearch
  }
];

export const FeaturesSection = () => (
  <section className="border-b">
    <div className="mx-auto max-w-6xl px-6 py-20 md:py-24">
      <div className="mb-12 flex flex-col gap-3">
        <p className="font-mono text-xs text-fd-muted-foreground">Features</p>
        <h2 className="text-3xl font-semibold tracking-[-0.03em] md:text-4xl">
          Everything you need for RAG.
        </h2>
      </div>
      <div className="grid gap-x-10 gap-y-12 sm:grid-cols-2 lg:grid-cols-3">
        {features.map(({ title, description, page, Icon }) => (
          <DocLink
            key={title}
            page={page}
            className="group flex flex-col gap-2.5 border-t pt-5.5"
          >
            <Icon
              className="size-5 text-fd-muted-foreground group-hover:text-fd-foreground"
              aria-hidden="true"
            />
            <h3 className="text-[17px] font-semibold underline-offset-4 group-hover:underline">
              {title}
            </h3>
            <p className="text-sm leading-relaxed text-fd-muted-foreground">
              {description}
            </p>
          </DocLink>
        ))}
      </div>
    </div>
  </section>
);
