# bigRAG on Meridian's stack: Go server, Meridian UI, no Turbopuffer

Date: 2026-12-15. Branch: `go-rewrite`.

## Intent

Make rag.computer (bigRAG) look and be built like Meridian (`github.com/bigint/meridian`, reference
checkout at `/private/tmp/claude-501/s/318023145698/scratchpad/ref/meridian`):

- The backend becomes one Go binary written the way Meridian's `server/` is written: stdlib
  `net/http` + `pgx/v5`, raw SQL, embedded forward-only migrations, `log/slog`, argon2id,
  AES-GCM vault, `tasks` groups, Postgres-backed queues, a WebSocket `/live` hub, and a
  `types` subcommand that generates the web app's TypeScript types.
- The admin UI is rebuilt to look exactly like Meridian's web app: same stack (Vite, React 19,
  TanStack Router + Query, Tailwind v4, zustand, sonner, lucide), same tokens (`styles/app.css`),
  same primitives, same shell (240px sidebar, 48px topbar with crumbs), same density and tone.
- The docs site moves to Meridian's docs stack (TanStack Start + Fumadocs, prerendered).
- Turbopuffer is removed. Vectors, chunk text and keyword search live in Postgres (pgvector +
  full-text search). Redis and dramatiq are removed too: Postgres is the only datastore.
- The codebase is Go and TypeScript. The only non-Go/TS pieces are third-party container images
  (Postgres+pgvector, docling-serve) and the published Python SDK, which stays as a client library.

## Goals

- Feature parity with the Python API's public surface (every `/v1` route in the inventory at
  `/private/tmp/claude-501/s/318023145698/scratchpad/ref/reports/api-inventory.md`), except the
  deliberate removals listed below.
- Same `/v1` paths and JSON field names, so `@bigrag/client` and the Python SDK keep working with
  small updates (error shape, setup code).
- `docker compose up` gives a working instance: bigrag + Postgres(pgvector) + docling-serve.
- `bin/setup`, `bin/dev`, `bin/ci` exactly in Meridian's style; CI is literally `bin/ci`.

## Non-goals

- No migration of data from the Python deployment. The schema is new (one `0001_init.sql`);
  chunks lived in Turbopuffer and must be re-ingested anyway. Docs say so.
- No new product features beyond what replacing the stack needs.

## Anti-goals

- A UI that "resembles" Meridian but uses a different palette, font, radius or component set.
- Python or Redis anywhere in the runtime path.
- A god-package: keep Meridian's one-thing-per-file, package-per-domain shape.

## Deliberate removals and changes

| Old | New |
|---|---|
| Turbopuffer namespaces | One Postgres table per collection, `chunks_<collection uuid hex>` (see Vectors) |
| Redis job queue, dramatiq | Tables are their own queues, claimed with `FOR UPDATE SKIP LOCKED`, woken by `LISTEN/NOTIFY` |
| Redis caches (principal, collection, query result, query embedding) | No principal/collection cache (Postgres per request, like Meridian); query-embedding cache is an in-process LRU with TTL; query-result cache is dropped (`skip_cache` accepted and ignored) |
| Redis AIMD embedding limiter | Same AIMD logic, in-process per provider-key digest |
| Redis idempotency middleware | `idempotency_keys` table, same semantics (24h replay, 409 on body mismatch / in flight) |
| Redis event bus + progress keys | `documents.progress` JSONB column + `/live` topics |
| Fernet `BIGRAG_MASTER_KEY` | Meridian vault: AES-256-GCM, `BIGRAG_SECRETS_KEY` (base64 of 32 bytes), AAD binding per row |
| HMAC-peppered API key hash | SHA-256 digest (keys are 256-bit random), like Meridian's agent tokens |
| Public `POST /v1/auth/setup` | Meridian first-run: a setup code derived from `BIGRAG_SECRET_KEY` (HKDF), printed at startup and by `bigrag setup-code`, required in the setup body as `setup_code` |
| `bigrag.toml` + pydantic settings | Env only (`config.FromEnv`, Meridian style) + UI-editable runtime settings in `instance_settings` |
| `vector_store` settings group, onboarding Turbopuffer step, `/v1/admin/vector-storage/overview` provider "turbopuffer" | Group removed; overview kept with `provider: "postgres"` (pgvector version, table sizes) |
| Docling in-process + pypdfium2 | docling-serve sidecar over HTTP; plain-text formats read natively in Go |
| `maintenance_locks` (never written) | Removed |
| `bigrag-mcp` Python CLI, FastMCP `/mcp` | Go: `/mcp` streamable HTTP in the server, `bigrag mcp` stdio subcommand |
| `bigrag-reencrypt` | `bigrag rotate-secrets` only if cheap; otherwise dropped (fresh schema) |
| Error body `{detail}` | Meridian shape: `{"error": "Sentence.", "code"?: "..."}`; validation 422 `{"error": "...", "errors": {"field": ["msg"]}}`. SDKs read `error`, then `detail`. |
| App on nginx :3000, API :4000 | One binary serves the API and the built web app on `PORT` (default 4000). Dev: Vite :3000 proxies `/v1`, `/health`, `/up`, `/live`, `/mcp` to Go :4001 |

