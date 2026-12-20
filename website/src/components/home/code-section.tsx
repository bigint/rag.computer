import { BookOpen, Database, Terminal } from "lucide-react";

const codeExample = `import { BigRAG } from "@bigrag/client";

const client = new BigRAG({
  apiKey: "bigrag_sk_...",
  baseUrl: "http://localhost:4000",
});

const { results } = await client.queries.query("knowledge_base", {
  query: "What is the PTO policy?",
  top_k: 5,
});`;

const points = [
  { text: "TypeScript SDK with full type safety", Icon: Terminal },
  {
    text: "Postgres + pgvector stores vectors, chunk text, metadata and keyword indexes",
    Icon: Database
  },
  { text: "Full REST API reference in these docs", Icon: BookOpen }
];

export const CodeSection = () => (
  <section className="border-b bg-fd-card">
    <div className="mx-auto grid max-w-6xl items-center gap-12 px-6 py-20 md:py-24 lg:grid-cols-2 lg:gap-16">
      <div className="flex flex-col gap-4">
        <p className="font-mono text-xs text-fd-muted-foreground">
          Simple integration
        </p>
        <h2 className="text-3xl font-semibold tracking-[-0.03em] md:text-4xl">
          Upload, embed and search in minutes.
        </h2>
        <p className="leading-relaxed text-fd-muted-foreground md:text-lg">
          bigRAG handles the whole RAG pipeline. Upload any document format and
          it parses, chunks, embeds and indexes it in Postgres + pgvector for
          vector and full-text search. Use the TypeScript SDK or the REST API.
        </p>
        <ul className="mt-2 flex flex-col gap-3 text-sm text-fd-muted-foreground">
          {points.map(({ text, Icon }) => (
            <li key={text} className="flex items-center gap-3">
              <span className="grid size-8 shrink-0 place-items-center rounded-md border bg-fd-background">
                <Icon
                  className="size-4 text-fd-foreground"
                  aria-hidden="true"
                />
              </span>
              {text}
            </li>
          ))}
        </ul>
      </div>
      <div className="overflow-hidden rounded-[10px] border bg-fd-background">
        <div className="border-b px-4 py-2.5 font-mono text-xs text-fd-muted-foreground">
          app.ts
        </div>
        <pre className="overflow-x-auto p-5 font-mono text-[13px] leading-relaxed">
          <code>{codeExample}</code>
        </pre>
      </div>
    </div>
  </section>
);
