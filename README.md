<div align="center">

# bigRAG

**Open-source, self-hostable RAG platform on Postgres.**

Upload documents, and bigRAG converts, chunks, embeds and indexes them, then retrieves through semantic, keyword
and hybrid search, behind one REST API, an admin UI and MCP.

[![CI](https://github.com/bigint/rag.computer/actions/workflows/ci.yml/badge.svg)](https://github.com/bigint/rag.computer/actions/workflows/ci.yml)
[![PyPI version](https://img.shields.io/pypi/v/bigrag?style=flat-square&logo=pypi&logoColor=white&label=PyPI)](https://pypi.org/project/bigrag/)
[![npm version](https://img.shields.io/npm/v/%40bigrag%2Fclient?style=flat-square&logo=npm&logoColor=white&label=npm)](https://www.npmjs.com/package/@bigrag/client)
[![Docker image](https://img.shields.io/docker/v/yoginth/bigrag?style=flat-square&logo=docker&logoColor=white&label=Docker&sort=semver)](https://hub.docker.com/r/yoginth/bigrag)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)

[Docs](https://rag.computer/docs) · [Quick start](#quick-start) · [Architecture](#architecture) · [SDKs](#sdks) · [MCP](#mcp) · [Development](#development)

</div>

## What it does

- **Ingestion**: PDF, DOCX, PPTX, XLSX, HTML, images and more through [docling-serve](https://github.com/docling-project/docling-serve); text, Markdown, CSV, TSV, JSON and XML read directly.
- **Postgres only**: vectors in [pgvector](https://github.com/pgvector/pgvector) (`halfvec`, HNSW), keyword search with Postgres full-text search, queues in tables. No Redis, no separate vector database.
- **Search**: semantic, keyword and hybrid (reciprocal rank fusion), metadata filters, Cohere reranking, multi-collection and batch queries.
- **Embedding providers**: OpenAI, OpenAI-compatible gateways, Cohere and Voyage, with reusable presets.
- **Chat**: grounded, streaming answers with citations from OpenAI or OpenAI-compatible models.
- **Connectors**: mirror S3 or R2 prefixes, on demand or on a schedule.
- **Webhooks**: HMAC-signed, retried deliveries with replay.
- **Evaluation**: recall@k, MRR and nDCG against a golden set.
- **Access control**: admin accounts with session cookies, scoped `bigrag_sk_…` API keys, keys pinned to one collection, audit and access logs.
- **Secrets sealed at rest**: provider keys, webhook secrets and connector credentials are sealed with AES-256-GCM.
- **Live UI**: the admin UI updates over a WebSocket as documents move through ingestion.
- **One binary**: the Go server serves the API, the admin UI, MCP and the background workers.

## Quick start

```bash
cp .env.example .env
sed -i.bak "s|^BIGRAG_SECRET_KEY=.*|BIGRAG_SECRET_KEY=$(openssl rand -hex 64)|; s|^BIGRAG_SECRETS_KEY=.*|BIGRAG_SECRETS_KEY=$(openssl rand -base64 32)|" .env
docker compose up -d
docker compose exec bigrag bigrag setup-code
```

This starts bigRAG, Postgres with pgvector and docling-serve. Open [localhost:4000](http://localhost:4000), enter the
setup code, create the first admin account and add an embedding provider. Keep `BIGRAG_SECRETS_KEY`: provider keys and
secrets sealed with it can't be read without it.

Then mint an API key under **API keys** and call the API:

```bash
export BASE=http://localhost:4000 BIGRAG_API_KEY=bigrag_sk_...

curl -X POST "$BASE/v1/collections" \
  -H "Authorization: Bearer $BIGRAG_API_KEY" -H "Content-Type: application/json" \
  -d '{"name": "docs", "embedding_provider": "openai", "embedding_model": "text-embedding-3-small", "embedding_api_key": "sk-..."}'

curl -X POST "$BASE/v1/collections/docs/documents" \
  -H "Authorization: Bearer $BIGRAG_API_KEY" -F "file=@paper.pdf"

curl -X POST "$BASE/v1/collections/docs/query" \
  -H "Authorization: Bearer $BIGRAG_API_KEY" -H "Content-Type: application/json" \
  -d '{"query": "What are the main findings?", "search_mode": "hybrid"}'
```

To ingest in a separate process, start the worker profile: `docker compose --profile worker up -d`.

The image is `yoginth/bigrag` for `linux/amd64` and `linux/arm64`. Deploying to Railway is described in
[`railway/`](railway/README.md).

## Architecture

```mermaid
graph TD
    UI([Admin UI]) -->|session cookie, /live| Server
    SDK([TypeScript / Python SDK, curl]) -->|bigrag_sk_ key| Server
    MCP([MCP client]) -->|/mcp or bigrag mcp| Server

    Server[bigrag serve<br/>Go: API, web app, MCP, workers]
    Worker[bigrag worker<br/>optional, more ingestion]

    Server --> Postgres[(Postgres 18 + pgvector<br/>records, chunks, queues)]
    Worker --> Postgres
    Server -->|convert| Docling[docling-serve]
    Worker -->|convert| Docling
    Server -->|embed, rerank, chat| Providers[OpenAI / compatible / Cohere / Voyage]
    Worker -->|embed| Providers
    Server -->|stage uploads| Staging[(Disk or S3)]
    Worker --> Staging
    Server -->|sync| Buckets[S3 / R2 connectors]
    Server -->|deliver| Hooks[Webhook receivers]
```

Each collection keeps its chunks in its own Postgres table with an HNSW index on `halfvec` embeddings and a GIN index
for full-text search. Documents are their own queue: workers claim them with `FOR UPDATE SKIP LOCKED` and are woken
by `LISTEN/NOTIFY`. One process at a time leads the periodic jobs (lease reaping, connector schedules, retention).

## Configuration

bigRAG reads its environment only. The full list, with the runtime settings you change in the UI, is in the
[configuration docs](https://rag.computer/docs/getting-started/configuration).

| Variable | Default | Meaning |
|---|---|---|
| `BIGRAG_URL` | required | The address bigRAG is reached at. Requests for other hosts are refused. |
| `BIGRAG_SECRET_KEY` | required | At least 32 bytes; derives the first-run setup code. |
| `BIGRAG_SECRETS_KEY` | required | Base64 of 32 random bytes; seals provider keys and secrets. |
| `BIGRAG_DATABASE_URL` | `postgres://bigrag:bigrag@localhost:5432/bigrag?sslmode=disable` | Postgres 18 with pgvector. |
| `PORT` | `4000` | HTTP port. |
| `BIGRAG_WEB_DIR` | unset | The built admin UI; unset serves the API only. The image sets it. |
| `BIGRAG_LOG` | `info` | Log level. |
| `BIGRAG_DOCLING_URL` | `http://localhost:5001` | docling-serve. |
| `BIGRAG_DOCLING_API_KEY` | unset | Sent to docling-serve as `X-Api-Key`. |
| `BIGRAG_UPLOAD_DIR` | `./data/uploads` | Where uploads wait for ingestion. |
| `BIGRAG_STORAGE_S3_*` | unset | Stage uploads in S3 or R2 instead: `BUCKET`, `ENDPOINT`, `REGION`, `PREFIX`, `ACCESS_KEY_ID`, `SECRET_ACCESS_KEY`, `FORCE_PATH_STYLE`. |
| `BIGRAG_EMBEDDING_API_KEY`, `BIGRAG_CHAT_API_KEY` | unset | Fallback provider keys. |
| `BIGRAG_WORKERS` | `4` | Documents one process ingests at once. |
| `BIGRAG_VERSION` | `dev` | The version shown in the UI. The image sets it. |

## SDKs

```bash
npm install @bigrag/client
pip install bigrag
```

```ts
import { BigRAG } from "@bigrag/client";

const client = new BigRAG({ baseUrl: "http://localhost:4000", apiKey: process.env.BIGRAG_API_KEY });
const results = await client.queries.query("docs", { query: "What are the main findings?" });
```

```python
import asyncio

from bigrag import BigRAG


async def main() -> None:
    async with BigRAG(base_url="http://localhost:4000", api_key="bigrag_sk_...") as client:
        results = await client.queries.query("docs", {"query": "What are the main findings?"})


asyncio.run(main())
```

See the [TypeScript](https://rag.computer/docs/sdks/typescript) and [Python](https://rag.computer/docs/sdks/python) docs.

## MCP

bigRAG serves MCP over streamable HTTP at `/mcp` with an API key as the bearer token. For clients that only speak
stdio, `bigrag mcp` proxies to a running server:

```json
{
  "mcpServers": {
    "bigrag": {
      "command": "bigrag",
      "args": ["mcp", "--url", "https://bigrag.example.com"],
      "env": { "BIGRAG_API_KEY": "bigrag_sk_..." }
    }
  }
}
```

Unscoped keys see 8 tools; keys pinned to a collection see 6. See the [MCP docs](https://rag.computer/docs/sdks/mcp).

## Development

```bash
bin/setup   # Go modules and the packages of web/, website/ and the TypeScript SDK
bin/dev     # Postgres and docling-serve in Docker, Go on :4001, the admin UI on http://localhost:3000
bin/ci      # everything CI runs
```

| Path | What |
|---|---|
| `server/` | The Go server, one binary: `bigrag` |
| `web/` | The admin UI: Vite, React, TanStack Router and Query, Tailwind |
| `website/` | The docs site: TanStack Start and Fumadocs, content in `website/content/docs` |
| `sdks/typescript/` | `@bigrag/client` |
| `sdks/python/` | `bigrag` |

See [CONTRIBUTING.md](CONTRIBUTING.md) and [STYLEGUIDE.md](STYLEGUIDE.md).

## Security

Report vulnerabilities as [SECURITY.md](SECURITY.md) describes.

## Sponsor

If bigRAG is useful to you, consider [sponsoring the project](https://github.com/sponsors/bigint).

## License

[MIT](LICENSE)
