# @bigrag/client

TypeScript client for [bigRAG](https://github.com/bigint/rag.computer) — a self-hostable RAG platform.

Works in Node.js 18+, browsers, Deno, Bun, and edge runtimes.

## Installation

```bash
npm install @bigrag/client
```

Published releases use CalVer in the form `YYYY.M.D`.

## Quick Start

```typescript
import { BigRAG } from "@bigrag/client";

const client = new BigRAG({
  apiKey: "your-api-key",
  baseUrl: "http://localhost:4000",
});

// List collections
const { collections } = await client.collections.list();

// Upload a document
const doc = await client.documents.upload("my_collection", file);

// Query
const results = await client.queries.query("my_collection", {
  query: "What is RAG?",
  top_k: 5,
});

// Poll document processing status
let current = doc;
while (current.status === "pending" || current.status === "processing") {
  await new Promise((resolve) => setTimeout(resolve, 2000));
  current = await client.documents.get("my_collection", doc.id);
  console.log(current.progress.message || current.status);
}

// Walk every page; uses next_cursor when the server returns one
for await (const collection of client.collections.listAll()) {
  console.log(collection.name, collection.vector_index);
}
```

## Configuration

| Option | Default | Description |
| --- | --- | --- |
| `apiKey` | `BIGRAG_API_KEY` env var | API key (`bigrag_sk_...`) sent as a Bearer token |
| `baseUrl` | `http://localhost:4000` | bigRAG server URL |
| `timeout` | `120000` | Request timeout in milliseconds |
| `maxRetries` | `2` | Max retries on 5xx, 429, and network errors (honours `Retry-After`) |
| `fetch` | `globalThis.fetch` | Custom fetch implementation |
| `autoIdempotencyKey` | `true` | Send an `Idempotency-Key` on POST/PUT/PATCH/DELETE so retries are safe |

List methods accept `limit`, `offset`, `cursor`, and `include_total`. Responses carry `total` (null unless
`include_total` is set) and `next_cursor` (null on the last page).

## Namespaces

- `client.collections` for collection CRUD, stats, and analytics.
- `client.documents` for uploads, upload sessions, batch operations, reprocess and cancel, chunks,
  elements, status polling, and `listGlobal` across every collection you can see.
- `client.queries` for single, multi-collection, and batch retrieval queries.
- `client.chat` for generated answers, question suggestions, and streaming. Chat is stateless: the stream
  yields `user_message`, `sources`, `delta`..., `assistant_message`, then `done`, or an `error` event.
- `client.vectors` for raw vector `upsert`, `fetch`, `delete` by IDs, and `deleteByFilter`.
- `client.webhooks` for webhook management and delivery replay.
- `client.auth` for setup, login, identity, password, and preferences.
- `client.admin` for users, API keys (optionally pinned to a collection or tenant), access logs, audit logs,
  runtime settings, the pgvector storage overview, embedding presets, and MCP server keys.
- Top-level status helpers (`getOverviewStatus`, `getCollectionsStatus`, `getUsageStatus`, `getAccessStatus`) for pollable admin UI aggregates.
- `client.connectors.s3` for S3-compatible bucket-prefix sources and sync jobs.
- `client.evaluations` for golden-set retrieval evaluations.

## Error Handling

Failed requests throw an `APIError` subclass for the status: `BadRequestError` (400), `AuthenticationError`
(401), `PermissionDeniedError` (403), `NotFoundError` (404), `ConflictError` (409), `PayloadTooLargeError`
(413), `UnprocessableEntityError` (422), `RateLimitError` (429), `BadGatewayError` (502, an upstream provider
failed), and `ServiceUnavailableError` (503). A full ingestion queue throws `QueueFullError`, a
`ServiceUnavailableError` with `code === "queue_full"`. Every error carries `message`, `status`, `code`,
`retryAfter` (seconds, from `Retry-After`), and `errors`, the per-field messages of a 422.

```typescript
import { NotFoundError, QueueFullError, UnprocessableEntityError } from "@bigrag/client";

try {
  await client.collections.create({ name: "Bad Name!" });
} catch (err) {
  if (err instanceof UnprocessableEntityError) {
    console.log(err.fields);
  } else if (err instanceof QueueFullError) {
    console.log(`Try again in ${err.retryAfter}s`);
  } else if (err instanceof NotFoundError) {
    console.log("Not found");
  }
}
```

## Setup

A fresh server needs its first admin. Print the setup code on the server (`bigrag setup-code`) and pass it:

```typescript
await client.auth.setup({
  setup_code: "...",
  email: "admin@example.com",
  password: "a long password",
  display_name: "Admin",
});
```

Session calls (setup, login, minting API keys) use the server's cookie and must send an `Origin` header
matching the server's address, so they suit browsers on the same origin. Scripts should mint an API key in
the admin UI and pass it as `apiKey`.

## License

MIT
