export type Client = "cursor" | "claude-desktop" | "claude-code" | "terminal";

export const clientNames: Record<Client, string> = {
  cursor: "Cursor",
  "claude-desktop": "Claude Desktop",
  "claude-code": "Claude Code",
  terminal: "Terminal"
};

const quote = (text: string): string => `'${text.replace(/'/g, "'\\''")}'`;

export const snippetFor = (
  client: Client,
  name: string,
  origin: string,
  key: string
): { label: string; code: string; note: string } => {
  const remote = `${origin}/mcp`;
  switch (client) {
    case "cursor":
      return {
        label: ".cursor/mcp.json",
        note: "Streamable HTTP to this bigRAG's /mcp endpoint, with the key as a Bearer token. Most remote MCP clients take the same shape.",
        code: JSON.stringify(
          {
            mcpServers: {
              [name]: {
                url: remote,
                headers: { Authorization: `Bearer ${key}` }
              }
            }
          },
          null,
          2
        )
      };
    case "claude-desktop":
      return {
        label: "claude_desktop_config.json",
        note: "Runs the bigrag binary over stdio; it calls this bigRAG's API with the key.",
        code: JSON.stringify(
          {
            mcpServers: {
              [name]: {
                command: "bigrag",
                args: ["mcp"],
                env: { BIGRAG_URL: origin, BIGRAG_API_KEY: key }
              }
            }
          },
          null,
          2
        )
      };
    case "claude-code":
      return {
        label: "Shell",
        note: "Adds the server to Claude Code over HTTP.",
        code: `claude mcp add --transport http ${name} ${remote} \\\n  --header ${quote(`Authorization: Bearer ${key}`)}`
      };
    case "terminal":
      return {
        label: "Shell",
        note: "Serves the tools on stdio, for any client that starts a command.",
        code: `bigrag mcp --url ${quote(origin)} --api-key ${quote(key)}`
      };
  }
};

export const unscopedTools = [
  ["list_collections", "Find the collections this key can read."],
  ["get_collection", "One collection's embedding and chunking settings."],
  [
    "get_collection_stats",
    "Document, chunk and token counts for a collection."
  ],
  [
    "query",
    "The best-matching chunks from a collection: semantic, keyword or hybrid."
  ],
  [
    "multi_collection_query",
    "Search several collections at once when the right one is unknown."
  ],
  ["list_documents", "Page through a collection's documents."],
  ["get_document", "One document's details and metadata."],
  ["get_document_chunks", "Every chunk of a document, in order."]
] as const;

export const scopedTools = [
  ["get_collection", "The pinned collection's settings."],
  ["get_collection_stats", "The pinned collection's counts."],
  ["query", "The best-matching chunks, with the collection already chosen."],
  ["list_documents", "The pinned collection's documents."],
  ["get_document", "One document's details and metadata."],
  ["get_document_chunks", "Every chunk of a document, in order."]
] as const;