Behaviour fixed on purpose: chunk rows carry the document's metadata merged with chunk fields, so
query `filters` and tenant filters on document metadata now work (they silently matched nothing
before).

## Repository layout (target)

```
go.mod                 module github.com/bigint/rag.computer, go 1.27.5
server/                package main → binary `bigrag`
  main.go commands.go serve.go middleware.go scheduler.go leader.go worker.go
  config/ httpapi/ form/ listen/ web/ store/ migrations/ model/ tasks/ hub/ live/
  auth/ vault/ audit/ accesslog/ idempotency/ settings/ urlsafe/ storage/
  api/                 HTTP handlers, one file per area (collections.go, documents.go, …)
  embed/               providers (openai, openai_compatible, cohere, voyage), cache, limiter, presets
  vectors/             per-collection chunk tables: create/drop/truncate, insert, search, delete
  search/              query pipeline: modes, filter DSL → SQL, hybrid RRF, rerank, evaluation
  convert/             docling-serve client + native text formats + elements
  chunk/               paragraph and recursive splitters
  ingest/              document worker: claim → convert → chunk → embed → insert → finalize; enrichment
  chat/                prompt building, provider streaming, SSE writer, question suggestions
  connectors/          registry + s3/ (sources, sync, scheduler)
  webhooks/            events, signing, outbox worker
  mcp/                 MCP tools over the same services; stdio proxy subcommand
web/                   admin UI (was app/), Meridian's web app shape
website/               docs site, TanStack Start + Fumadocs (Meridian's docs shape), content in website/content/docs
sdks/typescript sdks/python
bin/setup bin/dev bin/ci
Dockerfile .dockerignore docker-compose.yml railway/
```

`api/`, `app/`, `dev.sh`, `bigrag.toml`, `scripts/strip-next-env-comments.mjs`, `tests/load` (Python)
are deleted once the replacements build.

## Backend conventions (copy Meridian; deviations noted)

Read the Meridian survey at `/private/tmp/claude-501/s/318023145698/scratchpad/ref/reports/meridian-server.md`
and the real code under `ref/meridian/server/`. Copy its plumbing (httpapi, form, listen, store,
migrate, tasks, vault, auth password/session code, hub/live, web file server, types generator)
nearly verbatim, renamed for bigRAG.

Deviation: **no comments of any kind** in `server/` (repo rule in AGENTS.md: no `//` or `/* */`,
no doc comments, no SQL `--`/`COMMENT ON` in migrations). Tool pragmas (`//go:embed`,
`//go:build`, `//nolint:…`) are allowed. Names carry the meaning instead.

- Handlers: `func (s *AppState) handleXxx(w, r) error`; order authorize → decode → validate →
  `Store.Write` tx → SQL → `audit.Record` in the tx → commit → `Live.Changed` → respond.
  No global write lock (bigRAG has hot write paths): `Store.Write` is a plain transaction.
- Raw SQL with pgx; `pgx.CollectRows`; `errors.Is(err, pgx.ErrNoRows)` → `httpapi.ErrNotFound("collection")`.
- IDs `uuid DEFAULT uuidv7()` (Postgres 18). Times bound from Go as `store.Now()`.
- JSON via `encoding/json/v2`, snake_case tags, empty lists non-nil.
- Errors people read are full sentences ("No such collection.").
- Logging: `slog`, lowercase verb phrases, `"error", err.Error()`.
- Config: `config.FromEnv()`; exit 78 on bad config. Env vars:

