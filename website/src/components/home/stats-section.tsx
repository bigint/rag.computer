const stats = [
  {
    value: "15+",
    label: "Document formats",
    sublabel: "PDF, DOCX, images, and more"
  },
  { value: "1", label: "Datastore", sublabel: "Postgres + pgvector" },
  {
    value: "12+",
    label: "Embedding models",
    sublabel: "OpenAI, Cohere, Voyage"
  },
  { value: "5 min", label: "To deploy", sublabel: "Docker Compose" }
];

export const StatsSection = () => (
  <section className="border-b">
    <dl className="mx-auto grid max-w-6xl sm:grid-cols-2 lg:grid-cols-4">
      {stats.map((stat) => (
        <div
          key={stat.label}
          className="flex flex-col items-center gap-1 px-6 py-14 text-center"
        >
          <dd className="order-first text-4xl font-semibold tracking-[-0.04em] md:text-5xl">
            {stat.value}
          </dd>
          <dt className="mt-1 text-sm font-medium">{stat.label}</dt>
          <dd className="text-xs text-fd-muted-foreground">{stat.sublabel}</dd>
        </div>
      ))}
    </dl>
  </section>
);
