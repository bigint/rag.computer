# bigRAG style guide

How code is written in `server/` (Go) and `web/`, `website/` and `sdks/typescript/` (TypeScript). The code is the
final word: when this guide and the surrounding code disagree, match the code and fix the guide.

Rules marked **Must** need a strong reason to break, and the reason goes in the PR description. Everything else is
the default.

## Everywhere

- **Must**: no comments. Names carry the meaning. Only tool pragmas are allowed (`//go:embed`, `//nolint:…`,
  `// biome-ignore …`, `// @ts-…`, `# shellcheck …`).
- **Must**: text people read is a full sentence ending in a period: "No such collection.", "Sign in first.". Say what
  happened and, where it helps, what to do: "This API key is pinned to one collection, so it can't do that."
- One thing per file. Split past about 300 lines along a seam: per handler group, per provider, per stage.
- Delete what a change leaves unused: imports, branches, helpers, constants, docs.
- Spell words out: `collection`, not `coll`; `document`, not `doc`, except for well-known abbreviations (`id`, `url`,
  `ctx`, `tx`).
- Wire names are snake_case everywhere (`embedding_model`, `next_cursor`), the same in Go tags, TypeScript types and the
  SDKs.

## Go (`server/`)

### Shape

- One binary, `package main` in `server/`, with one package per domain: `auth`, `vault`, `embed`, `convert`, `chunk`,
  `vectors`, `search`, `ingest`, `chat`, `connectors`, `webhooks`, `mcp`, and so on. HTTP handlers live in `server/api`,
  one file per area; the API's JSON types live in `server/model`.
- Dependencies point inward: `api` uses the domain packages; domain packages never import `api`.
- Plumbing is shared, not repeated: `httpapi` (routing, JSON, errors, paging), `form` (field errors), `store` (pools,
  transactions, `Now`, error codes), `tasks` (goroutine groups), `hub`/`live` (live updates), `audit`.
- Standard library first. The allowed modules are in `go.mod`; adding one is a deliberate change.

### Handlers

A handler is a method returning an error, registered as data:

```go
func (s *AppState) presetsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/embedding-presets", Handler: s.handleListPresets},
		{Pattern: "POST /v1/admin/embedding-presets", Handler: s.handleCreatePreset},
	}
}
```

Every write follows the same order:

1. Authorize: `signedIn(r)`, `admin(r)`, `sessionOnly(r)` or `requireScope(r, scope)`, then
   `enforceCollectionPin(p, name)` for collection routes and `forbidPinned(p)` for unscoped ones.
2. Decode: `httpapi.ReadJSON[model.XInput](r)`, `httpapi.PathUUID(r, "id")`, the `Query*` helpers.
3. Validate: collect problems in `form.FieldErrors` with `invalid.Add(field, "can't be blank")`, return
   `invalid.Err()`.
4. `tx, err := s.Core.Store.Write(ctx)` and `defer tx.Rollback(context.Background())`.
5. SQL.
6. `audit.Record(ctx, tx, audit.ActorFrom(r), "noun.verb", "noun", id, details)` in the same transaction.
7. `tx.Commit(ctx)`.
8. `s.Live.Changed(topics)`.
9. Respond: `httpapi.WriteJSON(w, status, v)`; `204` with no body for updates and deletes that return nothing.

Return errors; don't write error responses by hand. `httpapi.WriteError` turns them into bodies.

### Errors

- People-facing: `*httpapi.Error` through its constructors: `ErrNotFound("collection")` ("No such collection."),
  `ErrMessage(status, "Sentence.")`, `ErrCode(status, "code", "Sentence.")`. Declare repeated ones as package
  variables: `errNoPreset = httpapi.ErrNotFound("embedding preset")`.
- Validation: `form.Invalid("name", "is taken")` or accumulated `form.FieldErrors`. Field messages are fragments that
  follow the field name: `"can't be blank"`, `"must be at most 80 characters"`.
- Internal: wrap with what was being done, lowercase: `fmt.Errorf("open the upload: %w", err)`. Check with
  `errors.Is`/`errors.As`; Postgres codes through `store.IsUnique(err)` and `store.IsForeignKey(err)`.
- **Must**: never put an internal error's text in a response or a row people see. Unknown errors become 500 "Something
  went wrong." and are logged with the request id.
- Domain packages return typed errors with a `Message` for people; the handler's area maps them with a small helper.

### Database

- Raw SQL with `pgx/v5`, `$n` parameters only. **Must**: never build SQL from input. The one identifier that varies,
  a collection's chunk table (`chunks_<uuid hex>`), is checked by `vectors.ValidTable` and quoted before use.
- Columns are listed once in a constant and scanned by one function per row type (`presetColumns`, `scanPreset`).
- `errors.Is(err, pgx.ErrNoRows)` becomes the area's not-found error.
- IDs are `uuid DEFAULT uuidv7()` or `uuid.NewV7()` in Go; times are bound with `store.Now()`.
- Enums are `TEXT` with `CHECK` constraints in the migration and `type X string` constants in Go.
- Secrets are `BYTEA` columns named `*_sealed`, written with `s.Core.Vault.SealString(vault.BindingX(id), value)`.
  Token-like values are stored as digests.
