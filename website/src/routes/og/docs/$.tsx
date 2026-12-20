import { createFileRoute } from "@tanstack/react-router";
import { render } from "takumi-js";
import { OgCard } from "@/components/og-card";
import { sectionOf, source } from "@/lib/source";

export const Route = createFileRoute("/og/docs/$")({
  server: {
    handlers: {
      GET: async ({ params }) => {
        const path = params._splat?.replace(/\.png$/, "") ?? "";
        const slugs = path === "index" ? [] : path.split("/");
        const page = params._splat?.endsWith(".png")
          ? source.getPage(slugs)
          : undefined;
        if (!page) return new Response("Not found", { status: 404 });

        const png = await render(
          <OgCard
            title={page.data.title}
            description={page.data.description ?? ""}
            section={sectionOf(page.url)}
          />,
          { width: 1200, height: 630, format: "png", emoji: false }
        );
        return new Response(png, {
          headers: {
            "Content-Type": "image/png",
            "Cache-Control": "public, max-age=86400"
          }
        });
      }
    }
  }
});
