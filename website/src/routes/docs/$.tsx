import { createFileRoute, notFound } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import {
  DocsBody,
  DocsDescription,
  DocsPage,
  DocsTitle,
  EditOnGitHub
} from "fumadocs-ui/layouts/docs/page";
import { Suspense, use } from "react";
import { useMDXComponents } from "@/components/mdx";
import { jsonLd } from "@/lib/json-ld";
import { repoUrl, siteUrl } from "@/lib/layout.shared";
import { docsClient, ogImagePath, source } from "@/lib/source";

const loadPage = createServerFn({ method: "GET" })
  .validator((slugs: string[]) => slugs)
  .handler(async ({ data: slugs }) => {
    const page = source.getPage(slugs);
    if (!page) throw notFound();

    return {
      path: page.path,
      url: page.url,
      title: page.data.title,
      description: page.data.description
    };
  });

type PageData = Awaited<ReturnType<typeof loadPage>>;

const Content = ({ path, title, description }: PageData) => {
  const page = docsClient.getPage(path);
  if (!page) throw new Error(`unknown page: ${path}`);

  const { toc } = use(page.load());
  const MDX = page.body;

  return (
    <DocsPage toc={toc}>
      <DocsTitle>{title}</DocsTitle>
      <DocsDescription>{description}</DocsDescription>
      <DocsBody>
        <MDX components={useMDXComponents()} />
      </DocsBody>
      <EditOnGitHub
        href={`${repoUrl}/blob/main/website/content/docs/${path}`}
      />
    </DocsPage>
  );
};

const Page = () => {
  const data = Route.useLoaderData();

  return (
    <Suspense>
      <Content {...data} />
    </Suspense>
  );
};

export const Route = createFileRoute("/docs/$")({
  component: Page,
  loader: async ({ params }) => {
    const slugs = params._splat ? params._splat.split("/") : [];
    const data = await loadPage({ data: slugs });
    await docsClient.getPage(data.path)?.preload();
    return data;
  },
  head: ({ loaderData }) => {
    if (!loaderData) return {};
    const url = `${siteUrl}${loaderData.url}`;
    const title = `${loaderData.title} · bigRAG Docs`;
    const description = loaderData.description ?? "";
    const image = `${siteUrl}${ogImagePath(loaderData.url)}`;
    const crumbs = [
      { name: "bigRAG", item: `${siteUrl}/` },
      { name: "Docs", item: `${siteUrl}/docs` },
      ...(loaderData.url === "/docs"
        ? []
        : [{ name: loaderData.title, item: url }])
    ];
    return {
      meta: [
        { title },
        { name: "description", content: description },
        { property: "og:title", content: title },
        { property: "og:description", content: description },
        { property: "og:url", content: url },
        { property: "og:image", content: image },
        { name: "twitter:image", content: image }
      ],
      links: [{ rel: "canonical", href: url }],
      scripts: [
        jsonLd({
          "@type": "BreadcrumbList",
          itemListElement: crumbs.map((c, i) => ({
            "@type": "ListItem",
            position: i + 1,
            ...c
          }))
        })
      ]
    };
  }
});
