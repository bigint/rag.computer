# bigRAG monorepo rules

## Project structure

- `server/` — the Go server, one binary `bigrag` (`go run ./server`): API, admin UI files, MCP, background workers.
- `web/` — the admin UI (Vite, React 19, TanStack Router and Query, Tailwind v4, zustand), served by the Go server. Its own rules are in `web/AGENTS.md`.
- `website/` — the docs site (TanStack Start and Fumadocs, prerendered), content in `website/content/docs/`.
- `sdks/typescript/` — `@bigrag/client`.
- `sdks/python/` — `bigrag`, a client library.

The runtime is Go and TypeScript. The only other pieces are third-party images (Postgres with pgvector, docling-serve)
and the published Python SDK.

## Style guide

Coding conventions are in **[STYLEGUIDE.md](./STYLEGUIDE.md)**. Follow them.

### No comments

Don't write comments in code: no `//`, `/* */`, doc comments, JSDoc, Python docstrings, SQL `--` or `COMMENT ON`,
HTML, CSS or MDX comments. Names carry the meaning; surprising invariants go in the commit message or PR description.
The only exceptions are tool pragmas: `//go:embed`, `//go:build`, `//nolint:…`, `# shellcheck …`, `// biome-ignore …`,
`// @ts-…`, `# noqa`, `# type: ignore`, the `# v1.2.3` after a pinned GitHub Action (Dependabot updates it) and the
like.

If you want to explain code, rename or restructure it instead.

### One thing per file

Packages are per domain and files are per concern. When a file grows past about 300 lines, split it along a clean
seam (per handler group, per provider, per stage). Examples already shipped:

- `server/api/` — one file per area (`collections.go`, `documents_upload.go`, `presets.go`, …).
- `server/model/` — the API's JSON types, one file per area.
- `server/embed/`, `server/convert/`, `server/chunk/`, `server/vectors/`, `server/search/` — one package per pipeline stage.
- `sdks/typescript/src/resources/admin/` and `sdks/python/src/bigrag/resources/admin/` — one sub-resource per file.

When adding code, prefer the smallest meaningful module over the nearest catch-all.

## Tech stack

- **Server**: Go 1.27.5, stdlib `net/http`, `pgx/v5` with raw SQL, `encoding/json/v2`, `log/slog`, `coder/websocket`, the MCP Go SDK, the AWS SDK for S3.
- **Database**: Postgres 18 with pgvector — records, per-collection chunk tables, full-text search and the work queues.
- **Conversion**: docling-serve over HTTP; plain-text formats are read in Go.
- **Embedding**: OpenAI, OpenAI-compatible, Cohere and Voyage over plain HTTP. Reranking with Cohere. Chat with OpenAI or OpenAI-compatible models.

## Package management

- **Go**: `go.mod` and `go.sum` at the root.
- **Web and docs**: each is its own pnpm project with its own lockfile (`web/pnpm-lock.yaml`, `website/pnpm-lock.yaml`).
- **TypeScript SDK**: the root pnpm workspace (`pnpm-workspace.yaml` lists only `sdks/typescript`).
- **Python SDK**: `uv` (`sdks/python/uv.lock`).

**Gotcha**: every `pnpm-workspace.yaml` sets `minimumReleaseAge: 10080` (7 days), so a fresh resolution can refuse a
package published in the last week. Wait, or add it to `minimumReleaseAgeExclude:`.

## Verification

`bin/ci` is the gate, and CI runs exactly it: shellcheck, gofmt, `go mod tidy -diff`, `go vet`, `go test`,
govulncheck, the web types check, then `pnpm audit` for `web/` and `website/`, dead code for `web/`, lint, types and
build for `web/`, `website/` and the TypeScript SDK, and ruff for the Python SDK when `uv` is installed. Run
`bin/setup` once first. While iterating, run the package's own commands (`go build ./server/... && go vet ./server/...`,
`pnpm --dir web lint`).

Go tests are stdlib `testing`, white-box tests of pure functions; there are no end-to-end suites or coverage
requirements. Check behaviour against a running instance (`bin/dev`). Keep `website/content/docs/development/` in
sync when verification changes.

Format before committing: `gofmt -w server`, `pnpm exec biome check --write .` (root and SDK), `pnpm --dir web lint:fix`,
`pnpm --dir website lint:fix`. The `.pre-commit-config.yaml` hooks run the same formatters (`pre-commit install` once).
**Never skip hooks with `--no-verify`.**

## Architecture notes

