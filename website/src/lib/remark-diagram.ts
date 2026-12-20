import { renderMermaidSVG } from "beautiful-mermaid";

const fontImport = /@import url\([^)]*\);/g;

const drawDiagram = (chart: string): string =>
  renderMermaidSVG(chart, {
    bg: "var(--color-fd-background)",
    fg: "var(--color-fd-foreground)",
    font: "Inter",
    padding: 16,
    transparent: true
  }).replace(fontImport, "");

type Node = {
  type: string;
  lang?: string | null;
  value?: string;
  children?: Node[];
  [key: string]: unknown;
};

export const remarkDiagram = () => (tree: Node) => {
  const walk = (node: Node) => {
    node.children?.forEach((child, i, siblings) => {
      if (child.type === "code" && child.lang === "mermaid") {
        siblings[i] = {
          type: "mdxJsxFlowElement",
          name: "Mermaid",
          attributes: [
            {
              type: "mdxJsxAttribute",
              name: "svg",
              value: drawDiagram(child.value ?? "")
            }
          ],
          children: []
        };
      } else {
        walk(child);
      }
    });
  };
  walk(tree);
};
