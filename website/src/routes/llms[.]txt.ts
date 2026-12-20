import { createFileRoute } from "@tanstack/react-router";
import { llms } from "fumadocs-core/source";
import { siteUrl } from "@/lib/layout.shared";
import { source } from "@/lib/source";

const index = llms(source, { renderUrl: (item) => `${siteUrl}${item.url}` });

const header = `# bigRAG

> bigRAG is an open-source, self-hosted RAG platform. It ingests documents with Docling, embeds them with your provider, and serves semantic, keyword and hybrid search from Postgres and pgvector, all from a single Go binary.
`;

const body = () => index.index().replace(/^# .*\n/, header);

export const Route = createFileRoute("/llms.txt")({
  server: {
    handlers: {
      GET: () =>
        new Response(body(), {
          headers: { "Content-Type": "text/plain; charset=utf-8" }
        })
    }
  }
});