- `server/main.go` dispatches the subcommands: `serve` (default: HTTP, workers and leader jobs), `worker` (workers and leader jobs, no HTTP), `setup-code`, `reset-password <email>`, `types`, `healthcheck`, `mcp`.
- Config is the environment only (`server/config`); a bad value exits with status 78. Runtime settings people change in the UI live in `instance_settings` (`server/settings`).
- Handlers are `func (s *AppState) handleXxx(w, r) error` in `server/api/`, registered per area as `httpapi.Routes`. Order: authorize → decode → validate → `Store.Write` transaction → SQL → `audit.Record` in the transaction → commit → `Live.Changed(topics)` → respond.
- The schema is one embedded migration, `server/migrations/0001_init.sql`, until the first release. Change it in place, without comments. IDs are `uuidv7()`; times are bound from Go with `store.Now()`.
- Each collection keeps its chunks in its own table, `chunks_<collection uuid hex>` (`server/vectors`), with `halfvec` embeddings (HNSW up to 4000 dimensions, exact scan above) and a generated `tsvector`.
- Queues are tables claimed with `FOR UPDATE SKIP LOCKED` and woken with `LISTEN/NOTIFY`: documents (ingestion), document elements (enrichment), connector sync jobs and webhook deliveries. One process leads the periodic jobs through a Postgres advisory lock (`server/leader.go`).
- `/live` is a WebSocket. Topics carry no payload; pages refetch over REST when told a topic changed.
- `go run ./server types` generates `web/lib/api/types.ts` from `server/model`; CI fails when it's stale.
- The SDKs use resource namespaces (`client.collections.list()`, `client.documents.upload()`, `client.admin.users.list()`), send `Idempotency-Key` on mutating calls and retry them only with a key.

## Code conventions

- Errors people read are full sentences ending in a period: `httpapi.ErrNotFound("collection")` answers "No such collection.". Bodies are `{"error": "…", "code"?: "…"}`; validation is 422 with `{"error": "…", "errors": {"field": ["…"]}}`.
- Never send an internal error's text to a client. Unexpected errors become 500 "Something went wrong." and are logged with the request id. Errors stored on rows (document, connector, delivery) are sanitized first.
- Outbound requests to user-supplied URLs (webhooks, OpenAI-compatible base URLs, S3 endpoints) go through `server/urlsafe`.
- Secrets at rest go through `server/vault` with a binding that ties the ciphertext to its row; never log a value that holds one.
- Log with `slog`, lowercase verb phrases, snake_case attributes and `"error", err.Error()`.
- No import cycles through `server/api`: helpers other packages need live in their own package.

## Documentation

**Update the docs site with every change people or operators see**: a feature, endpoint, field, setting, environment
variable, flag, command, limit or default. Pages live in `website/content/docs/` as `.mdx`; list new pages in their
folder's `meta.json`.

- `api-reference/` — endpoints, request and response shapes, error codes.
- `concepts/` — features, examples, curl snippets.
- `sdks/typescript.mdx`, `sdks/python.mdx`, `sdks/mcp.mdx` — SDK methods and MCP tools.
- `getting-started/configuration.mdx` — environment variables and runtime settings.
- `deployment/` — Docker Compose, Railway and production settings.

When something is removed, remove it from the docs too. Run the docs' lint, types and build before calling a change
finished.

## Development

```bash
bin/setup   # Go modules and the pnpm packages
bin/dev     # Postgres and docling-serve in Docker, Go on :4001, Vite on :3000
bin/ci      # every check CI runs
```

- Admin UI: http://localhost:3000 (Vite; sends `/v1`, `/live`, `/health`, `/up` and `/mcp` to Go). First run asks for the setup code that the server prints, or `go run ./server setup-code` with the same `BIGRAG_SECRET_KEY`.
- Go server: http://localhost:4001.
- Docs site: `pnpm dev:website`, http://localhost:3100.
- Postgres: `127.0.0.1:5432` (`BIGRAG_DEV_POSTGRES_PORT` to move it); docling-serve: `127.0.0.1:5001`.

`bin/dev` reuses the `bigrag-dev-postgres` and `bigrag-dev-docling` containers and leaves them running.

## MCP

The server serves MCP over streamable HTTP at `/mcp` with an API key as the bearer token, and `bigrag mcp` proxies
stdio clients to a remote server's `/v1` (`--url`, `--api-key`, or `BIGRAG_URL` and `BIGRAG_API_KEY`). Tools live in
`server/mcp/` and call the Go services directly with the caller's principal: 8 for unscoped keys, 6 for keys pinned to
a collection. When adding or renaming an endpoint retrieval clients use, update the tools and `sdks/mcp.mdx`.

## Auth model

Admin accounts sign in with a session cookie (`bigrag_session`); external clients use minted API keys
(`Authorization: Bearer bigrag_sk_…`, stored as SHA-256 digests). The first admin is created on the first-run page with
the setup code derived from `BIGRAG_SECRET_KEY`; later admins under Users, keys under API keys. Mutating cookie
requests must carry an `Origin` equal to `BIGRAG_URL` or a configured CORS origin. There is no shared-secret API token;
don't introduce one.

Keys can be pinned to one collection. Collection-scoped handlers must call `enforceCollectionPin(principal, name)` so
a pinned key gets 404 for any other collection, and `forbidPinned` for unscoped operations.

## Cleanup discipline

When adding a feature, clean up what the previous shape left behind: stale imports, dead branches, comments, helpers
with one caller that should be inlined, and constants nobody reads. The rules above only stay true if every change
keeps them.
