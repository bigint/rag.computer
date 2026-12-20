import { createFileRoute } from "@tanstack/react-router";
import { HomeLayout } from "fumadocs-ui/layouts/home";
import { CodeSection } from "@/components/home/code-section";
import { CtaSection } from "@/components/home/cta-section";
import { FeaturesSection } from "@/components/home/features-section";
import { Footer } from "@/components/home/footer";
import { Hero } from "@/components/home/hero";
import { StatsSection } from "@/components/home/stats-section";
import { jsonLd } from "@/lib/json-ld";
import { baseOptions, siteUrl } from "@/lib/layout.shared";

const Home = () => (
  <HomeLayout
    {...baseOptions()}
    links={[
      ...(baseOptions().links ?? []),
      { text: "Docs", url: "/docs", active: "nested-url" }
    ]}
  >
    <main className="w-full">
      <Hero />
      <FeaturesSection />
      <CodeSection />
      <StatsSection />
      <CtaSection />
    </main>
    <Footer />
  </HomeLayout>
);

const title = "bigRAG · Self-hosted RAG for your documents";

const description =
  "bigRAG is an open-source, self-hosted RAG platform: Docling ingestion, your embedding provider, and semantic, keyword and hybrid search on Postgres + pgvector, from a single Go binary.";

export const Route = createFileRoute("/")({
  component: Home,
  head: () => ({
    meta: [
      { title },
      { name: "description", content: description },
      { property: "og:title", content: title },
      { property: "og:description", content: description },
      { property: "og:url", content: `${siteUrl}/` }
    ],
    links: [{ rel: "canonical", href: `${siteUrl}/` }],
    scripts: [
      jsonLd({
        "@graph": [
          { "@type": "WebSite", name: "bigRAG", url: `${siteUrl}/` },
          {
            "@type": "SoftwareApplication",
            name: "bigRAG",
            description,
            url: `${siteUrl}/`,
            applicationCategory: "DeveloperApplication",
            operatingSystem: "Linux",
            license: "https://opensource.org/licenses/MIT",
            offers: { "@type": "Offer", price: "0", priceCurrency: "USD" }
          }
        ]
      })
    ]
  })
});