- The schema is `server/migrations/0001_init.sql`, changed in place until the first release, with no comments.
- Queues claim rows with `FOR UPDATE SKIP LOCKED` inside a write transaction and are woken with `NOTIFY`.

### JSON and types

- `encoding/json/v2`. Tags are snake_case; optional fields use `omitzero` or `omitempty`; nullable fields are pointers.
- Lists are never `nil` in responses: start from `[]T{}`.
- `ts:"nullable"` and `ts:"optional"` tags shape the generated TypeScript. Register new exported types in
  `server/model`'s declarations so `go run ./server types` emits them, then regenerate `web/lib/api/types.ts`.

### Concurrency and lifecycle

- Long-running work runs in a `tasks` group (`t.Group("name").Go(func() { … })`) and stops on its context. A panic
  in a group shuts the process down rather than leaving it half alive.
- Periodic jobs that must run once per deployment run under the leader (`server/leader.go`).
- Pass `context.Context` first. Use `context.Background()` only for cleanup that must outlive the request, such as
  `tx.Rollback`.

### Logging

- `log/slog` only. Messages are lowercase verb phrases: `"claim a document"`, `"deliver a webhook"`. Attributes are
  snake_case. Errors are `"error", err.Error()`.
- **Must**: never log secrets, tokens, request bodies or query strings. Types that hold secrets implement `String()`
  so a stray `%v` prints nothing useful.

### Config

- Environment only, read once in `config.FromEnv()`. A bad value is a sentence that says what the variable must be
  and how to make one, and the process exits with status 78.
- Settings people change at run time are specs in `server/settings`, not environment variables.

### Tests

- Stdlib `testing`, white-box tests of pure functions (`chunk`, `convert`, `vectors/filter`, `search/rrf`).
- Name tests as sentences: `TestRecursiveSplitKeepsOverlap`. Table tests loop over map or slice literals.
- No mocks, no assertion libraries, no database in unit tests. Behaviour across services is checked against a running
  instance.

### Formatting

`gofmt`, `go vet` and `go mod tidy` must be clean; `bin/ci` checks all three.

## TypeScript (`web/`, `website/`, `sdks/typescript/`)

### General

- Biome formats and lints. `web/` and `website/` have their own `biome.json`; the root `biome.jsonc` covers the root
  config files and the SDK. Double quotes and semicolons.
- `type`, not `interface`. Exported functions and components are `const` arrow functions with explicit return types
  where the type isn't obvious.
- **Must**: no `any`. Use `unknown` and narrow it.
- **Must**: no non-null assertions (`!`). Handle the missing case.
- Imports use the `@/` alias inside `web/`.

### Web app (`web/`)

The web app copies Meridian's design system: its tokens, primitives, shell and density. Read `web/AGENTS.md`.

- Routes in `routes/` are thin: a title in `staticData` and the view they render. Code lives in `views/<area>/`,
  `components/` and `lib/`.
- **Must**: read data with React Query through `lib/api/queries.ts`; never fetch in `useEffect`. Change data with
  `useAction` (`lib/api/action.ts`); the plain request functions live in the view folder's `changes.ts`.
- **Must**: `lib/api/types.ts` is generated by the Go server (`pnpm generate`); never edit it by hand.
- Live updates use `AutoRefresh` with the page's `/live` topics instead of polling.
- Forms are uncontrolled: read them with `FormData` through `onSubmit` (`lib/api/action.ts`), and show a 422's field
  errors with the components in `components/form-errors.tsx`.
- Style with Tailwind utilities and the tokens in `styles/app.css` (`bg-surface`, `text-ink-muted`, `border-line`).
  **Must**: no raw colours, no new font sizes or radii. Compose classes with `cx`.
- Use the primitives in `components/ui/` (Button, Card, Table, Field, Modal, PathTabs, Status, …) before writing
  markup. A new primitive goes there and matches their look.
- Move between pages with `Link` (`components/link.tsx`) and the hooks in `lib/navigation.ts`.
- Icons come from `lucide-react` through `components/icon.tsx`.
- Accessibility: every control has a label, buttons have a `type`, and announcements go through `lib/announce.ts`.

### Docs site (`website/`)

- Content is MDX in `website/content/docs`; every page is listed in its folder's `meta.json`.
- Diagrams are Mermaid code blocks. Examples are copied from real requests against a running server.

### TypeScript SDK (`sdks/typescript/`)

- Resource namespaces mirror the API: `client.collections`, `client.documents`, `client.admin.users`. One resource
  per file; admin sub-resources under `resources/admin/`.
- Errors are typed subclasses of the base API error (`BadRequestError`, `ConflictError`, …) and read `error`, then
  `detail`, and the 422 `errors` map.
- Mutating requests send an `Idempotency-Key` and are retried only with one.
- No runtime dependencies.

## Python SDK (`sdks/python/`)

- Async `httpx` client with the same resource layout and error types as the TypeScript SDK.
- `ruff check` and `ruff format` clean; no comments or docstrings.

## Shell (`bin/`)

- `#!/usr/bin/env bash` and `set -euo pipefail`. shellcheck clean.
- Messages say which script is talking and what to do: `bin/dev: … start Docker`.