| Var | Default | Meaning |
|---|---|---|
| `BIGRAG_URL` | required | Public origin; Host check, Origin CSRF check, `Secure` cookies when https |
| `BIGRAG_SECRET_KEY` | required, ≥32 bytes | Derives the setup code |
| `BIGRAG_SECRETS_KEY` | required, base64 32 bytes | Vault key (provider keys, webhook secrets, S3 creds, embedding cache) |
| `BIGRAG_DATABASE_URL` | `postgres://bigrag:bigrag@localhost:5432/bigrag?sslmode=disable` | Postgres 18 with pgvector |
| `PORT` | 4000 | |
| `BIGRAG_WEB_DIR` | unset | Built web app; unset → API only |
| `BIGRAG_LOG` | info | |
| `BIGRAG_DOCLING_URL` | `http://localhost:5001` | docling-serve |
| `BIGRAG_DOCLING_API_KEY` | unset | sent as `X-Api-Key` |
| `BIGRAG_UPLOAD_DIR` | `./data/uploads` | Local staging |
| `BIGRAG_STORAGE_*` | unset | Optional S3 staging (bucket, endpoint, region, prefix, keys, path style) |
| `BIGRAG_EMBEDDING_API_KEY`, `BIGRAG_CHAT_API_KEY` | unset | Bootstrap provider keys |
| `BIGRAG_WORKERS` | 4 | Ingestion worker goroutines per process |
| `BIGRAG_VERSION` | dev | |

Subcommands: `serve` (default: HTTP + workers + leader jobs), `worker` (workers + leader jobs, no
HTTP), `setup-code`, `reset-password <email>`, `types`, `healthcheck`, `mcp` (stdio proxy:
`--url`, `--api-key`, defaults `BIGRAG_URL`/`BIGRAG_API_KEY`).

### HTTP surface

- `/v1/...` exactly as the inventory lists, same paths, methods, field names, status codes, minus
  removals. `/health`, `/health/ready` (checks postgres, pgvector, docling, embedding; `vector_store`
  flag kept and means pgvector; `redis` flag removed), `/up`.
- `/live` WebSocket (Meridian protocol: `confirm`, `refresh`, client `renew` every 10s). Topics:
  `collections`, `collection:<id>`, `document:<id>`, `settings`, `webhooks`, `connectors`.
- `/mcp` MCP streamable HTTP (Bearer API key).
- Everything else: the SPA from `BIGRAG_WEB_DIR` (Meridian `web.Files`), CSP strict.
- Auth: session cookie `bigrag_session` (UI) or `Authorization: Bearer bigrag_sk_…` (SDKs). Cookie
  mutating requests must carry `Origin` equal to `BIGRAG_URL` or a runtime `cors_origins` entry.
  Scopes, collection pin and tenant rules exactly as the inventory §5 describes.
- CORS: runtime setting `cors_origins`, credentials only for explicit origins.
- Pagination: `limit`, `offset`, `cursor` (base64url JSON `{created_at,id}`), `include_total`;
  responses `{<items>, total, next_cursor}`.

### Data model

One migration `server/migrations/0001_init.sql` with every table from the inventory §2, adapted:
uuidv7 ids, `TEXT CHECK` enums, `BYTEA` vault-sealed secrets (`*_sealed`), digests for tokens,
FK indexes, no comments. Dropped: `maintenance_locks`. Added: `idempotency_keys`,
`schema_migrations` (runner), `documents.progress JSONB`, `documents.attempts`,
`documents.run_after`, `documents.lease_until` (queue columns), `settings_secrets_check` row for the
vault key check, `changes`-free (live uses explicit `Live.Changed`).

### Vectors (pgvector)

- `CREATE EXTENSION IF NOT EXISTS vector` in the migration.
- Per collection, created in the collection-create transaction:

```sql
CREATE TABLE chunks_<hex> (
  id TEXT PRIMARY KEY,                -- public id: "<document_id>_<i>" or caller-supplied
  document_id UUID REFERENCES documents(id) ON DELETE CASCADE,
  chunk_index INTEGER NOT NULL DEFAULT 0,
  text TEXT NOT NULL DEFAULT '',
  metadata JSONB NOT NULL DEFAULT '{}',
  embedding halfvec(<dim>) NOT NULL,
  tsv tsvector GENERATED ALWAYS AS (to_tsvector('simple', text)) STORED
);
CREATE INDEX ON chunks_<hex> USING hnsw (embedding halfvec_cosine_ops);   -- only when dim ≤ 4000
CREATE INDEX ON chunks_<hex> USING gin (tsv);
CREATE INDEX ON chunks_<hex> (document_id, chunk_index);
CREATE INDEX ON chunks_<hex> USING gin (metadata jsonb_path_ops);
```

  (SQL comments above are for this doc only; the Go code carries none.)
