import { createFileRoute } from "@tanstack/react-router";
import { siteUrl } from "@/lib/layout.shared";
import { source } from "@/lib/source";

const sitemap = () => {
  const urls = ["/", ...source.getPages().map((page) => page.url)]
    .map((url) => `  <url><loc>${siteUrl}${url}</loc></url>`)
    .join("\n");
  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls}
</urlset>
`;
};

export const Route = createFileRoute("/sitemap.xml")({
  server: {
    handlers: {
      GET: () =>
        new Response(sitemap(), {
          headers: { "Content-Type": "application/xml; charset=utf-8" }
        })
    }
  }
});
