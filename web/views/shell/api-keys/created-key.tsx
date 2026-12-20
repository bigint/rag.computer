import { useState } from "react";
import { OneTimeSecret } from "@/components/api-keys/one-time-secret";
import { CodeBlock } from "@/components/code-block";
import { Segmented, segment } from "@/components/ui/segmented";
import type { CreatedAPIKey } from "@/lib/api/types";

type Snippet = "curl" | "typescript";

const canList = (key: CreatedAPIKey): boolean =>
  key.scopes.some((scope) =>
    ["*:*", "collection:*", "collection:read"].includes(scope)
  );

const target = (key: CreatedAPIKey): string | null =>
  key.collection ?? (canList(key) ? null : "your_collection");

const curlFor = (origin: string, key: CreatedAPIKey): string => {
  const auth = `  -H "Authorization: Bearer ${key.key}"`;
  const name = target(key);
  if (!name) {
    return `curl ${origin}/v1/collections \\\n${auth}`;
  }
  return [
    `curl ${origin}/v1/collections/${name}/query \\`,
    `${auth} \\`,
    `  -H "Content-Type: application/json" \\`,
    `  -d '{"query": "What does this collection cover?", "top_k": 5}'`
  ].join("\n");
};

const typescriptFor = (origin: string, key: CreatedAPIKey): string => {
  const name = target(key);
  const call = name
    ? `const { results } = await client.queries.query(${JSON.stringify(name)}, {\n  query: "What does this collection cover?",\n  top_k: 5\n});`
    : "const { collections } = await client.collections.list();";
  return [
    'import { BigRAG } from "@bigrag/client";',
    "",
    "const client = new BigRAG({",
    `  apiKey: ${JSON.stringify(key.key)},`,
    `  baseUrl: ${JSON.stringify(origin)}`,
    "});",
    "",
    call
  ].join("\n");
};

export const CreatedKey = ({
  created,
  rotated,
  onDone
}: {
  created: CreatedAPIKey;
  rotated: boolean;
  onDone: () => void;
}) => {
  const [snippet, setSnippet] = useState<Snippet>("curl");
  const origin = window.location.origin;
  return (
    <OneTimeSecret
      title={
        rotated
          ? `New secret for ${created.name}. The old one stopped working.`
          : `${created.name} is ready.`
      }
      secret={created.key}
      label="Copy key"
      onDone={onDone}
    >
      <div className="mt-2 flex flex-col gap-2">
        <Segmented aria-label="Example" role="group" className="self-start">
          <button
            type="button"
            className={segment}
            aria-pressed={snippet === "curl"}
            onClick={() => setSnippet("curl")}
          >
            curl
          </button>
          <button
            type="button"
            className={segment}
            aria-pressed={snippet === "typescript"}
            onClick={() => setSnippet("typescript")}
          >
            TypeScript SDK
          </button>
        </Segmented>
        {snippet === "curl" ? (
          <CodeBlock label="Shell" code={curlFor(origin, created)} />
        ) : (
          <CodeBlock label="TypeScript" code={typescriptFor(origin, created)} />
        )}
      </div>
    </OneTimeSecret>
  );
};