- `halfvec` everywhere (HNSW limit 4000 dims). Collections may still choose up to 4096: above
  4000 there is no HNSW index (exact scan) and the API says so in the collection response
  (`vector_index: "hnsw" | "exact"`).
- Delete collection → `DROP TABLE`; truncate → `TRUNCATE`; document delete → FK cascade.
- Search: cosine `1 - (embedding <=> $q)`, `SET LOCAL hnsw.ef_search`, `hnsw.iterative_scan =
  relaxed_order` when filters are present. Keyword: `websearch_to_tsquery('simple', $q)` + `ts_rank_cd`
  candidates, then the inventory's token-fraction rescoring. Hybrid: both in parallel, RRF k=60,
  same normalisation as today.
- Filter DSL (inventory §3) compiles to parameterised jsonb predicates on `metadata`; `id` maps to
  the `id` column, `document_id` to the column.

### Queues and background work

- Ingestion: `documents` is the queue. Worker goroutines claim
  `status='pending' AND run_after <= now()` with `FOR UPDATE SKIP LOCKED`, set `processing` +
  `lease_until`; a leader job requeues expired leases. Retry ≤3 with `min(2^n,30)s` + jitter.
  Deleting a document/collection cancels naturally (row gone → worker's writes fail → it drops the job).
  `NOTIFY ingest` on enqueue wakes workers. Queue depth = pending count vs `queue_max_depth` → 503
  `queue_full`.
- Enrichment: `document_elements.enrichment_status='pending'` claimed the same way.
- Connectors: `connector_sync_jobs` pending claimed; leader scheduler every 60s creates scheduled
  jobs and reaps stale ones.
- Webhooks: `webhook_deliveries` outbox claimed in batches of 25, retries `[10,30,90]` ±25%.
- Leader (Meridian `leader.go`): cleanup daily (retention), lease reaper, connector scheduler,
  embedding-cache purge.

### Conversion (docling-serve)

- `.txt .md .csv .tsv .json .xml` read natively as UTF-8.
- Everything else: `POST {BIGRAG_DOCLING_URL}/v1/convert/file/async` (multipart), poll status, fetch
  result; ask for `md` and `json`; markdown is the text to chunk, JSON gives elements (tables,
  pictures, pages) for multimodal collections. OCR toggled by runtime setting
  `conversion_pdf_ocr_enabled`; timeout `conversion_timeout`.

### Chat

OpenAI and OpenAI-compatible chat completions with streaming, via plain `net/http` + SSE parsing
(no SDK). Same key/base-URL precedence, same SSE event sequence (`user_message`, `sources`, `delta`,
`assistant_message`, `done`, `[DONE]`, `: heartbeat` every 15s, `error`).

### MCP

`github.com/modelcontextprotocol/go-sdk`. Same 8 unscoped / 6 scoped tools, implemented by calling
the Go services directly with the caller's principal (no HTTP loopback). `bigrag mcp` stdio
subcommand proxies tool calls to a remote server's `/v1` with an API key.

## Web app

Rebuild `web/` from Meridian's `web/` (read
`/private/tmp/claude-501/s/318023145698/scratchpad/ref/reports/meridian-web.md`). Copy
`styles/app.css`, `components/ui/*`, shell (sidebar, topbar, crumbs, search, account menu,
toaster, tooltips, announcer, skip link), `lib/` (api client, query-client, action, navigation,
prefs, live, motion, popover, text, time, cx) nearly verbatim, renamed for bigRAG. No comments.
Logo: a simple stroked mark on the same 24-unit grid in Meridian's style (not Meridian's globe).

