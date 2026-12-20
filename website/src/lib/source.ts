import { loader } from "fumadocs-core/source";
import { defineDocs } from "fumadocs-mdx/macro";

const docs = defineDocs({ dir: "content/docs" });

export const docsClient = docs.client();

export const source = loader({
  source: docs.toFumadocsSource(),
  baseUrl: "/docs"
});

type Node = ReturnType<typeof source.getPageTree>["children"][number];

const holds = (node: Node, url: string): boolean => {
  if (node.type === "page") return node.url === url;
  if (node.type === "folder")
    return node.index?.url === url || node.children.some((n) => holds(n, url));
  return false;
};

const nameOf = (node: Node) =>
  typeof node.name === "string" ? node.name : undefined;

export const sectionOf = (url: string) => {
  for (const node of source.getPageTree().children) {
    if (node.type === "folder" && holds(node, url)) return nameOf(node);
  }
};

export const ogImagePath = (url: string) =>
  `/og${url === "/docs" ? "/docs/index" : url}.png`;
