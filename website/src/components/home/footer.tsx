import { repoUrl } from "@/lib/layout.shared";

const links = [
  { text: "Docs", href: "/docs" },
  { text: "GitHub", href: repoUrl },
  { text: "X", href: "https://x.com/yoginth" },
  { text: "Support", href: "mailto:yoginth@hey.com" }
];

export const Footer = () => (
  <footer className="border-t">
    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-6 py-6 text-[13px] text-fd-muted-foreground">
      <span>
        bigRAG · Built by{" "}
        <a href="https://x.com/yoginth" className="hover:text-fd-foreground">
          Yoginth
        </a>
      </span>
      <nav className="flex gap-5" aria-label="Footer">
        {links.map((link) => (
          <a
            key={link.text}
            href={link.href}
            className="hover:text-fd-foreground"
          >
            {link.text}
          </a>
        ))}
      </nav>
    </div>
  </footer>
);