Sidebar (flat, Meridian order and look): Overview, Collections, Chat, Evaluations, Models,
Connectors, Webhooks, API keys, MCP servers, Usage, Access log, Audit log, Users (admin),
Settings. Pages map the old app's features (see the app map in
`/private/tmp/claude-501/s/318023145698/scratchpad/ref/reports/repo-outside-api.md` §1) onto
Meridian page patterns: list pages = PageHeader + StatGrid + Card-wrapped Table with a
`data-dense` filter header; detail pages = PageHeader + PathTabs; settings = SettingsFrame with
left nav and Card forms; auth = AuthPage/AuthCard; setup = Steps (Account → Embedding → Done).
Collection detail tabs: Overview, Documents, Search, Connectors, Settings. Document detail shows
facts + chunks (virtual list). Chat uses the log-pane look for the transcript area and a
markdown renderer (`react-markdown` + `remark-gfm` allowed as the one addition). Live updates via
`AutoRefresh` topics instead of polling where a topic exists.

Types: `web/lib/api/types.ts` generated by `go run ./server types`; CI diffs it.

## Docs site

`website/` rebuilt on Meridian's docs stack (copy `ref/meridian/docs/` scaffolding: TanStack Start,
fumadocs-mdx, base-ui flavour, prerender, mermaid via `beautiful-mermaid`, search, llms.txt, og).
Content ported from the current `website/content/docs`, rewritten for the Go stack: no Turbopuffer,
FastAPI, dramatiq, uv, ruff, alembic, Redis; architecture diagram redrawn; configuration page lists
the env vars above and the runtime settings; MCP page documents `/mcp` and `bigrag mcp`; a
"Migrating from the Python version" note under `migration/`.

## SDKs

- TypeScript `@bigrag/client` and Python `bigrag`: read `error` string bodies (then `detail`),
  `errors` map on 422 into the error object; `auth.setup` takes `setup_code`; remove
  `admin.vectorStorage` provider assumptions beyond the shape; readiness type drops `redis`.
- Python SDK lint config no longer extends `api/pyproject.toml`.

## Infra

- `Dockerfile` (Meridian shape): Go build stage, web build stage (pnpm workspace aware), final
  `debian:trixie-slim`, user 1000, `/bigrag/bin/bigrag`, `/bigrag/web`, `HEALTHCHECK bigrag healthcheck`.
- `docker-compose.yml`: `bigrag` (serve), optional `bigrag-worker` profile, `postgres`
  (`pgvector/pgvector:pg18`), `docling` (docling-serve CPU image), volumes.
- `bin/setup`, `bin/dev` (Postgres + docling in Docker, Go on :4001, Vite on :3000), `bin/ci`
  (shellcheck, gofmt, go mod tidy -diff, go vet, go test, govulncheck, types current, biome,
  knip, web/website/sdk typecheck+build, python sdk ruff via uv if present).
- `.github/workflows/ci.yml` runs `bin/ci`; `docker-publish.yml` builds the one image
  `yoginth/bigrag`; Python SDK publish keeps working.
- `railway/`: one bigrag service + Postgres (pgvector) + docling.
- `AGENTS.md`, `CONTRIBUTING.md`, `README.md`, `SECURITY.md`, `STYLEGUIDE.md` rewritten for Go+TS.

## Verification

`bin/ci` green; then end to end against real services: compose up (pgvector + docling-serve +
a local OpenAI-compatible embedding server, Hugging Face text-embeddings-inference with
`BAAI/bge-small-en-v1.5`, for testing only), setup via the UI, create a preset and a collection,
upload PDF/DOCX/MD files, watch them reach `ready` live, run semantic/keyword/hybrid queries,
filters, multi-collection and batch queries, raw vector upsert/delete, evaluation, webhooks to a
local receiver, API key + pinned key, MCP over HTTP, TS SDK smoke script. Chat needs an LLM key;
verified with a local OpenAI-compatible stub if no key is available, and called out.

## Execution

Waves of parallel agents on disjoint files, with stubs pre-carved by the foundation so areas
don't collide (one route file, one model file and one package per area; the foundation pre-adds
every Go module and npm package so nobody edits `go.mod` or `package.json` concurrently):

1. Foundation: Go plumbing + full schema + stubs ‖ web shell from Meridian ‖ (research done).
2. Go core services in parallel: vectors+search, embed, convert+chunk+storage, settings+urlsafe+idempotency+accesslog.
3. Go areas in parallel: auth/users/keys/mcp-servers/preferences; collections/presets/stats/usage/analytics;
   documents/upload sessions/batch/global; ingest worker+enrichment; query/vectors/evaluation;
   chat; webhooks+connectors+leader jobs; MCP.
4. Web pages in parallel by area; SDKs; docs site; infra/README/AGENTS.
5. Integration: `bin/ci` + end-to-end run, fix-up agents per failure area, delete the Python tree.
