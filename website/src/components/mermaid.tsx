export const Mermaid = ({ svg }: { svg: string }) => (
  <div
    className="diagram"
    // biome-ignore lint/security/noDangerouslySetInnerHtml: SVG drawn at build time from our own MDX
    dangerouslySetInnerHTML={{ __html: svg }}
  />
);
