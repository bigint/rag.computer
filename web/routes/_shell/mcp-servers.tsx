import { createFileRoute } from "@tanstack/react-router";
import { McpServersView } from "@/views/shell/mcp-servers/view";

export const Route = createFileRoute("/_shell/mcp-servers")({
  staticData: { title: "MCP servers · bigRAG" },
  component: McpServersView
});
