# bigRAG Python SDK

Async Python client for the bigRAG API.

```bash
pip install bigrag
```

```python
import asyncio

from bigrag import BigRAG


async def main() -> None:
    async with BigRAG(api_key="bigrag_sk_...", base_url="http://localhost:4000") as client:
        doc = await client.documents.upload("docs", "/path/to/paper.pdf")
        result = await client.queries.query("docs", {"query": "What is RAG?"})
        print(doc["id"], result["total"])


asyncio.run(main())
```

The SDK is fully typed, ships `py.typed`, and uses CalVer releases like `2026.5.23`.

## Namespaces

- `client.collections` for collection CRUD, stats, and analytics.
- `client.documents` for uploads, upload sessions, batch operations, `reprocess` and `cancel`, chunks,
  elements, status polling, and `list_global` across every collection you can see.
- `client.queries` for single, multi-collection, and batch retrieval queries.
- `client.vectors` for raw vector `upsert`, `fetch`, `delete` by IDs, and `delete_by_filter`.
- `client.chat` for generated answers, question suggestions, and streaming. Chat is stateless: `stream`
  yields `user_message`, `sources`, `delta`..., `assistant_message`, then `done`, or an `error` event.
- `client.webhooks` for webhook management and delivery replay.
- `client.auth` for session login, setup, preferences, and identity.
- `client.admin` for users, API keys (optionally pinned to a collection or tenant), access logs, audit logs,
  runtime settings, the pgvector storage overview, embedding presets, and MCP server keys.
- Top-level status helpers (`get_overview_status`, `get_collections_status`, `get_usage_status`, `get_access_status`) for pollable admin UI aggregates.
- `client.connectors.s3` for S3-compatible bucket-prefix sources and sync jobs.
- `client.evaluations` for golden-set retrieval evaluations.

List methods accept `limit`, `offset`, `cursor`, and `include_total`; responses carry `total` (None unless
`include_total` is set) and `next_cursor`. `list_all` helpers walk every page.

## Authentication

API-key endpoints accept `api_key` or the `BIGRAG_API_KEY` environment variable.
Session-only admin endpoints can be used after calling `client.auth.login(...)` or
`client.auth.setup(...)`; the client keeps the session cookie in its underlying
`httpx.AsyncClient`. Signed-in changes must send an `Origin` header matching the server's address, so pass
your own client: `BigRAG(http_client=httpx.AsyncClient(headers={"Origin": base_url}), base_url=base_url)`.

A fresh server needs its first admin. Print the setup code on the server (`bigrag setup-code`) and call
`client.auth.setup({"setup_code": ..., "email": ..., "password": ..., "display_name": ...})`.

## Errors

Failed requests raise an `APIError` subclass for the status: `BadRequestError` (400),
`AuthenticationError` (401), `PermissionDeniedError` (403), `NotFoundError` (404), `ConflictError` (409),
`PayloadTooLargeError` (413), `UnprocessableEntityError` (422), `RateLimitError` (429), `BadGatewayError`
(502, an upstream provider failed), and `ServiceUnavailableError` (503). A full ingestion queue raises
`QueueFullError` (`code == "queue_full"`). Every error carries `status`, `code`, `retry_after` (seconds, from
`Retry-After`), and `errors`, the per-field messages of a 422 (also `UnprocessableEntityError.fields`).

```python
from bigrag import UnprocessableEntityError

try:
    await client.collections.create({"name": "Bad Name!"})
except UnprocessableEntityError as err:
    print(err.fields)
```

## Versioning

Published artifacts use CalVer in the form `YYYY.M.D`.
