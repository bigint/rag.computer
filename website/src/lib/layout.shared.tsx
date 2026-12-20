import type { BaseLayoutProps } from "fumadocs-ui/layouts/shared";
import { Heart } from "lucide-react";
import { Logo } from "@/components/icons";

export const repoUrl = "https://github.com/bigint/rag.computer";

export const siteUrl = "https://rag.computer";

export const baseOptions = (): BaseLayoutProps => ({
  nav: {
    title: (
      <>
        <Logo className="size-5" />
        <span className="font-medium">bigRAG</span>
      </>
    )
  },
  githubUrl: repoUrl,
  links: [
    {
      type: "icon",
      icon: <Heart />,
      label: "Sponsor",
      text: "Sponsor",
      url: "https://github.com/sponsors/bigint"
    }
  ]
});
